// Package lifecycle orchestrates `up` and `down` for a single worktree.
package lifecycle

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"github.com/tsangiotis/wtdev/internal/config"
	"github.com/tsangiotis/wtdev/internal/git"
	"github.com/tsangiotis/wtdev/internal/proc"
)

// Service runs lifecycle commands against one worktree.
type Service struct {
	Config   *config.Config
	Worktree git.Worktree
	Stdout   io.Writer
	Stderr   io.Writer
}

// UpOpts controls Up behaviour.
type UpOpts struct {
	NoWait     bool
	TimeoutSec int // 0 → 120s
}

// DownOpts controls Down behaviour.
type DownOpts struct {
	Volumes bool // not used in v1; reserved for `--volumes` flag
}

// Up runs the configured `up:` command, then (unless NoWait) waits until the
// stack is reachable. Readiness = HTTP 2xx from `health:` if configured;
// otherwise just the `up:` command exiting 0.
func (s *Service) Up(ctx context.Context, opts UpOpts) error {
	v := s.vars()
	runner := proc.Runner{Stdout: s.Stdout, Stderr: s.Stderr}
	if err := runner.Run(ctx, s.Config.Up, s.Worktree.Path, v.ExportEnv()); err != nil {
		return fmt.Errorf("up command failed: %w", err)
	}
	if opts.NoWait || s.Config.Health == "" {
		return nil
	}
	return s.waitHealth(ctx, config.Render(s.Config.Health, v), opts.TimeoutSec)
}

// Down runs the configured `down:` command.
func (s *Service) Down(ctx context.Context, _ DownOpts) error {
	v := s.vars()
	runner := proc.Runner{Stdout: s.Stdout, Stderr: s.Stderr}
	if err := runner.Run(ctx, s.Config.Down, s.Worktree.Path, v.ExportEnv()); err != nil {
		return fmt.Errorf("down command failed: %w", err)
	}
	return nil
}

func (s *Service) vars() config.Vars {
	slug := config.ResolveSlug(s.Config, s.Worktree.Path, s.Worktree.Branch, s.Worktree.IsMain)
	v := config.Vars{
		Name:   s.Config.Name,
		Slug:   slug,
		Branch: s.Worktree.Branch,
	}
	v.Project = config.Render(s.Config.ProjectName, v)
	v.URL = config.Render(s.Config.URL, v)
	return v
}

// URLForOpen returns the templated url: for this worktree (used by `wtdev open`).
func (s *Service) URLForOpen() string {
	return s.vars().URL
}

// Project returns the templated COMPOSE_PROJECT_NAME for this worktree.
func (s *Service) Project() string {
	return s.vars().Project
}

// WorktreeFlatName returns the directory base name (used as TUI label / slug
// fallback).
func (s *Service) WorktreeFlatName() string {
	return filepath.Base(s.Worktree.Path)
}

func (s *Service) waitHealth(ctx context.Context, healthURL string, timeoutSec int) error {
	if timeoutSec == 0 {
		timeoutSec = 120
	}
	deadline := time.Now().Add(time.Duration(timeoutSec) * time.Second)
	tick := time.NewTicker(1 * time.Second)
	defer tick.Stop()
	client := &http.Client{Timeout: 1 * time.Second}

	for {
		req, err := http.NewRequestWithContext(ctx, "GET", healthURL, nil)
		if err != nil {
			return fmt.Errorf("invalid health URL %q: %w", healthURL, err)
		}
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("health probe failed after %ds (last URL: %s)", timeoutSec, healthURL)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}
