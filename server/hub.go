package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"github.com/gorilla/websocket"

	"sauron/store"
	"sauron/todo"
)

// findGitRoot walks up from a file path to find the nearest .git directory.
func findGitRoot(path string) string {
	dir := filepath.Dir(path)
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Message is the wire protocol between server and browser.
type Message struct {
	Type      string `json:"type"`
	Filetype  string `json:"filetype,omitempty"`
	Filename  string `json:"filename,omitempty"`
	Filepath  string `json:"filepath,omitempty"`
	Content   string `json:"content,omitempty"`
	GitStatus string `json:"gitStatus,omitempty"`
	Line      int    `json:"line,omitempty"`
	Total     int    `json:"total,omitempty"`

	// TODO tracking
	Repos     []RepoTodos `json:"repos,omitempty"`
	LastFocus string      `json:"lastFocus,omitempty"`
}

// RepoTodos holds all TODO provider results for a single repository.
type RepoTodos struct {
	Root      string           `json:"root"`
	Providers []ProviderResult `json:"providers"`
}

// ProviderResult holds scan results from one TodoProvider.
type ProviderResult struct {
	Kind  string     `json:"kind"`
	Name  string     `json:"name"`
	Items []todo.Item `json:"items"`
	Error string     `json:"error,omitempty"`
}

// WSClient is a connected browser tab.
type WSClient struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// Hub maintains the set of active WebSocket clients and broadcasts to them.
type Hub struct {
	mu         sync.Mutex
	clients    map[*WSClient]bool
	broadcast  chan []byte
	register   chan *WSClient
	unregister chan *WSClient
	last       []byte // replayed to new connections immediately

	// TODO tracking state
	store         store.Store
	todoState     map[string]RepoTodos // latest scan results per repo root
	lastTodos     []byte               // last serialized "todos" message for replay
	lastFocusRepo string               // repo root from last nvim TODO file focus
}

func newHub(s store.Store) *Hub {
	return &Hub{
		clients:    make(map[*WSClient]bool),
		broadcast:  make(chan []byte, 32),
		register:   make(chan *WSClient),
		unregister: make(chan *WSClient),
		store:      s,
		todoState:  make(map[string]RepoTodos),
	}
}

// registerRepo remembers a repo root discovered from a focus event.
func (h *Hub) registerRepo(filepath string) {
	root := findGitRoot(filepath)
	if root == "" {
		return
	}
	if added, err := h.store.Add(root); err != nil {
		log.Printf("store add: %v", err)
	} else if added {
		log.Printf("repos: registered %s", root)
	}
}

// scanRepo scans a single repo for TODOs using discovered providers and broadcasts.
func (h *Hub) scanRepo(root string) {
	providers := todo.Discover(root)
	var results []ProviderResult

	for _, p := range providers {
		items, err := p.Scan()
		pr := ProviderResult{
			Kind:  p.Kind(),
			Name:  p.Name(),
			Items: items,
		}
		if err != nil {
			pr.Error = err.Error()
		}
		results = append(results, pr)
	}

	h.store.Add(root)

	h.mu.Lock()
	h.todoState[root] = RepoTodos{Root: root, Providers: results}
	h.mu.Unlock()

	h.broadcastTodos()
}

// scanAllRepos scans all known repos and broadcasts combined results.
func (h *Hub) scanAllRepos() {
	roots, err := h.store.Load()
	if err != nil {
		log.Printf("store load: %v", err)
		return
	}

	for _, root := range roots {
		providers := todo.Discover(root)
		var results []ProviderResult
		for _, p := range providers {
			items, err := p.Scan()
			pr := ProviderResult{Kind: p.Kind(), Name: p.Name(), Items: items}
			if err != nil {
				pr.Error = err.Error()
			}
			results = append(results, pr)
		}
		h.mu.Lock()
		h.todoState[root] = RepoTodos{Root: root, Providers: results}
		h.mu.Unlock()
	}

	h.broadcastTodos()
}

// markTodoDone finds the right provider and marks a TODO as done.
func (h *Hub) markTodoDone(root, providerKind, providerName, itemID string) error {
	providers := todo.Discover(root)
	for _, p := range providers {
		if p.Kind() == providerKind && p.Name() == providerName {
			if err := p.MarkDone(itemID); err != nil {
				return err
			}
			// Rescan this repo to reflect changes
			go h.scanRepo(root)
			return nil
		}
	}
	return fmt.Errorf("provider %s/%s not found in %s", providerKind, providerName, root)
}

// markTodoUndone finds the right provider and reverts a TODO to pending.
func (h *Hub) markTodoUndone(root, providerKind, providerName, itemID string) error {
	providers := todo.Discover(root)
	for _, p := range providers {
		if p.Kind() == providerKind && p.Name() == providerName {
			if err := p.MarkUndone(itemID); err != nil {
				return err
			}
			go h.scanRepo(root)
			return nil
		}
	}
	return fmt.Errorf("provider %s/%s not found in %s", providerKind, providerName, root)
}

// setLastFocus records which repo was last focused via nvim TODO file.
func (h *Hub) setLastFocus(root string) {
	h.mu.Lock()
	h.lastFocusRepo = root
	h.mu.Unlock()
}

// broadcastTodos sends current todo state to all clients.
func (h *Hub) broadcastTodos() {
	h.mu.Lock()
	repos := make([]RepoTodos, 0, len(h.todoState))
	for _, rt := range h.todoState {
		repos = append(repos, rt)
	}
	lastFocus := h.lastFocusRepo
	h.mu.Unlock()

	msg := Message{Type: "todos", Repos: repos, LastFocus: lastFocus}
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("marshal todos error: %v", err)
		return
	}

	h.mu.Lock()
	h.lastTodos = data
	for c := range h.clients {
		select {
		case c.send <- data:
		default:
			close(c.send)
			delete(h.clients, c)
		}
	}
	h.mu.Unlock()
}

func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			h.mu.Lock()
			h.clients[c] = true
			last := h.last
			lastTodos := h.lastTodos
			h.mu.Unlock()
			// Send current state so the new tab sees content immediately.
			if last != nil {
				select {
				case c.send <- last:
				default:
				}
			}
			// Also send latest TODO state if available.
			if lastTodos != nil {
				select {
				case c.send <- lastTodos:
				default:
				}
			}

		case c := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[c]; ok {
				delete(h.clients, c)
				close(c.send)
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.Lock()
			h.last = msg
			for c := range h.clients {
				select {
				case c.send <- msg:
				default:
					close(c.send)
					delete(h.clients, c)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) publish(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}
	h.broadcast <- data
}

// publishNoStore broadcasts msg to all clients without updating h.last.
// Use for ephemeral messages (e.g. anchor) that should not be replayed to new tabs.
func (h *Hub) publishNoStore(msg Message) {
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("marshal error: %v", err)
		return
	}
	h.mu.Lock()
	for c := range h.clients {
		select {
		case c.send <- data:
		default:
			close(c.send)
			delete(h.clients, c)
		}
	}
	h.mu.Unlock()
}

// writePump pumps messages from the hub to the WebSocket connection.
func (c *WSClient) writePump() {
	defer c.conn.Close()
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
}

// readPump reads (and discards) incoming frames to detect disconnects.
func (c *WSClient) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()
	for {
		if _, _, err := c.conn.ReadMessage(); err != nil {
			return
		}
	}
}
