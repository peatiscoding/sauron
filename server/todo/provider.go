package todo

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

// Item is a single TODO/FIXME entry found by a provider.
type Item struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Category string `json:"category"`
	Text     string `json:"text"`
	Context  string `json:"context,omitempty"`
	ID       string `json:"id"`
	Done     bool   `json:"done,omitempty"`
}

// Provider scans a source for TODO items and can mark them done/undone.
type Provider interface {
	// Kind returns the provider type identifier (e.g. "source", "todofile").
	Kind() string
	// Name returns a human-readable label (e.g. "Source Code", "TODO.md").
	Name() string
	// Scan returns all TODO items from this provider.
	Scan() ([]Item, error)
	// TODO: Provide a marker that can detect if this provider may support Done/UnDone operation?
	// Capabilities()

	// MarkDone marks a specific TODO item as completed.
	MarkDone(id string) error
	// MarkUndone reverts a completed TODO item back to pending.
	MarkUndone(id string) error
}

// ParseID splits an item ID into relative path and line number.
func ParseID(id string) (relPath string, lineNum int, err error) {
	parts := strings.SplitN(id, ":", 2)
	if len(parts) != 2 {
		return "", 0, fmt.Errorf("invalid id: %s", id)
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &lineNum); err != nil {
		return "", 0, fmt.Errorf("invalid line number in id: %s", id)
	}
	return parts[0], lineNum, nil
}

// ReplaceInLine replaces the first regex match in a specific line of a file.
func ReplaceInLine(path string, lineNum int, re *regexp.Regexp, repl string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return fmt.Errorf("line %d out of range", lineNum)
	}

	idx := lineNum - 1
	lines[idx] = re.ReplaceAllString(lines[idx], repl)

	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0644)
}
