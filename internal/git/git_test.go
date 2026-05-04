package git

import (
	"testing"
)

func TestParsePorcelain(t *testing.T) {
	out := `worktree /Users/t/dev/mechbase-v2
HEAD 1be4884a5b8a3f6e1c2d4e5f6a7b8c9d0e1f2a3b
branch refs/heads/main

worktree /Users/t/dev/mechbase-v2/.worktrees/feat-hero-pulse
HEAD 7e6162e1234567890abcdef1234567890abcdef0
branch refs/heads/fix/hero-pulse-chip-only

worktree /Users/t/dev/mechbase-v2/.worktrees/detached
HEAD aabbccddeeff00112233445566778899aabbccdd
detached
`

	wts, err := ParsePorcelain([]byte(out))
	if err != nil {
		t.Fatalf("ParsePorcelain: %v", err)
	}
	if len(wts) != 3 {
		t.Fatalf("expected 3 worktrees, got %d", len(wts))
	}
	if !wts[0].IsMain {
		t.Errorf("first worktree should be main")
	}
	if wts[0].Branch != "main" {
		t.Errorf("first worktree branch = %q", wts[0].Branch)
	}
	if wts[1].Branch != "fix/hero-pulse-chip-only" {
		t.Errorf("second worktree branch = %q", wts[1].Branch)
	}
	if wts[1].IsMain {
		t.Errorf("second worktree should not be main")
	}
	if wts[2].Branch != "" {
		t.Errorf("detached worktree branch = %q, want empty", wts[2].Branch)
	}
	if !wts[2].Detached {
		t.Errorf("detached flag missing on third worktree")
	}
}

func TestParsePorcelain_Empty(t *testing.T) {
	wts, err := ParsePorcelain([]byte(""))
	if err != nil {
		t.Fatalf("ParsePorcelain: %v", err)
	}
	if len(wts) != 0 {
		t.Errorf("expected 0 worktrees, got %d", len(wts))
	}
}
