CREATE TABLE IF NOT EXISTS schema_version (
    version INTEGER PRIMARY KEY
);
INSERT OR IGNORE INTO schema_version(version) VALUES (1);

CREATE TABLE IF NOT EXISTS worktrees (
    project_name  TEXT NOT NULL,
    slug          TEXT NOT NULL,
    path          TEXT NOT NULL,
    branch        TEXT,
    last_seen_at  INTEGER NOT NULL,
    last_status   TEXT,
    PRIMARY KEY (project_name, slug)
);
CREATE INDEX IF NOT EXISTS idx_worktrees_status ON worktrees(last_status);
