package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	// Allow all origins — this runs on localhost only.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// focusRequest is the body of POST /api/focus.
type focusRequest struct {
	Content   string `json:"content"`
	Filetype  string `json:"filetype"`
	Filename  string `json:"filename"`
	Filepath  string `json:"filepath"`
	GitStatus string `json:"gitStatus"`
}

func handleFocus(hub *Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req focusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	// Normalize filetype so the frontend only needs to check two values.
	ft := strings.ToLower(strings.TrimSpace(req.Filetype))
	switch ft {
	case "md":
		ft = "markdown"
	case "yml":
		ft = "yaml"
	}

	// Register repo root for TODO tracking.
	// Auto-scan if focusing a TODO file.
	if req.Filepath != "" {
		hub.registerRepo(req.Filepath)
		if isTodoFile(req.Filename) {
			root := findGitRoot(req.Filepath)
			if root != "" {
				hub.setLastFocus(root)
				go hub.scanRepo(root)
			}
		}
	}

	hub.publish(Message{
		Type:      "focus",
		Filetype:  ft,
		Filename:  req.Filename,
		Filepath:  req.Filepath,
		Content:   req.Content,
		GitStatus: req.GitStatus,
	})

	log.Printf("focus: %s (%s)", req.Filename, ft)
	w.WriteHeader(http.StatusNoContent)
}

// anchorRequest is the body of POST /api/anchor.
type anchorRequest struct {
	Line  int `json:"line"`
	Total int `json:"total"`
}

func handleAnchor(hub *Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req anchorRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Total <= 0 {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	hub.publishNoStore(Message{Type: "anchor", Line: req.Line, Total: req.Total})
	w.WriteHeader(http.StatusNoContent)
}

var todoFiles = map[string]bool{
	"TODO": true, "TODO.md": true, "todo": true, "todo.md": true,
}

func isTodoFile(filename string) bool {
	return todoFiles[filename]
}

var imageTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".avif": "image/avif",
}

// fileResponse is returned by GET /api/file.
type fileResponse struct {
	Content  string `json:"content"`
	Filetype string `json:"filetype"`
	Filename string `json:"filename"`
}

var textTypes = map[string]string{
	".md":   "markdown",
	".mdx":  "mdx",
	".yaml": "yaml",
	".yml":  "yaml",
	".json": "json",
	".pkl":  "pkl",
}

func handleFile(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if p == "" {
		http.Error(w, "missing path", http.StatusBadRequest)
		return
	}
	p = filepath.Clean(p)

	ft, ok := textTypes[strings.ToLower(filepath.Ext(p))]
	if !ok {
		http.Error(w, "unsupported file type", http.StatusBadRequest)
		return
	}

	data, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fileResponse{
		Content:  string(data),
		Filetype: ft,
		Filename: filepath.Base(p),
	})
}

func handleImage(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("path")
	if p == "" {
		http.Error(w, "missing path", http.StatusBadRequest)
		return
	}
	p = filepath.Clean(p)
	mime, ok := imageTypes[strings.ToLower(filepath.Ext(p))]
	if !ok {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	data, err := os.ReadFile(p)
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Write(data)
}

// todoScanRequest is the body of POST /api/todos/scan.
type todoScanRequest struct {
	Root string `json:"root"` // repo root to scan; empty = scan all known repos
}

func handleTodoScan(hub *Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req todoScanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Root != "" {
		log.Printf("todos: scanning %s", req.Root)
		go hub.scanRepo(req.Root)
	} else {
		log.Println("todos: scanning all known repos")
		go hub.scanAllRepos()
	}

	w.WriteHeader(http.StatusAccepted)
}

// todoDoneRequest is the body of POST /api/todos/done.
type todoDoneRequest struct {
	Root         string `json:"root"`
	ProviderKind string `json:"providerKind"`
	ProviderName string `json:"providerName"`
	ItemID       string `json:"itemId"`
}

func handleTodoDone(hub *Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req todoDoneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Root == "" || req.ItemID == "" {
		http.Error(w, "missing root or itemId", http.StatusBadRequest)
		return
	}

	if err := hub.markTodoDone(req.Root, req.ProviderKind, req.ProviderName, req.ItemID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("todos: marked done %s in %s/%s (%s)", req.ItemID, req.ProviderKind, req.ProviderName, req.Root)
	w.WriteHeader(http.StatusNoContent)
}

func handleTodoUndone(hub *Hub, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req todoDoneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	if req.Root == "" || req.ItemID == "" {
		http.Error(w, "missing root or itemId", http.StatusBadRequest)
		return
	}

	if err := hub.markTodoUndone(req.Root, req.ProviderKind, req.ProviderName, req.ItemID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Printf("todos: marked undone %s in %s/%s (%s)", req.ItemID, req.ProviderKind, req.ProviderName, req.Root)
	w.WriteHeader(http.StatusNoContent)
}

func serveWS(hub *Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("ws upgrade: %v", err)
		return
	}

	client := &WSClient{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 32),
	}
	hub.register <- client

	go client.writePump()
	go client.readPump()
}
