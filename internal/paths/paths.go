// Package paths resolves filesystem locations used by wtdev.
package paths

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigDir returns the absolute path to wtdev's config directory.
// Honors $XDG_CONFIG_HOME, falls back to $HOME/.config/wtdev.
func ConfigDir() (string, error) {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "wtdev"), nil
	}
	home := os.Getenv("HOME")
	if home == "" {
		return "", fmt.Errorf("neither $XDG_CONFIG_HOME nor $HOME is set")
	}
	return filepath.Join(home, ".config", "wtdev"), nil
}

// EnsureConfigDir returns ConfigDir(), creating it (mode 0700) if absent.
func EnsureConfigDir() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create %s: %w", dir, err)
	}
	return dir, nil
}

// RegistryFile is the path of the global project registry JSON.
func RegistryFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "projects.json"), nil
}

// StateFile is the path of the SQLite state cache.
func StateFile() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "state.db"), nil
}
