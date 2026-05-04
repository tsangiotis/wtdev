package state

import (
	"context"
	"path/filepath"
	"testing"
)

func TestOpen_CreatesSchema(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	row := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='worktrees'")
	var n int
	if err := row.Scan(&n); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if n != 1 {
		t.Errorf("expected worktrees table to exist, got count=%d", n)
	}
}

func TestOpen_IsIdempotent(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	for i := 0; i < 3; i++ {
		db, err := Open(dbPath)
		if err != nil {
			t.Fatalf("Open #%d: %v", i, err)
		}
		db.Close()
	}
}

func TestUpsertAndList(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.UpsertWorktree(ctx, WorktreeRow{
		ProjectName: "mechbase",
		Slug:        "feat-foo",
		Path:        "/p/feat-foo",
		Branch:      "feat/foo",
		LastSeenAt:  100,
		LastStatus:  "up",
	}); err != nil {
		t.Fatalf("Upsert: %v", err)
	}

	rows, err := db.ListWorktrees(ctx, "mechbase")
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(rows) != 1 || rows[0].Slug != "feat-foo" || rows[0].LastStatus != "up" {
		t.Errorf("unexpected rows: %+v", rows)
	}
}

func TestDeleteWorktree(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "x.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()

	_ = db.UpsertWorktree(ctx, WorktreeRow{ProjectName: "p", Slug: "a", Path: "/a", LastSeenAt: 1})
	_ = db.UpsertWorktree(ctx, WorktreeRow{ProjectName: "p", Slug: "b", Path: "/b", LastSeenAt: 1})

	if err := db.DeleteWorktree(ctx, "p", "a"); err != nil {
		t.Fatalf("DeleteWorktree: %v", err)
	}
	rows, _ := db.ListWorktrees(ctx, "p")
	if len(rows) != 1 || rows[0].Slug != "b" {
		t.Errorf("unexpected rows: %+v", rows)
	}
}

func TestDeleteProject(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "x.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	ctx := context.Background()

	_ = db.UpsertWorktree(ctx, WorktreeRow{ProjectName: "p", Slug: "a", Path: "/a", LastSeenAt: 1})
	_ = db.UpsertWorktree(ctx, WorktreeRow{ProjectName: "q", Slug: "a", Path: "/a2", LastSeenAt: 1})

	if err := db.DeleteProject(ctx, "p"); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	rows, _ := db.ListWorktrees(ctx, "")
	if len(rows) != 1 || rows[0].ProjectName != "q" {
		t.Errorf("unexpected rows: %+v", rows)
	}
}
