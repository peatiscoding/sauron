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

// todoPattern matches TODO: and FIXME: only when preceded by a comment marker
// (line must start with optional whitespace then a comment prefix).
var todoPattern = regexp.MustCompile(`^(\s*(?://|#|--|;|%|/\*|\*|<!--)\s*)(TODO|FIXME):\s*(.*)`)

// commentPrefixPattern extracts leading comment marker from a line.
var commentPrefixPattern = regexp.MustCompile(`^(\s*(?://|#|--|;|%|/\*|\*|<!--)\s*)`)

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

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	relPath, _ := filepath.Rel(root, path)
	var items []Item

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		matches := todoPattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		startLine := i + 1 // 1-indexed line of TODO: keyword
		prefixMatch := matches[1]
		text := strings.TrimSpace(matches[3])

		// Collect continuation lines: same comment prefix, no new TODO/FIXME
		for i+1 < len(lines) {
			next := lines[i+1]
			if prefixMatch == "" {
				break
			}
			if !strings.HasPrefix(next, prefixMatch) {
				break
			}
			rest := next[len(prefixMatch):]
			if todoPattern.MatchString(next) {
				break
			}
			if strings.TrimSpace(rest) == "" {
				break
			}
			text += "\n" + strings.TrimSpace(rest)
			i++
		}

		items = append(items, Item{
			File:     relPath,
			Line:     startLine,
			Category: matches[2],
			Text:     text,
			Context:  strings.TrimSpace(line),
			ID:       fmt.Sprintf("%s:%d", relPath, startLine),
		})
	}
	return items, nil
}

func (p *SourceCode) MarkDone(id string) error {
	relPath, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}
	absPath := filepath.Join(p.Root, relPath)
	return ReplaceInLine(absPath, lineNum, todoPattern, "${1}DONE: $3")
}

var donePattern = regexp.MustCompile(`^(\s*(?://|#|--|;|%|/\*|\*|<!--)\s*)DONE:\s*(.*)`)

func (p *SourceCode) MarkUndone(id string) error {
	relPath, lineNum, err := ParseID(id)
	if err != nil {
		return err
	}
	absPath := filepath.Join(p.Root, relPath)
	return ReplaceInLine(absPath, lineNum, donePattern, "${1}TODO: $2")
}
