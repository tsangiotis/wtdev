package config

import (
	"strings"
	"testing"
)

func TestParse_Minimal(t *testing.T) {
	src := `
name: my-app
up: docker compose up -d
down: docker compose down
`
	c, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if c.Name != "my-app" {
		t.Errorf("Name = %q", c.Name)
	}
	if c.Up != "docker compose up -d" {
		t.Errorf("Up = %q", c.Up)
	}
	if c.Down != "docker compose down" {
		t.Errorf("Down = %q", c.Down)
	}
}

func TestValidate_RequiresName(t *testing.T) {
	c := &Config{Up: "x", Down: "y"}
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), "name") {
		t.Errorf("expected name error, got %v", err)
	}
}

func TestValidate_RequiresUpAndDown(t *testing.T) {
	c := &Config{Name: "x"}
	err := c.Validate()
	if err == nil {
		t.Fatalf("expected error for missing up/down")
	}
	if !strings.Contains(err.Error(), "up") {
		t.Errorf("expected up error, got %v", err)
	}
}

func TestValidate_NamePattern(t *testing.T) {
	for _, bad := range []string{"Bad Name", "WithCAPS", "has_underscore", "looooooooooooooooooooooooooooooooooooong-name-over-32-chars"} {
		c := &Config{Name: bad, Up: "x", Down: "y"}
		if err := c.Validate(); err == nil {
			t.Errorf("expected error for name %q", bad)
		}
	}
	for _, good := range []string{"mechbase", "my-app", "abc123", "a"} {
		c := &Config{Name: good, Up: "x", Down: "y"}
		if err := c.Validate(); err != nil {
			t.Errorf("unexpected error for name %q: %v", good, err)
		}
	}
}

func TestValidate_AutoUpEnum(t *testing.T) {
	c := &Config{Name: "x", Up: "u", Down: "d", AutoUp: "sometimes"}
	if err := c.Validate(); err == nil {
		t.Errorf("expected error for invalid auto_up")
	}
}

func TestValidate_SlugFromRegexMustHaveCaptureGroup(t *testing.T) {
	c := &Config{Name: "x", Up: "u", Down: "d", SlugFrom: "regex:^feat-.*$"}
	if err := c.Validate(); err == nil {
		t.Errorf("expected error for regex without capture group")
	}
	c.SlugFrom = "regex:^feat-(.*)$"
	if err := c.Validate(); err != nil {
		t.Errorf("unexpected error for regex with capture group: %v", err)
	}
}

func TestWithDefaults_FillsBlanks(t *testing.T) {
	c := &Config{Name: "my-app", Up: "u", Down: "d"}
	c.WithDefaults()
	if c.WorktreesDir != ".worktrees" {
		t.Errorf("WorktreesDir = %q", c.WorktreesDir)
	}
	if c.SlugFrom != "dirname" {
		t.Errorf("SlugFrom = %q", c.SlugFrom)
	}
	if c.Logs != "docker compose logs -f" {
		t.Errorf("Logs = %q", c.Logs)
	}
	if c.Shell != "docker compose exec web bash" {
		t.Errorf("Shell = %q", c.Shell)
	}
	if c.HealthInterval != "15s" {
		t.Errorf("HealthInterval = %q", c.HealthInterval)
	}
	if c.ProjectName != "{name}-{slug}" {
		t.Errorf("ProjectName = %q", c.ProjectName)
	}
	if c.AutoUp != "never" {
		t.Errorf("AutoUp = %q", c.AutoUp)
	}
	if c.AutoDown != "on_remove" {
		t.Errorf("AutoDown = %q", c.AutoDown)
	}
}

func TestWithDefaults_DoesNotOverrideExplicitValues(t *testing.T) {
	c := &Config{
		Name: "my-app", Up: "u", Down: "d",
		WorktreesDir: "trees", SlugFrom: "branch",
		Logs: "tail", Shell: "sh", HealthInterval: "30s",
		ProjectName: "x-{slug}", AutoUp: "on_create", AutoDown: "never",
	}
	c.WithDefaults()
	if c.WorktreesDir != "trees" || c.SlugFrom != "branch" || c.Logs != "tail" || c.Shell != "sh" || c.HealthInterval != "30s" || c.ProjectName != "x-{slug}" || c.AutoUp != "on_create" || c.AutoDown != "never" {
		t.Errorf("defaults overrode explicit values: %+v", c)
	}
}
