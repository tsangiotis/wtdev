// Package config parses and validates wtdev's per-repo .wtdev.yml file.
package config

import (
	"fmt"
	"regexp"
	"time"

	"github.com/goccy/go-yaml"
)

// Config is the parsed contents of .wtdev.yml.
type Config struct {
	Name           string `yaml:"name"`
	WorktreesDir   string `yaml:"worktrees_dir"`
	SlugFrom       string `yaml:"slug_from"`
	Up             string `yaml:"up"`
	Down           string `yaml:"down"`
	Logs           string `yaml:"logs"`
	Shell          string `yaml:"shell"`
	URL            string `yaml:"url"`
	Health         string `yaml:"health"`
	HealthInterval string `yaml:"health_interval"`
	ProjectName    string `yaml:"project_name"`
	AutoUp         string `yaml:"auto_up"`
	AutoDown       string `yaml:"auto_down"`
}

// Parse reads YAML bytes into a Config. Defaults are NOT applied.
func Parse(data []byte) (*Config, error) {
	var c Config
	if err := yaml.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse .wtdev.yml: %w", err)
	}
	return &c, nil
}

var nameRE = regexp.MustCompile(`^[a-z0-9-]+$`)

// Validate enforces required fields and field shapes. It does not apply defaults.
func (c *Config) Validate() error {
	if c.Name == "" {
		return fmt.Errorf("config: `name` is required")
	}
	if !nameRE.MatchString(c.Name) || len(c.Name) > 32 {
		return fmt.Errorf("config: `name` must match [a-z0-9-]+ and be at most 32 chars; got %q", c.Name)
	}
	if c.Up == "" {
		return fmt.Errorf("config: `up` is required")
	}
	if c.Down == "" {
		return fmt.Errorf("config: `down` is required")
	}
	if c.AutoUp != "" && c.AutoUp != "never" && c.AutoUp != "on_create" {
		return fmt.Errorf("config: `auto_up` must be one of [never, on_create]; got %q", c.AutoUp)
	}
	if c.AutoDown != "" && c.AutoDown != "never" && c.AutoDown != "on_remove" {
		return fmt.Errorf("config: `auto_down` must be one of [never, on_remove]; got %q", c.AutoDown)
	}
	if c.SlugFrom != "" {
		if err := validateSlugFrom(c.SlugFrom); err != nil {
			return err
		}
	}
	if c.HealthInterval != "" {
		if _, err := time.ParseDuration(c.HealthInterval); err != nil {
			return fmt.Errorf("config: `health_interval` is not a valid duration (%q): %w", c.HealthInterval, err)
		}
	}
	return nil
}

// WithDefaults fills any unset optional fields with their documented defaults.
// It does not mutate fields the user set explicitly. Required fields (Name, Up,
// Down) are NOT defaulted — call Validate() first or after.
func (c *Config) WithDefaults() {
	if c.WorktreesDir == "" {
		c.WorktreesDir = ".worktrees"
	}
	if c.SlugFrom == "" {
		c.SlugFrom = "dirname"
	}
	if c.Logs == "" {
		c.Logs = "docker compose logs -f"
	}
	if c.Shell == "" {
		c.Shell = "docker compose exec web bash"
	}
	if c.HealthInterval == "" {
		c.HealthInterval = "15s"
	}
	if c.ProjectName == "" {
		c.ProjectName = "{name}-{slug}"
	}
	if c.AutoUp == "" {
		c.AutoUp = "never"
	}
	if c.AutoDown == "" {
		c.AutoDown = "on_remove"
	}
}

func validateSlugFrom(s string) error {
	switch s {
	case "dirname", "branch":
		return nil
	}
	const prefix = "regex:"
	if len(s) > len(prefix) && s[:len(prefix)] == prefix {
		pattern := s[len(prefix):]
		re, err := regexp.Compile(pattern)
		if err != nil {
			return fmt.Errorf("config: `slug_from` regex is invalid: %w", err)
		}
		if re.NumSubexp() != 1 {
			return fmt.Errorf("config: `slug_from` regex must have exactly one capture group; got %d in %q", re.NumSubexp(), pattern)
		}
		return nil
	}
	return fmt.Errorf("config: `slug_from` must be one of [dirname, branch] or `regex:<pattern>`; got %q", s)
}
