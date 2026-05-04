// Package state persists wtdev's per-worktree cache (SQLite, no CGO).
package state

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schemaSQL string

// DB wraps *sql.DB with helpers for the rows wtdev cares about.
type DB struct {
	*sql.DB
}

// Open opens (or creates) the SQLite file at path and applies the schema.
func Open(path string) (*DB, error) {
	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open sqlite %s: %w", path, err)
	}
	if _, err := raw.Exec(schemaSQL); err != nil {
		raw.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	return &DB{DB: raw}, nil
}

// WorktreeRow is one row of the `worktrees` table.
type WorktreeRow struct {
	ProjectName string
	Slug        string
	Path        string
	Branch      string
	LastSeenAt  int64 // unix seconds
	LastStatus  string
}

// UpsertWorktree inserts or replaces a worktree row.
func (db *DB) UpsertWorktree(ctx context.Context, w WorktreeRow) error {
	const q = `
INSERT INTO worktrees(project_name, slug, path, branch, last_seen_at, last_status)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(project_name, slug) DO UPDATE SET
    path=excluded.path,
    branch=excluded.branch,
    last_seen_at=excluded.last_seen_at,
    last_status=excluded.last_status;
`
	_, err := db.ExecContext(ctx, q, w.ProjectName, w.Slug, w.Path, w.Branch, w.LastSeenAt, w.LastStatus)
	return err
}

// ListWorktrees returns rows for a project. Pass "" to return all.
func (db *DB) ListWorktrees(ctx context.Context, project string) ([]WorktreeRow, error) {
	var rows *sql.Rows
	var err error
	if project == "" {
		rows, err = db.QueryContext(ctx, "SELECT project_name, slug, path, branch, last_seen_at, last_status FROM worktrees ORDER BY project_name, slug")
	} else {
		rows, err = db.QueryContext(ctx, "SELECT project_name, slug, path, branch, last_seen_at, last_status FROM worktrees WHERE project_name = ? ORDER BY slug", project)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []WorktreeRow
	for rows.Next() {
		var w WorktreeRow
		var branch sql.NullString
		var status sql.NullString
		if err := rows.Scan(&w.ProjectName, &w.Slug, &w.Path, &branch, &w.LastSeenAt, &status); err != nil {
			return nil, err
		}
		w.Branch = branch.String
		w.LastStatus = status.String
		out = append(out, w)
	}
	return out, rows.Err()
}

// DeleteWorktree removes one row.
func (db *DB) DeleteWorktree(ctx context.Context, project, slug string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM worktrees WHERE project_name = ? AND slug = ?", project, slug)
	return err
}

// DeleteProject removes every row for a project.
func (db *DB) DeleteProject(ctx context.Context, project string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM worktrees WHERE project_name = ?", project)
	return err
}
