package todo

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// checkboxPattern matches checkboxes: [ ], - [ ], * [ ] (bullet optional)
var checkboxPattern = regexp.MustCompile(`^(\s*(?:[-*]\s*)?)\[([ xX])\]\s*(.*)`)

// TodoFile scans a specific TODO/TODO.md file for checklist items.
type TodoFile struct {
	Root     string
	FilePath string
	FileName string
}

func (p *TodoFile) Kind() string { return "todofile" }
func (p *TodoFile) Name() string { return p.FileName }

func (p *TodoFile) Scan() ([]Item, error) {
	f, err := os.Open(p.FilePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	relPath, _ := filepath.Rel(p.Root, p.FilePath)
	var items []Item
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()

		m := checkboxPattern.FindStringSubmatch(line)
		if m != nil {
			checked := strings.ToLower(m[2]) == "x"
			items = append(items, Item{
				File:     relPath,
				Line:     lineNum,
				Category: "TODO",
				Text:     strings.TrimSpace(m[3]),
				Context:  strings.TrimSpace(line),
				ID:       fmt.Sprintf("%s:%d", relPath, lineNum),
				Done:     checked,
			})
		}
	}
	return items, scanner.Err()
}

func (p *TodoFile) MarkDone(id string) error {
	_, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(p.FilePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return fmt.Errorf("line %d out of range", lineNum)
	}

	idx := lineNum - 1
	line := lines[idx]

	if m := checkboxPattern.FindStringSubmatch(line); m != nil {
		lines[idx] = m[1] + "[x] " + m[3]
	}

	return os.WriteFile(p.FilePath, []byte(strings.Join(lines, "\n")), 0644)
}

func (p *TodoFile) MarkUndone(id string) error {
	_, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}

	data, err := os.ReadFile(p.FilePath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(data), "\n")
	if lineNum < 1 || lineNum > len(lines) {
		return fmt.Errorf("line %d out of range", lineNum)
	}

	idx := lineNum - 1
	line := lines[idx]

	if m := checkboxPattern.FindStringSubmatch(line); m != nil {
		lines[idx] = m[1] + "[ ] " + m[3]
	}

	return os.WriteFile(p.FilePath, []byte(strings.Join(lines, "\n")), 0644)
}
