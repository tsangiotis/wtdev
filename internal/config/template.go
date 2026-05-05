package config

import (
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

// Vars holds the values available to {name}/{slug}/{project}/{branch} templating
// and to the WTDEV_* environment variables exported to lifecycle commands.
type Vars struct {
	Name    string
	Slug    string
	Project string
	Branch  string
	URL     string // pre-rendered url: from config (after templating)
}

// Render does plain {key} substitution. Unknown placeholders are left alone so
// users see them in error messages rather than getting silent empty strings.
func Render(template string, v Vars) string {
	repl := strings.NewReplacer(
		"{name}", v.Name,
		"{slug}", v.Slug,
		"{project}", v.Project,
		"{branch}", v.Branch,
	)
	return repl.Replace(template)
}

// ResolveSlug computes the {slug} value per the config's slug_from rule.
// For the main checkout (isMain=true), slug is always config.Name.
func ResolveSlug(c *Config, worktreePath, branch string, isMain bool) string {
	if isMain {
		return c.Name
	}
	switch {
	case c.SlugFrom == "branch":
		return sanitizeBranchToSlug(branch)
	case strings.HasPrefix(c.SlugFrom, "regex:"):
		pattern := strings.TrimPrefix(c.SlugFrom, "regex:")
		re := regexp.MustCompile(pattern) // already validated
		m := re.FindStringSubmatch(branch)
		if len(m) >= 2 {
			return m[1]
		}
		// Fallback to dirname if the regex doesn't match.
		return filepath.Base(worktreePath)
	default: // "dirname"
		return filepath.Base(worktreePath)
	}
}

// sanitizeBranchToSlug turns "fix/hero-pulse" into "fix-hero-pulse".
func sanitizeBranchToSlug(branch string) string {
	s := strings.ReplaceAll(branch, "/", "-")
	// strip anything that isn't safe for hostnames / fs
	s = regexp.MustCompile(`[^a-zA-Z0-9-]`).ReplaceAllString(s, "-")
	s = strings.ToLower(s)
	return strings.Trim(s, "-")
}

// ExportEnv returns the full set of WTDEV_* environment lines (in os/exec
// "KEY=value" form) for handing to a lifecycle command.
func (v Vars) ExportEnv() []string {
	env := []string{
		"WTDEV_NAME=" + v.Name,
		"WTDEV_SLUG=" + v.Slug,
		"WTDEV_PROJECT=" + v.Project,
		"WTDEV_BRANCH=" + v.Branch,
		"WTDEV_URL=" + v.URL,
		"WTDEV_HOSTNAME=" + hostFromURL(v.URL),
		"COMPOSE_PROJECT_NAME=" + v.Project,
	}
	return env
}

func hostFromURL(s string) string {
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Host
}
