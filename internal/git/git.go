// Package git wraps the bits of `git worktree` we use.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Worktree describes one entry from `git worktree list --porcelain`.
type Worktree struct {
	Path     string // absolute path to the checkout
	HEAD     string // commit SHA
	Branch   string // short branch name, "" if detached
	IsMain   bool   // first entry returned by git is the main checkout
	Detached bool
}

// List runs `git worktree list --porcelain` from repoPath and parses output.
func List(ctx context.Context, repoPath string) ([]Worktree, error) {
	cmd := exec.CommandContext(ctx, "git", "-C", repoPath, "worktree", "list", "--porcelain")
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("git worktree list failed: %w (stderr: %s)", err, string(ee.Stderr))
		}
		return nil, fmt.Errorf("git worktree list failed: %w", err)
	}
	return ParsePorcelain(out)
}

// ParsePorcelain decodes the output of `git worktree list --porcelain`.
// Records are separated by blank lines; the first record is the main checkout.
func ParsePorcelain(data []byte) ([]Worktree, error) {
	var (
		out  []Worktree
		curr Worktree
		have bool
	)
	flush := func() {
		if !have {
			return
		}
		if len(out) == 0 {
			curr.IsMain = true
		}
		out = append(out, curr)
		curr = Worktree{}
		have = false
	}
	for _, line := range bytes.Split(data, []byte("\n")) {
		s := strings.TrimRight(string(line), "\r")
		if s == "" {
			flush()
			continue
		}
		switch {
		case strings.HasPrefix(s, "worktree "):
			curr.Path = strings.TrimPrefix(s, "worktree ")
			have = true
		case strings.HasPrefix(s, "HEAD "):
			curr.HEAD = strings.TrimPrefix(s, "HEAD ")
		case strings.HasPrefix(s, "branch "):
			curr.Branch = strings.TrimPrefix(strings.TrimPrefix(s, "branch "), "refs/heads/")
		case s == "detached":
			curr.Detached = true
		}
	}
	flush()
	return out, nil
}
