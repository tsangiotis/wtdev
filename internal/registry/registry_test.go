package registry

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_MissingFileReturnsEmptyRegistry(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	r, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(r.Projects) != 0 {
		t.Errorf("expected empty registry, got %d projects", len(r.Projects))
	}
}

func TestSaveAndLoad_RoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)

	r := &Registry{Projects: []Project{
		{Name: "mechbase", Path: "/Users/t/dev/mechbase-v2", ConfigHash: "abc123"},
	}}
	if err := r.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(loaded.Projects) != 1 {
		t.Fatalf("expected 1 project, got %d", len(loaded.Projects))
	}
	got := loaded.Projects[0]
	if got.Name != "mechbase" || got.Path != "/Users/t/dev/mechbase-v2" || got.ConfigHash != "abc123" {
		t.Errorf("round-trip mismatch: %+v", got)
	}

	// File permissions should be 0600.
	regPath := filepath.Join(dir, "wtdev", "projects.json")
	info, err := os.Stat(regPath)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("file mode = %v, want 0600", info.Mode().Perm())
	}
}

func TestAdd_ReplacesExistingByPath(t *testing.T) {
	r := &Registry{}
	r.Add(Project{Name: "a", Path: "/p", ConfigHash: "h1"})
	r.Add(Project{Name: "b", Path: "/p", ConfigHash: "h2"})

	if len(r.Projects) != 1 {
		t.Fatalf("expected 1 project (replaced), got %d", len(r.Projects))
	}
	if r.Projects[0].Name != "b" || r.Projects[0].ConfigHash != "h2" {
		t.Errorf("not replaced: %+v", r.Projects[0])
	}
}

func TestRemove(t *testing.T) {
	r := &Registry{}
	r.Add(Project{Name: "a", Path: "/p1"})
	r.Add(Project{Name: "b", Path: "/p2"})
	if !r.Remove("/p1") {
		t.Errorf("Remove returned false for present project")
	}
	if r.Remove("/missing") {
		t.Errorf("Remove returned true for absent project")
	}
	if len(r.Projects) != 1 || r.Projects[0].Path != "/p2" {
		t.Errorf("unexpected remaining projects: %+v", r.Projects)
	}
}
