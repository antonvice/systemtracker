package services

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirValidatesAndSorts(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "b.yaml"), `
id: beta
name: Beta
group: Workers
kind: process
status: echo stopped
`)
	writeFile(t, filepath.Join(dir, "a.yaml"), `
id: alpha
name: Alpha
group: Apps
kind: process
status: echo running
commands:
  - id: ping
    label: Ping
    run: echo pong
`)

	manifests, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(manifests) != 2 {
		t.Fatalf("expected 2 manifests, got %d", len(manifests))
	}
	if manifests[0].ID != "alpha" {
		t.Fatalf("expected alpha first, got %q", manifests[0].ID)
	}
}

func TestManifestValidationRejectsBadCommand(t *testing.T) {
	manifest := Manifest{
		ID:    "good-id",
		Name:  "Demo",
		Group: "Demo",
		Kind:  "process",
		Commands: []Command{
			{ID: "Bad ID", Label: "Bad", Run: "echo bad"},
		},
	}
	if err := manifest.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestResolvedLocalPaths(t *testing.T) {
	manifest := Manifest{CWD: "/tmp/demo", LogFile: ".local/service.log", PIDFile: "run.pid"}
	if got := manifest.ResolvedLogFile(); got != "/tmp/demo/.local/service.log" {
		t.Fatalf("unexpected log path %q", got)
	}
	if got := manifest.ResolvedPIDFile(); got != "/tmp/demo/run.pid" {
		t.Fatalf("unexpected pid path %q", got)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
