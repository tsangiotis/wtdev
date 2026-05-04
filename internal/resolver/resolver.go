// Package resolver maps a <wt> CLI argument to a unique (project, worktree).
// Lookup order per [design §7.2]:
//  1. flat directory name
//  2. branch name
//  3. path (relative or absolute, prefix match)
//  4. project-qualified <project>/<flat-name>
//  5. cwd, when arg is empty
package resolver

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/tsangiotis/wtdev/internal/git"
	"github.com/tsangiotis/wtdev/internal/registry"
)

// Fixture lets tests inject deterministic data without spinning up real repos.
// At runtime, callers pass a fixture populated from `git worktree list` for
// every registered project (see Task 19's wtdev list for the call site).
type Fixture struct {
	Projects  []registry.Project
	Worktrees map[string][]git.Worktree // keyed by Project.Path
}

// Resolution names the project+worktree the user meant.
type Resolution struct {
	Project  *registry.Project
	Worktree git.Worktree
}

// Resolve returns the unique Resolution matching arg, or an error.
func Resolve(arg string, f Fixture, cwd string) (*Resolution, error) {
	if arg == "" {
		return resolveByCwd(f, cwd)
	}

	// 4. project-qualified
	if i := strings.IndexByte(arg, '/'); i > 0 && !strings.Contains(arg[:i], ".") {
		projectName := arg[:i]
		rest := arg[i+1:]
		// Could still be a branch like "fix/hero-pulse"; check projects list.
		for j := range f.Projects {
			if f.Projects[j].Name == projectName {
				return resolveWithinProject(&f.Projects[j], rest, f)
			}
		}
		// fall through to other strategies if no project matched
	}

	var hits []Resolution
	for i := range f.Projects {
		p := &f.Projects[i]
		for _, wt := range f.Worktrees[p.Path] {
			flat := filepath.Base(wt.Path)
			if flat == arg || wt.Branch == arg || wt.Path == arg {
				hits = append(hits, Resolution{Project: p, Worktree: wt})
			}
		}
	}
	switch len(hits) {
	case 0:
		return nil, fmt.Errorf("no worktree matches %q", arg)
	case 1:
		return &hits[0], nil
	default:
		return nil, ambiguous(arg, hits)
	}
}

func resolveWithinProject(p *registry.Project, arg string, f Fixture) (*Resolution, error) {
	for _, wt := range f.Worktrees[p.Path] {
		flat := filepath.Base(wt.Path)
		if flat == arg || wt.Branch == arg {
			return &Resolution{Project: p, Worktree: wt}, nil
		}
	}
	return nil, fmt.Errorf("no worktree %q in project %q", arg, p.Name)
}

func resolveByCwd(f Fixture, cwd string) (*Resolution, error) {
	if cwd == "" {
		return nil, fmt.Errorf("worktree argument required (no <wt> given and cwd is empty)")
	}
	abs, _ := filepath.Abs(cwd)
	// Find the longest matching worktree path (most specific match).
	var best *Resolution
	var bestLen int
	for i := range f.Projects {
		p := &f.Projects[i]
		for _, wt := range f.Worktrees[p.Path] {
			if abs == wt.Path {
				// Exact match.
				return &Resolution{Project: p, Worktree: wt}, nil
			}
			if strings.HasPrefix(abs+string(filepath.Separator), wt.Path+string(filepath.Separator)) {
				// Prefix match; keep the longest.
				if len(wt.Path) > bestLen {
					best = &Resolution{Project: p, Worktree: wt}
					bestLen = len(wt.Path)
				}
			}
		}
	}
	if best != nil {
		return best, nil
	}
	return nil, fmt.Errorf("worktree argument required (cwd %q is not inside a registered worktree)", cwd)
}

func ambiguous(arg string, hits []Resolution) error {
	var b strings.Builder
	fmt.Fprintf(&b, "ambiguous: %q matches multiple worktrees:\n", arg)
	for _, h := range hits {
		fmt.Fprintf(&b, "  %s/%s  (%s)\n", h.Project.Name, filepath.Base(h.Worktree.Path), h.Worktree.Path)
	}
	b.WriteString("Disambiguate with <project>/<name>.")
	return fmt.Errorf("%s", b.String())
}
