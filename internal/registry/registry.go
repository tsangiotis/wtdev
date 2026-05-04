// Package registry persists the list of repos wtdev knows about.
package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/tsangiotis/wtdev/internal/paths"
)

// Project is a single repo registered with wtdev.
type Project struct {
	Name         string    `json:"name"`
	Path         string    `json:"path"`           // absolute repo root
	ConfigHash   string    `json:"config_hash"`    // sha256 of .wtdev.yml
	RegisteredAt time.Time `json:"registered_at"`
}

// Registry is the on-disk projects.json.
type Registry struct {
	Projects []Project `json:"projects"`
}

// Load reads the registry from disk. A missing file is not an error and
// returns an empty registry.
func Load() (*Registry, error) {
	path, err := paths.RegistryFile()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Registry{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var r Registry
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &r, nil
}

// Save writes the registry atomically (write + rename) with mode 0600.
func (r *Registry) Save() error {
	dir, err := paths.EnsureConfigDir()
	if err != nil {
		return err
	}
	path, err := paths.RegistryFile()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "projects-*.json.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Add inserts a project, replacing any existing entry with the same Path.
func (r *Registry) Add(p Project) {
	if p.RegisteredAt.IsZero() {
		p.RegisteredAt = time.Now().UTC()
	}
	for i := range r.Projects {
		if r.Projects[i].Path == p.Path {
			r.Projects[i] = p
			return
		}
	}
	r.Projects = append(r.Projects, p)
}

// Remove drops the project with the given path. Returns true if removed.
func (r *Registry) Remove(path string) bool {
	for i := range r.Projects {
		if r.Projects[i].Path == path {
			r.Projects = append(r.Projects[:i], r.Projects[i+1:]...)
			return true
		}
	}
	return false
}

// FindByPath returns the project rooted at path, or nil.
func (r *Registry) FindByPath(path string) *Project {
	for i := range r.Projects {
		if r.Projects[i].Path == path {
			return &r.Projects[i]
		}
	}
	return nil
}
