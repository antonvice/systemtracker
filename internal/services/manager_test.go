package services

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestStatusFromPIDFileRunning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "service.pid")
	if err := os.WriteFile(path, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		t.Fatal(err)
	}
	status, _ := statusFromPIDFile(path)
	if status != "running" {
		t.Fatalf("expected running for pid 1, got %q", status)
	}
}

func TestStatusFromPIDFileMissing(t *testing.T) {
	status, text := statusFromPIDFile(filepath.Join(t.TempDir(), "missing.pid"))
	if status != "stopped" || text != "No pid file" {
		t.Fatalf("unexpected %q %q", status, text)
	}
}

func TestRunLocalCommand(t *testing.T) {
	manager := NewManager(t.TempDir())
	manifest := Manifest{ID: "demo", Name: "Demo", Group: "Tests", Kind: "process", CWD: t.TempDir()}
	result, err := manager.runLocal(context.Background(), manifest, "status", "printf 'running: pid=123\\n'", manager.StatusTimeout)
	if err != nil {
		t.Fatal(err)
	}
	status, _ := parseStatus(result.Output, result.ExitCode, nil)
	if status != "running" {
		t.Fatalf("expected running, got %q output=%q", status, result.Output)
	}
}
