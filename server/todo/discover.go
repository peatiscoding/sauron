package todo

import (
	"os"
	"path/filepath"
)

// todoFileNames are filenames recognized as explicit TODO files.
var todoFileNames = map[string]bool{
	"TODO":    true,
	"TODO.md": true,
	"todo":    true,
	"todo.md": true,
}

// Discover finds all Providers for a given repo root.
// Returns one SourceCode provider + one TodoFile provider per TODO file found.
func Discover(root string) []Provider {
	var providers []Provider

	providers = append(providers, &SourceCode{Root: root})

	entries, err := os.ReadDir(root)
	if err != nil {
		return providers
	}

	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if todoFileNames[e.Name()] {
			providers = append(providers, &TodoFile{
				Root:     root,
				FilePath: filepath.Join(root, e.Name()),
				FileName: e.Name(),
			})
		}
	}

	return providers
}
