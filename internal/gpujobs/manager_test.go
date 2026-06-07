package gpujobs

import (
	"strings"
	"testing"
	"time"
)

func TestSanitizeProject(t *testing.T) {
	got := sanitize("My.Project 01!")
	if got != "my-project-01" {
		t.Fatalf("got %q", got)
	}
}

func TestParseGPUStatus(t *testing.T) {
	var status GPUStatus
	parseGPUStatus(strings.Join([]string{
		"__CPU__24",
		"__MEM__64000,12000,52000",
		"__LOAD__0.10,0.20,0.30",
		"__UPTIME__up 2 hours",
		"__GPU__NVIDIA RTX, 32768, 2048, 30720, 12, 43, 95.5",
		"__TMUX__job-demo",
	}, "\n"), &status)
	if status.CPUCount != 24 || status.MemFreeMB != 52000 {
		t.Fatalf("bad system parse: %#v", status)
	}
	if len(status.GPUs) != 1 || status.GPUs[0].FreeMB != 30720 || status.GPUs[0].Utilization != 12 {
		t.Fatalf("bad gpu parse: %#v", status.GPUs)
	}
	if len(status.TmuxSessions) != 1 || status.TmuxSessions[0] != "job-demo" {
		t.Fatalf("bad tmux parse: %#v", status.TmuxSessions)
	}
}

func TestEstimateFreeCPU(t *testing.T) {
	if got := estimateFreeCPU(24, "2.20 3.0 4.0"); got != 21 {
		t.Fatalf("got %d", got)
	}
	if got := estimateFreeCPU(4, "9.0 8.0 7.0"); got != 0 {
		t.Fatalf("got %d", got)
	}
}

func TestWithOutputPaths(t *testing.T) {
	manager := NewManager("/tmp/jobs.json")
	job := manager.withOutputPaths(Job{ID: "demo-1", Project: "demo", RemotePath: "~/gpu-work/demo"})
	if job.OutputPath != "~/gpu-work/demo/.gpujobs/outputs/demo-1" {
		t.Fatalf("bad output path: %q", job.OutputPath)
	}
	if !strings.Contains(job.LocalOutputPath, "GPUBox/gpu-work/demo/.gpujobs/outputs/demo-1") {
		t.Fatalf("bad local output path: %q", job.LocalOutputPath)
	}
}

func TestApplyRefreshOutputMarksMissingTmuxRunningAsStopped(t *testing.T) {
	now := time.Date(2026, 6, 1, 16, 40, 0, 0, time.UTC)
	job := applyRefreshOutput(Job{ID: "demo-1", Status: "running"}, strings.Join([]string{
		"__TMUX__missing",
		"__STATUS__running",
		"__LOG__still had old running status",
	}, "\n"), now)
	if job.Status != "stopped" {
		t.Fatalf("got status %q", job.Status)
	}
	if job.FinishedAt == "" {
		t.Fatal("expected finished_at")
	}
	if !strings.Contains(job.LastError, "tmux session missing") {
		t.Fatalf("expected stale tmux marker, got %q", job.LastError)
	}
}

func TestApplyRefreshOutputUsesExitWhenTmuxMissing(t *testing.T) {
	job := applyRefreshOutput(Job{ID: "demo-1", Status: "running"}, strings.Join([]string{
		"__TMUX__missing",
		"__STATUS__running",
		"__EXIT__0",
	}, "\n"), time.Now())
	if job.Status != "done" {
		t.Fatalf("got status %q", job.Status)
	}
}

func TestJobScriptWritesStatus(t *testing.T) {
	script := jobScript(Job{ID: "demo-1", Project: "demo", Command: "python train.py"})
	for _, want := range []string{
		"mkdir -p .gpujobs .gpujobs/outputs/demo-1",
		"export GPU_JOB_OUTPUT_DIR=\"$PWD/.gpujobs/outputs/demo-1\"",
		"export OUTPUT_DIR=\"$GPU_JOB_OUTPUT_DIR\"",
		"echo \"OUTPUT_DIR=$GPU_JOB_OUTPUT_DIR\"",
		"printf 'COMMAND %s\\n' 'python train.py'",
		"printf running > .gpujobs/demo-1.status",
		"python train.py",
		"printf done > .gpujobs/demo-1.status",
		"printf failed > .gpujobs/demo-1.status",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("script missing %q:\n%s", want, script)
		}
	}
}
