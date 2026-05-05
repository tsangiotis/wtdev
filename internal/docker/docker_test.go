package docker

import (
	"strings"
	"testing"
)

func TestParsePsLines(t *testing.T) {
	out := strings.Join([]string{
		`{"ID":"abc","Names":"mechbase-feat-foo-web-1","State":"running","Status":"Up 5 minutes"}`,
		`{"ID":"def","Names":"mechbase-feat-foo-celery-1","State":"running","Status":"Up 5 minutes"}`,
		`{"ID":"ghi","Names":"mechbase-feat-foo-postgres-1","State":"exited","Status":"Exited (0) 1 minute ago"}`,
	}, "\n")
	got, err := parsePsLines([]byte(out))
	if err != nil {
		t.Fatalf("parsePsLines: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 containers, got %d", len(got))
	}
	if got[0].State != "running" {
		t.Errorf("first container state = %q", got[0].State)
	}
	if got[2].State != "exited" {
		t.Errorf("third container state = %q", got[2].State)
	}
}

func TestSummarize(t *testing.T) {
	cs := []Container{
		{State: "running"}, {State: "running"}, {State: "exited"},
	}
	s := Summarize(cs)
	if s.Running != 2 || s.Total != 3 {
		t.Errorf("summary: %+v", s)
	}
	if s.Status() != "partial" {
		t.Errorf("status = %q, want partial", s.Status())
	}

	if (Summary{Total: 0, Running: 0}).Status() != "down" {
		t.Errorf("zero/zero should be down")
	}
	if (Summary{Total: 3, Running: 3}).Status() != "up" {
		t.Errorf("all running should be up")
	}
}
