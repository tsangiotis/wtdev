// Package docker queries the local Docker engine via the `docker` CLI.
// We shell out so Phase 1 doesn't take on the docker/docker SDK dependency.
package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
)

// Container is the subset of `docker ps --format json` we care about.
type Container struct {
	ID     string `json:"ID"`
	Names  string `json:"Names"`
	State  string `json:"State"`
	Status string `json:"Status"`
}

// ListContainers returns the containers labelled with the given Compose
// project name. The Compose project label is com.docker.compose.project.
func ListContainers(ctx context.Context, project string) ([]Container, error) {
	cmd := exec.CommandContext(ctx, "docker", "ps", "-a",
		"--filter", "label=com.docker.compose.project="+project,
		"--format", "{{json .}}")
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return nil, fmt.Errorf("docker ps failed: %w (stderr: %s)", err, string(ee.Stderr))
		}
		return nil, fmt.Errorf("docker ps failed: %w", err)
	}
	return parsePsLines(out)
}

func parsePsLines(out []byte) ([]Container, error) {
	var cs []Container
	for _, line := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		var c Container
		if err := json.Unmarshal(line, &c); err != nil {
			return nil, fmt.Errorf("parse docker ps line: %w", err)
		}
		cs = append(cs, c)
	}
	return cs, nil
}

// Summary counts running vs total. Status() collapses to a single label.
type Summary struct {
	Running int
	Total   int
}

func Summarize(cs []Container) Summary {
	s := Summary{Total: len(cs)}
	for _, c := range cs {
		if c.State == "running" {
			s.Running++
		}
	}
	return s
}

// Status returns "up", "partial", or "down".
func (s Summary) Status() string {
	if s.Total == 0 {
		return "down"
	}
	if s.Running == s.Total {
		return "up"
	}
	return "partial"
}
