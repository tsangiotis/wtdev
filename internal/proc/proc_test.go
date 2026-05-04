package proc

import (
	"bytes"
	"context"
	"runtime"
	"strings"
	"testing"
)

func TestRun_PassesEnvAndCwd(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("posix-shell test")
	}
	dir := t.TempDir()
	var stdout bytes.Buffer
	r := Runner{Stdout: &stdout, Stderr: &stdout}

	err := r.Run(context.Background(), "echo $WTDEV_NAME @ $(pwd)", dir, []string{"WTDEV_NAME=mechbase"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	got := stdout.String()
	if !strings.Contains(got, "mechbase") {
		t.Errorf("stdout missing env: %q", got)
	}
	if !strings.Contains(got, dir) {
		t.Errorf("stdout missing cwd: %q (want substr %q)", got, dir)
	}
}

func TestRun_NonZeroExitReturnsError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("posix-shell test")
	}
	r := Runner{}
	err := r.Run(context.Background(), "exit 7", t.TempDir(), nil)
	if err == nil {
		t.Fatalf("expected error from non-zero exit")
	}
}
