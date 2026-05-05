// Package proc runs user-defined shell commands with cwd and env injection.
package proc

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// Runner runs commands. Stdout/Stderr default to os.Stdout/os.Stderr.
type Runner struct {
	Stdout io.Writer
	Stderr io.Writer
	Stdin  io.Reader
}

// Run executes `sh -c <command>` with cwd=dir, prepending extraEnv to the
// inherited environment.
func (r Runner) Run(ctx context.Context, command, dir string, extraEnv []string) error {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)
	if r.Stdout != nil {
		cmd.Stdout = r.Stdout
	} else {
		cmd.Stdout = os.Stdout
	}
	if r.Stderr != nil {
		cmd.Stderr = r.Stderr
	} else {
		cmd.Stderr = os.Stderr
	}
	if r.Stdin != nil {
		cmd.Stdin = r.Stdin
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("command failed (%q): %w", command, err)
	}
	return nil
}
