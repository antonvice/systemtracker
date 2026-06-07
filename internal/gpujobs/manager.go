package gpujobs

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"systemtracker/internal/services"
)

type Manager struct {
	Host       string
	RemoteRoot string
	StorePath  string
}

func NewManager(storePath string) *Manager {
	return &Manager{
		Host:       "gpu",
		RemoteRoot: "~/gpu-work",
		StorePath:  storePath,
	}
}

var safeID = regexp.MustCompile(`[^a-z0-9_-]+`)

func (m *Manager) List(ctx context.Context) ([]Job, error) {
	jobs, err := m.load()
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		jobs[i] = m.withOutputPaths(jobs[i])
	}
	sortJobs(jobs)
	return jobs, nil
}

func (m *Manager) Create(ctx context.Context, req CreateRequest) (Job, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.LocalPath = strings.TrimSpace(req.LocalPath)
	req.Project = strings.TrimSpace(req.Project)
	req.Command = strings.TrimSpace(req.Command)
	if req.Command == "" {
		return Job{}, errors.New("command is required")
	}
	if req.LocalPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return Job{}, err
		}
		req.LocalPath = cwd
	}
	abs, err := filepath.Abs(req.LocalPath)
	if err != nil {
		return Job{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Job{}, err
	}
	if !info.IsDir() {
		return Job{}, fmt.Errorf("local path is not a directory: %s", abs)
	}
	if req.Project == "" {
		req.Project = filepath.Base(abs)
	}
	project := sanitize(req.Project)
	if project == "" {
		return Job{}, errors.New("project name resolves to empty id")
	}
	if req.Name == "" {
		req.Name = project
	}

	now := time.Now()
	id := fmt.Sprintf("%s-%s", project, now.Format("20060102-150405"))
	session := "job-" + id
	remotePath := m.RemoteRoot + "/" + project
	job := Job{
		ID:         id,
		Name:       req.Name,
		Project:    project,
		LocalPath:  abs,
		RemotePath: remotePath,
		Command:    req.Command,
		Session:    session,
		Status:     "queued",
		CreatedAt:  now.Format(time.RFC3339),
		StartedAt:  now.Format(time.RFC3339),
	}
	job = m.withOutputPaths(job)

	if err := m.syncProject(ctx, job); err != nil {
		job.Status = "failed"
		job.LastError = err.Error()
		_ = m.upsert(job)
		return job, err
	}
	if err := m.installAndStart(ctx, job); err != nil {
		job.Status = "failed"
		job.LastError = err.Error()
		_ = m.upsert(job)
		return job, err
	}
	job.Status = "running"
	if err := m.upsert(job); err != nil {
		return Job{}, err
	}
	return job, nil
}

func (m *Manager) Refresh(ctx context.Context) ([]Job, error) {
	jobs, err := m.load()
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		jobs[i] = m.withOutputPaths(jobs[i])
		if jobs[i].Status == "done" || jobs[i].Status == "failed" || jobs[i].Status == "stopped" {
			continue
		}
		updated := m.refreshOne(ctx, jobs[i])
		jobs[i] = updated
	}
	sortJobs(jobs)
	return jobs, m.save(jobs)
}

func (m *Manager) Stop(ctx context.Context, id string) (Job, error) {
	jobs, err := m.load()
	if err != nil {
		return Job{}, err
	}
	for i := range jobs {
		jobs[i] = m.withOutputPaths(jobs[i])
		if jobs[i].ID != id {
			continue
		}
		command := fmt.Sprintf("tmux kill-session -t %s 2>/dev/null || true; mkdir -p %s/.gpujobs; printf stopped > %s/.gpujobs/%s.status", services.ShellQuote(jobs[i].Session), remotePathExpr(jobs[i]), remotePathExpr(jobs[i]), jobs[i].ID)
		_, runErr := m.ssh(ctx, command)
		jobs[i].Status = "stopped"
		jobs[i].FinishedAt = time.Now().Format(time.RFC3339)
		if runErr != nil {
			jobs[i].LastError = runErr.Error()
		}
		_ = m.save(jobs)
		return jobs[i], runErr
	}
	return Job{}, fmt.Errorf("gpu job %q not found", id)
}

func (m *Manager) Log(ctx context.Context, id string, lines int) (string, error) {
	if lines <= 0 {
		lines = 160
	}
	job, err := m.find(id)
	if err != nil {
		return "", err
	}
	job = m.withOutputPaths(job)
	return m.ssh(ctx, fmt.Sprintf("tail -n %d %s/.gpujobs/%s.log 2>/dev/null || true", lines, remotePathExpr(job), job.ID))
}

func (m *Manager) OpenOutput(ctx context.Context, id string) error {
	job, err := m.find(id)
	if err != nil {
		return err
	}
	job = m.withOutputPaths(job)
	if job.LocalOutputPath == "" {
		return fmt.Errorf("gpu job %q has no local output path", id)
	}
	if _, err := os.Stat(job.LocalOutputPath); err != nil {
		return fmt.Errorf("output folder not found at %s; run mountgpu first or wait for the job to create output", job.LocalOutputPath)
	}
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	return exec.CommandContext(runCtx, "open", job.LocalOutputPath).Run()
}

func (m *Manager) Status(ctx context.Context) GPUStatus {
	status := GPUStatus{
		Host:      m.Host,
		CheckedAt: time.Now().Format(time.RFC3339),
	}
	jobs, _ := m.load()
	status.KnownJobs = len(jobs)
	for _, job := range jobs {
		if job.Status == "running" {
			status.RunningJobs++
		}
	}
	output, err := m.ssh(ctx, gpuStatusCommand())
	if err != nil {
		status.Online = false
		status.Error = err.Error()
		return status
	}
	status.Online = true
	parseGPUStatus(output, &status)
	status.CPUFree = estimateFreeCPU(status.CPUCount, status.LoadAverage)
	return status
}

func (m *Manager) refreshOne(ctx context.Context, job Job) Job {
	command := fmt.Sprintf(`
if tmux has-session -t %s 2>/dev/null; then
  echo __TMUX__present
  echo __STATUS__running
else
  echo __TMUX__missing
  if test -f %s/.gpujobs/%s.status; then echo __STATUS__$(cat %s/.gpujobs/%s.status); else echo __STATUS__unknown; fi
  if test -f %s/.gpujobs/%s.exit; then echo __EXIT__$(cat %s/.gpujobs/%s.exit); fi
fi
tail -n 80 %s/.gpujobs/%s.log 2>/dev/null | sed 's/^/__LOG__/'
`, services.ShellQuote(job.Session), remotePathExpr(job), job.ID, remotePathExpr(job), job.ID, remotePathExpr(job), job.ID, remotePathExpr(job), job.ID, remotePathExpr(job), job.ID)
	output, err := m.sshBash(ctx, command)
	if err != nil {
		job.LastError = err.Error()
		return job
	}
	return applyRefreshOutput(job, output, time.Now())
}

func applyRefreshOutput(job Job, output string, now time.Time) Job {
	var logLines []string
	tmuxMissing := false
	for _, line := range strings.Split(output, "\n") {
		switch {
		case strings.HasPrefix(line, "__TMUX__"):
			tmuxMissing = strings.TrimSpace(strings.TrimPrefix(line, "__TMUX__")) == "missing"
		case strings.HasPrefix(line, "__STATUS__"):
			value := strings.TrimSpace(strings.TrimPrefix(line, "__STATUS__"))
			if value != "" {
				job.Status = normalizeStatus(value)
				if job.Status == "done" || job.Status == "failed" || job.Status == "stopped" {
					if job.FinishedAt == "" {
						job.FinishedAt = now.Format(time.RFC3339)
					}
				}
			}
		case strings.HasPrefix(line, "__EXIT__"):
			job.ExitCode = strings.TrimSpace(strings.TrimPrefix(line, "__EXIT__"))
		case strings.HasPrefix(line, "__LOG__"):
			logLines = append(logLines, strings.TrimPrefix(line, "__LOG__"))
		}
	}
	if tmuxMissing && job.Status == "running" {
		if job.ExitCode != "" {
			job.Status = statusFromExit(job.ExitCode)
		} else {
			job.Status = "stopped"
			job.LastError = "tmux session missing; marked stopped"
		}
		if job.FinishedAt == "" {
			job.FinishedAt = now.Format(time.RFC3339)
		}
	} else if job.Status == "unknown" && job.ExitCode != "" {
		job.Status = statusFromExit(job.ExitCode)
		if job.FinishedAt == "" {
			job.FinishedAt = now.Format(time.RFC3339)
		}
	}
	job.LogTail = strings.Join(logLines, "\n")
	if !(tmuxMissing && job.Status == "stopped" && job.ExitCode == "") {
		job.LastError = ""
	}
	return job
}

func statusFromExit(code string) string {
	if strings.TrimSpace(code) == "0" {
		return "done"
	}
	return "failed"
}

func normalizeStatus(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "done", "success", "ok":
		return "done"
	case "failed", "fail", "error":
		return "failed"
	case "stopped", "canceled", "cancelled":
		return "stopped"
	case "running":
		return "running"
	default:
		return "unknown"
	}
}

func (m *Manager) syncProject(ctx context.Context, job Job) error {
	if _, err := m.ssh(ctx, "mkdir -p "+services.RemotePathExpr(m.RemoteRoot+"/"+job.Project)+"/.gpujobs"); err != nil {
		return err
	}
	args := []string{
		"-az", "--delete", "--info=progress2",
		"--exclude", ".git/",
		"--exclude", ".venv/",
		"--exclude", ".DS_Store",
		"--exclude", "__pycache__/",
		"--exclude", ".mypy_cache/",
		"--exclude", ".pytest_cache/",
		"--exclude", "node_modules/",
		ensureTrailingSlash(job.LocalPath),
		fmt.Sprintf("%s:%s/", m.Host, m.RemoteRoot+"/"+job.Project),
	}
	cmd := exec.CommandContext(ctx, "rsync", args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("rsync failed: %s", strings.TrimSpace(output.String()))
	}
	return nil
}

func (m *Manager) installAndStart(ctx context.Context, job Job) error {
	script := jobScript(job)
	remoteScript := fmt.Sprintf("%s/.gpujobs/%s.sh", remotePathExpr(job), job.ID)
	writeCommand := fmt.Sprintf("cat > %s && chmod +x %s", remoteScript, remoteScript)
	if _, err := m.sshWithInput(ctx, writeCommand, script); err != nil {
		return err
	}
	startCommand := fmt.Sprintf("tmux new-session -d -s %s 'bash %s'", services.ShellQuote(job.Session), remoteScript)
	_, err := m.ssh(ctx, startCommand)
	return err
}

func jobScript(job Job) string {
	return fmt.Sprintf(`#!/usr/bin/env bash
set +e
cd "$HOME/gpu-work/%s"
mkdir -p .gpujobs .gpujobs/outputs/%s
export GPU_JOB_ID=%s
export GPU_JOB_PROJECT=%s
export GPU_JOB_PROJECT_DIR="$PWD"
export GPU_JOB_OUTPUT_DIR="$PWD/.gpujobs/outputs/%s"
export OUTPUT_DIR="$GPU_JOB_OUTPUT_DIR"
printf running > .gpujobs/%s.status
{
  echo "START job_id=%s started_at=$(date -Iseconds)"
  echo "OUTPUT_DIR=$GPU_JOB_OUTPUT_DIR"
  printf 'COMMAND %%s\n' %s
  %s
  code=$?
  echo
  echo "DONE exit_status=$code finished_at=$(date -Iseconds)"
  printf "$code" > .gpujobs/%s.exit
  if [ "$code" -eq 0 ]; then printf done > .gpujobs/%s.status; else printf failed > .gpujobs/%s.status; fi
  exit "$code"
} >> .gpujobs/%s.log 2>&1
`, job.Project, job.ID, services.ShellQuote(job.ID), services.ShellQuote(job.Project), job.ID, job.ID, job.ID, services.ShellQuote(job.Command), job.Command, job.ID, job.ID, job.ID, job.ID)
}

func (m *Manager) ssh(ctx context.Context, command string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=8", m.Host, command)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if err != nil {
		return output.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(output.String()))
	}
	return output.String(), nil
}

func (m *Manager) sshBash(ctx context.Context, command string) (string, error) {
	return m.ssh(ctx, "bash -lc "+services.ShellQuote(command))
}

func (m *Manager) sshWithInput(ctx context.Context, command string, input string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=8", m.Host, command)
	cmd.Stdin = strings.NewReader(input)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if err != nil {
		return output.String(), fmt.Errorf("%w: %s", err, strings.TrimSpace(output.String()))
	}
	return output.String(), nil
}

func (m *Manager) load() ([]Job, error) {
	raw, err := os.ReadFile(m.StorePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var jobs []Job
	if err := json.Unmarshal(raw, &jobs); err != nil {
		return nil, err
	}
	for i := range jobs {
		jobs[i] = m.withOutputPaths(jobs[i])
	}
	return jobs, nil
}

func (m *Manager) save(jobs []Job) error {
	if err := os.MkdirAll(filepath.Dir(m.StorePath), 0o755); err != nil {
		return err
	}
	sortJobs(jobs)
	raw, err := json.MarshalIndent(jobs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(m.StorePath, raw, 0o644)
}

func (m *Manager) upsert(job Job) error {
	jobs, err := m.load()
	if err != nil {
		return err
	}
	for i := range jobs {
		if jobs[i].ID == job.ID {
			jobs[i] = job
			return m.save(jobs)
		}
	}
	jobs = append(jobs, job)
	return m.save(jobs)
}

func (m *Manager) find(id string) (Job, error) {
	jobs, err := m.load()
	if err != nil {
		return Job{}, err
	}
	for _, job := range jobs {
		if job.ID == id {
			return m.withOutputPaths(job), nil
		}
	}
	return Job{}, fmt.Errorf("gpu job %q not found", id)
}

func (m *Manager) withOutputPaths(job Job) Job {
	if job.Project == "" || job.ID == "" {
		return job
	}
	if job.RemotePath == "" {
		job.RemotePath = m.RemoteRoot + "/" + job.Project
	}
	if job.OutputPath == "" {
		job.OutputPath = job.RemotePath + "/.gpujobs/outputs/" + job.ID
	}
	if job.LocalOutputPath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			job.LocalOutputPath = filepath.Join(home, "GPUBox", "gpu-work", job.Project, ".gpujobs", "outputs", job.ID)
		}
	}
	return job
}

func sortJobs(jobs []Job) {
	sort.Slice(jobs, func(i, j int) bool {
		return jobs[i].CreatedAt > jobs[j].CreatedAt
	})
}

func sanitize(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.ReplaceAll(value, ".", "-")
	value = safeID.ReplaceAllString(value, "-")
	value = strings.Trim(value, "-_")
	return value
}

func ensureTrailingSlash(path string) string {
	if strings.HasSuffix(path, "/") {
		return path
	}
	return path + "/"
}

func remotePathExpr(job Job) string {
	return services.RemotePathExpr(job.RemotePath)
}

func gpuStatusCommand() string {
	return `echo __CPU__$(nproc 2>/dev/null || echo 0)
free -m 2>/dev/null | awk '/^Mem:/ {print "__MEM__"$2","$3","$4}'
awk '{print "__LOAD__"$1","$2","$3}' /proc/loadavg 2>/dev/null || true
uptime -p 2>/dev/null | sed 's/^/__UPTIME__/' || true
nvidia-smi --query-gpu=name,memory.total,memory.used,memory.free,utilization.gpu,temperature.gpu,power.draw --format=csv,noheader,nounits 2>/dev/null | sed 's/^/__GPU__/' || true
tmux list-sessions -F '#S' 2>/dev/null | sed 's/^/__TMUX__/' || true`
}

func parseGPUStatus(output string, status *GPUStatus) {
	for _, line := range strings.Split(output, "\n") {
		switch {
		case strings.HasPrefix(line, "__CPU__"):
			status.CPUCount, _ = strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "__CPU__")))
		case strings.HasPrefix(line, "__MEM__"):
			parts := strings.Split(strings.TrimPrefix(line, "__MEM__"), ",")
			if len(parts) >= 3 {
				status.MemTotalMB, _ = strconv.Atoi(strings.TrimSpace(parts[0]))
				status.MemUsedMB, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
				status.MemFreeMB, _ = strconv.Atoi(strings.TrimSpace(parts[2]))
			}
		case strings.HasPrefix(line, "__LOAD__"):
			status.LoadAverage = strings.ReplaceAll(strings.TrimPrefix(line, "__LOAD__"), ",", " ")
		case strings.HasPrefix(line, "__UPTIME__"):
			status.Uptime = strings.TrimSpace(strings.TrimPrefix(line, "__UPTIME__"))
		case strings.HasPrefix(line, "__TMUX__"):
			status.TmuxSessions = append(status.TmuxSessions, strings.TrimSpace(strings.TrimPrefix(line, "__TMUX__")))
		case strings.HasPrefix(line, "__GPU__"):
			if gpu := parseGPU(strings.TrimPrefix(line, "__GPU__")); gpu.Name != "" {
				status.GPUs = append(status.GPUs, gpu)
			}
		}
	}
}

func parseGPU(line string) GPUInfo {
	parts := strings.Split(line, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	if len(parts) < 7 {
		return GPUInfo{}
	}
	memTotal, _ := strconv.Atoi(parts[1])
	memUsed, _ := strconv.Atoi(parts[2])
	memFree, _ := strconv.Atoi(parts[3])
	util, _ := strconv.Atoi(parts[4])
	temp, _ := strconv.Atoi(parts[5])
	return GPUInfo{
		Name:        parts[0],
		MemoryMB:    memTotal,
		UsedMB:      memUsed,
		FreeMB:      memFree,
		Utilization: util,
		Temperature: temp,
		PowerW:      parts[6],
	}
}

func estimateFreeCPU(cpuCount int, loadAverage string) int {
	if cpuCount <= 0 {
		return 0
	}
	fields := strings.Fields(loadAverage)
	if len(fields) == 0 {
		return cpuCount
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return cpuCount
	}
	free := cpuCount - int(load+0.999)
	if free < 0 {
		return 0
	}
	return free
}
