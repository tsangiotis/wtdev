package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDir_DefaultUsesHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/tmp/fake-home")
	got, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir returned error: %v", err)
	}
	want := filepath.Join("/tmp/fake-home", ".config", "wtdev")
	if got != want {
		t.Errorf("ConfigDir = %q, want %q", got, want)
	}
}

func TestConfigDir_RespectsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	t.Setenv("HOME", "/tmp/fake-home")
	got, err := ConfigDir()
	if err != nil {
		t.Fatalf("ConfigDir returned error: %v", err)
	}
	want := filepath.Join("/tmp/xdg", "wtdev")
	if got != want {
		t.Errorf("ConfigDir = %q, want %q", got, want)
	}
}

func TestEnsureConfigDir_CreatesDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	got, err := EnsureConfigDir()
	if err != nil {
		t.Fatalf("EnsureConfigDir error: %v", err)
	}
	info, err := os.Stat(got)
	if err != nil {
		t.Fatalf("expected dir at %s: %v", got, err)
	}
	if !info.IsDir() {
		t.Errorf("expected directory at %s", got)
	}
}
