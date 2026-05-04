package lifecycle

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/git"
)

func writeConfig(t *testing.T, dir, body string) string {
	t.Helper()
	p := filepath.Join(dir, ".wtdev.yml")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return p
}

func TestUp_RunsCommandWithEnv(t *testing.T) {
	dir := t.TempDir()
	wtDir := filepath.Join(dir, ".worktrees", "feat-foo")
	if err := os.MkdirAll(wtDir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, dir, `name: demo
up: 'echo UP $WTDEV_SLUG > $PWD/up.log'
down: echo DOWN
`)

	c := loadConfig(t, dir)
	wt := git.Worktree{Path: wtDir, Branch: "feat/foo"}

	var stdout bytes.Buffer
	svc := Service{Config: c, Worktree: wt, Stdout: &stdout, Stderr: &stdout}
	if err := svc.Up(context.Background(), UpOpts{NoWait: true}); err != nil {
		t.Fatalf("Up: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(wtDir, "up.log"))
	if err != nil {
		t.Fatalf("read up.log: %v", err)
	}
	if string(got) != "UP feat-foo\n" {
		t.Errorf("up.log = %q", string(got))
	}
}

func TestUp_WaitsForHealth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	dir := t.TempDir()
	wtDir := filepath.Join(dir, ".worktrees", "feat-foo")
	_ = os.MkdirAll(wtDir, 0o755)

	writeConfig(t, dir, `name: demo
up: echo up
down: echo down
url: `+srv.URL+`
health: `+srv.URL+`
`)

	c := loadConfig(t, dir)
	wt := git.Worktree{Path: wtDir, Branch: "feat/foo"}

	svc := Service{Config: c, Worktree: wt}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := svc.Up(ctx, UpOpts{TimeoutSec: 5}); err != nil {
		t.Fatalf("Up: %v", err)
	}
}

func TestUp_HealthTimeoutReturnsError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(503)
	}))
	defer srv.Close()

	dir := t.TempDir()
	wtDir := filepath.Join(dir, ".worktrees", "feat-foo")
	_ = os.MkdirAll(wtDir, 0o755)

	writeConfig(t, dir, `name: demo
up: echo up
down: echo down
url: `+srv.URL+`
health: `+srv.URL+`
`)

	c := loadConfig(t, dir)
	wt := git.Worktree{Path: wtDir, Branch: "feat/foo"}

	svc := Service{Config: c, Worktree: wt}
	err := svc.Up(context.Background(), UpOpts{TimeoutSec: 1})
	if err == nil {
		t.Fatalf("expected timeout error")
	}
}

func TestDown_RunsCommand(t *testing.T) {
	dir := t.TempDir()
	wtDir := filepath.Join(dir, ".worktrees", "feat-foo")
	_ = os.MkdirAll(wtDir, 0o755)

	writeConfig(t, dir, `name: demo
up: echo up
down: 'echo DOWN $WTDEV_SLUG > $PWD/down.log'
`)

	c := loadConfig(t, dir)
	wt := git.Worktree{Path: wtDir, Branch: "feat/foo"}

	svc := Service{Config: c, Worktree: wt}
	if err := svc.Down(context.Background(), DownOpts{}); err != nil {
		t.Fatalf("Down: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(wtDir, "down.log"))
	if err != nil {
		t.Fatalf("read down.log: %v", err)
	}
	if string(got) != "DOWN feat-foo\n" {
		t.Errorf("down.log = %q", string(got))
	}
}

func loadConfig(t *testing.T, dir string) *config.Config {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, ".wtdev.yml"))
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	c, err := config.Parse(data)
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	c.WithDefaults()
	return c
}
