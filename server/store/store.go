package store

// Store persists and retrieves known repository roots.
type Store interface {
	// Load returns all stored repo roots.
	Load() ([]string, error)
	// Save persists the given repo roots.
	Save(roots []string) error
	// Add appends a repo root if not already present. Returns true if added.
	Add(root string) (bool, error)
	// Remove deletes a repo root. Returns true if removed.
	Remove(root string) (bool, error)
}
