package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"sauron/store"
)

//go:embed static
var staticFiles embed.FS

func main() {
	// State file: ~/.config/sauron/repos.txt
	home, _ := os.UserHomeDir()
	stateFile := filepath.Join(home, ".config", "sauron", "repos.txt")
	s, err := store.NewFileStore(stateFile)
	if err != nil {
		log.Fatalf("store: %v", err)
	}

	hub := newHub(s)
	go hub.run()
	go hub.scanAllRepos()

	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWS(hub, w, r)
	})
	mux.HandleFunc("/api/focus", func(w http.ResponseWriter, r *http.Request) {
		handleFocus(hub, w, r)
	})
	mux.HandleFunc("/api/anchor", func(w http.ResponseWriter, r *http.Request) {
		handleAnchor(hub, w, r)
	})
	mux.HandleFunc("/api/image", handleImage)
	mux.HandleFunc("/api/file", handleFile)
	mux.HandleFunc("/api/todos/scan", func(w http.ResponseWriter, r *http.Request) {
		handleTodoScan(hub, w, r)
	})
	mux.HandleFunc("/api/todos/done", func(w http.ResponseWriter, r *http.Request) {
		handleTodoDone(hub, w, r)
	})
	mux.HandleFunc("/api/todos/undone", func(w http.ResponseWriter, r *http.Request) {
		handleTodoUndone(hub, w, r)
	})
	mux.HandleFunc("/", spaHandler(sub))

	log.Println("Sauron eye open on :6905")
	if err := http.ListenAndServe(":6905", mux); err != nil {
		log.Fatal(err)
	}
}

func spaHandler(fsys fs.FS) http.HandlerFunc {
	fileServer := http.FileServer(http.FS(fsys))
	return func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		f, err := fsys.Open(path)
		if err == nil {
			f.Close()
			fileServer.ServeHTTP(w, r)
			return
		}

		// Path not found → SPA fallback: serve index.html
		data, readErr := fs.ReadFile(fsys, "index.html")
		if readErr != nil {
			http.Error(w, "Frontend not built — run scripts/build.sh", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
	}
}
