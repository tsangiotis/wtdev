package config

import "testing"

func TestRender_Substitutes(t *testing.T) {
	v := Vars{Name: "mechbase", Slug: "feat-foo", Project: "mechbase-feat-foo", Branch: "feat/foo"}
	got := Render("http://{slug}.{name}.localhost", v)
	want := "http://feat-foo.mechbase.localhost"
	if got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

func TestRender_LeavesUnknownPlaceholdersAlone(t *testing.T) {
	v := Vars{Name: "x"}
	got := Render("hello {name} {nope}", v)
	want := "hello x {nope}"
	if got != want {
		t.Errorf("Render = %q, want %q", got, want)
	}
}

func TestVars_ResolveSlug_DirnameMode(t *testing.T) {
	c := &Config{Name: "mechbase", SlugFrom: "dirname"}
	c.WithDefaults()
	got := ResolveSlug(c, "/repo/.worktrees/feat-hero-pulse", "fix/hero-pulse-chip-only", false)
	if got != "feat-hero-pulse" {
		t.Errorf("got %q", got)
	}
}

func TestVars_ResolveSlug_BranchMode(t *testing.T) {
	c := &Config{Name: "mechbase", SlugFrom: "branch"}
	c.WithDefaults()
	got := ResolveSlug(c, "/repo/.worktrees/whatever", "fix/hero-pulse", false)
	if got != "fix-hero-pulse" {
		t.Errorf("got %q", got)
	}
}

func TestVars_ResolveSlug_RegexMode(t *testing.T) {
	c := &Config{Name: "mechbase", SlugFrom: "regex:^feat/(.+)$"}
	c.WithDefaults()
	got := ResolveSlug(c, "/repo/.worktrees/whatever", "feat/cool-thing", false)
	if got != "cool-thing" {
		t.Errorf("got %q", got)
	}
}

func TestVars_ResolveSlug_MainCheckoutUsesName(t *testing.T) {
	c := &Config{Name: "mechbase", SlugFrom: "dirname"}
	c.WithDefaults()
	got := ResolveSlug(c, "/repo", "main", true)
	if got != "mechbase" {
		t.Errorf("main checkout slug = %q, want %q", got, "mechbase")
	}
}

func TestExportEnv_HasExpectedKeys(t *testing.T) {
	v := Vars{Name: "mechbase", Slug: "feat-foo", Project: "mechbase-feat-foo", Branch: "feat/foo", URL: "http://feat-foo.mechbase.localhost"}
	env := v.ExportEnv()

	want := map[string]string{
		"WTDEV_NAME":           "mechbase",
		"WTDEV_SLUG":           "feat-foo",
		"WTDEV_PROJECT":        "mechbase-feat-foo",
		"WTDEV_BRANCH":         "feat/foo",
		"WTDEV_URL":            "http://feat-foo.mechbase.localhost",
		"WTDEV_HOSTNAME":       "feat-foo.mechbase.localhost",
		"COMPOSE_PROJECT_NAME": "mechbase-feat-foo",
	}
	for k, w := range want {
		if got := envLookup(env, k); got != w {
			t.Errorf("%s = %q, want %q", k, got, w)
		}
	}
}

func envLookup(env []string, key string) string {
	prefix := key + "="
	for _, e := range env {
		if len(e) > len(prefix) && e[:len(prefix)] == prefix {
			return e[len(prefix):]
		}
	}
	return ""
}
