package todo

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// todoPattern matches TODO: and FIXME: (colon required, case-sensitive).
var todoPattern = regexp.MustCompile(`\b(TODO|FIXME):\s*(.*)`)

// skipExts are file extensions to skip (binary / generated).
var skipExts = map[string]bool{
	".exe": true, ".bin": true, ".o": true, ".so": true, ".dylib": true,
	".dll": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true,
	".webp": true, ".ico": true, ".svg": true, ".woff": true, ".woff2": true,
	".ttf": true, ".eot": true, ".zip": true, ".tar": true, ".gz": true,
	".pdf": true, ".mp3": true, ".mp4": true, ".mov": true, ".avi": true,
	".lock": true,
}

// SourceCode scans source files in a repo for TODO:/FIXME: comments.
type SourceCode struct {
	Root string
}

func (p *SourceCode) Kind() string { return "source" }
func (p *SourceCode) Name() string { return "Source Code" }

func (p *SourceCode) Scan() ([]Item, error) {
	cmd := exec.Command("git", "ls-files", "--cached", "--others", "--exclude-standard")
	cmd.Dir = p.Root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}

	var items []Item
	for _, relPath := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if relPath == "" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(relPath))
		if skipExts[ext] {
			continue
		}
		absPath := filepath.Join(p.Root, relPath)
		info, err := os.Stat(absPath)
		if err != nil || info.Size() > 1<<20 {
			continue
		}

		found, scanErr := scanFileForTodos(absPath, p.Root)
		if scanErr != nil {
			continue
		}
		items = append(items, found...)
	}

	return items, nil
}

func scanFileForTodos(path, root string) ([]Item, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var items []Item
	scanner := bufio.NewScanner(f)
	lineNum := 0
	relPath, _ := filepath.Rel(root, path)

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		matches := todoPattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}
		items = append(items, Item{
			File:     relPath,
			Line:     lineNum,
			Category: matches[1],
			Text:     strings.TrimSpace(matches[2]),
			Context:  strings.TrimSpace(line),
			ID:       fmt.Sprintf("%s:%d", relPath, lineNum),
		})
	}
	return items, scanner.Err()
}

func (p *SourceCode) MarkDone(id string) error {
	relPath, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}
	absPath := filepath.Join(p.Root, relPath)
	return ReplaceInLine(absPath, lineNum, todoPattern, "DONE: $2")
}

var donePattern = regexp.MustCompile(`\bDONE:\s*(.*)`)

func (p *SourceCode) MarkUndone(id string) error {
	relPath, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}
	absPath := filepath.Join(p.Root, relPath)
	return ReplaceInLine(absPath, lineNum, donePattern, "TODO: $1")
}
