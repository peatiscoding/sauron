package store

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// FileStore persists repo roots as lines in a text file.
type FileStore struct {
	mu   sync.Mutex
	path string
}

// NewFileStore creates a FileStore at the given path.
// Parent directories are created if needed.
func NewFileStore(path string) (*FileStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	return &FileStore{path: path}, nil
}

func (s *FileStore) Load() ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readLines()
}

func (s *FileStore) Save(roots []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.writeLines(roots)
}

func (s *FileStore) Add(root string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	lines, err := s.readLines()
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	for _, l := range lines {
		if l == root {
			return false, nil
		}
	}
	lines = append(lines, root)
	return true, s.writeLines(lines)
}

func (s *FileStore) Remove(root string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	lines, err := s.readLines()
	if err != nil {
		return false, err
	}
	filtered := lines[:0]
	found := false
	for _, l := range lines {
		if l == root {
			found = true
		} else {
			filtered = append(filtered, l)
		}
	}
	if !found {
		return false, nil
	}
	return true, s.writeLines(filtered)
}

func (s *FileStore) readLines() ([]string, error) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var lines []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" {
			lines = append(lines, l)
		}
	}
	return lines, nil
}

func (s *FileStore) writeLines(lines []string) error {
	content := strings.Join(lines, "\n")
	if content != "" {
		content += "\n"
	}
	return os.WriteFile(s.path, []byte(content), 0644)
}
