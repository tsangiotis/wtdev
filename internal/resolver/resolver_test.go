package resolver

import (
	"strings"
	"testing"

	"github.com/tsangiotis/wtdev/internal/git"
	"github.com/tsangiotis/wtdev/internal/registry"
)

func makeFixture() Fixture {
	return Fixture{
		Projects: []registry.Project{
			{Name: "mechbase", Path: "/repo/mech"},
			{Name: "maintnode", Path: "/repo/maint"},
		},
		Worktrees: map[string][]git.Worktree{
			"/repo/mech": {
				{Path: "/repo/mech", Branch: "main", IsMain: true},
				{Path: "/repo/mech/.worktrees/feat-hero-pulse", Branch: "fix/hero-pulse-chip-only"},
				{Path: "/repo/mech/.worktrees/fix-hero-pulse", Branch: "fix/hero-pulse-other"},
			},
			"/repo/maint": {
				{Path: "/repo/maint", Branch: "main", IsMain: true},
			},
		},
	}
}

func TestResolve_FlatNameUnique(t *testing.T) {
	f := makeFixture()
	res, err := Resolve("feat-hero-pulse", f, "")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if res.Project.Name != "mechbase" || res.Worktree.Branch != "fix/hero-pulse-chip-only" {
		t.Errorf("got %+v", res)
	}
}

func TestResolve_BranchNameUnique(t *testing.T) {
	f := makeFixture()
	res, err := Resolve("fix/hero-pulse-other", f, "")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if res.Worktree.Branch != "fix/hero-pulse-other" {
		t.Errorf("got %+v", res)
	}
}

func TestResolve_ProjectQualified(t *testing.T) {
	f := makeFixture()
	res, err := Resolve("mechbase/feat-hero-pulse", f, "")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if res.Project.Name != "mechbase" {
		t.Errorf("project = %q", res.Project.Name)
	}
}

func TestResolve_AmbiguousErrorListsCandidates(t *testing.T) {
	f := Fixture{
		Projects: []registry.Project{
			{Name: "a", Path: "/a"},
			{Name: "b", Path: "/b"},
		},
		Worktrees: map[string][]git.Worktree{
			"/a": {{Path: "/a/.worktrees/foo", Branch: "feat/foo"}},
			"/b": {{Path: "/b/.worktrees/foo", Branch: "feat/foo"}},
		},
	}
	_, err := Resolve("foo", f, "")
	if err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguous error, got %v", err)
	}
}

func TestResolve_NoMatchError(t *testing.T) {
	f := makeFixture()
	_, err := Resolve("nope", f, "")
	if err == nil || !strings.Contains(err.Error(), "no worktree") {
		t.Errorf("expected no-match error, got %v", err)
	}
}

func TestResolve_DefaultsToCwd(t *testing.T) {
	f := makeFixture()
	res, err := Resolve("", f, "/repo/mech/.worktrees/feat-hero-pulse")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if res.Worktree.Path != "/repo/mech/.worktrees/feat-hero-pulse" {
		t.Errorf("got %+v", res)
	}
}
