package services

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type Manager struct {
	Dir           string
	ActionTimeout time.Duration
	StatusTimeout time.Duration
}

func NewManager(dir string) *Manager {
	return &Manager{
		Dir:           dir,
		ActionTimeout: 90 * time.Second,
		StatusTimeout: 6 * time.Second,
	}
}

func (m *Manager) List(ctx context.Context) ([]ServiceView, error) {
	manifests, err := LoadDir(m.Dir)
	if err != nil {
		return nil, err
	}
	views := make([]ServiceView, 0, len(manifests))
	for _, manifest := range manifests {
		status, text, output := m.statusForManifest(ctx, manifest)
		views = append(views, manifest.ToView(status, text, output))
	}
	return views, nil
}

func (m *Manager) Manifest(id string) (Manifest, error) {
	manifest, _, err := m.manifestWithPath(id)
	return manifest, err
}

func (m *Manager) Delete(id string) error {
	_, path, err := m.manifestWithPath(id)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

func (m *Manager) manifestWithPath(id string) (Manifest, string, error) {
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return Manifest{}, "", err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		path := filepath.Join(m.Dir, name)
		manifest, err := LoadFile(path)
		if err != nil {
			return Manifest{}, "", err
		}
		if manifest.ID == id {
			return manifest, path, nil
		}
	}
	return Manifest{}, "", fmt.Errorf("service %q not found", id)
}

func (m *Manager) View(ctx context.Context, id string) (ServiceView, error) {
	manifest, err := m.Manifest(id)
	if err != nil {
		return ServiceView{}, err
	}
	status, text, output := m.statusForManifest(ctx, manifest)
	return manifest.ToView(status, text, output), nil
}

func (m *Manager) Start(ctx context.Context, id string) (ExecResult, error) {
	return m.runAction(ctx, id, "start")
}

func (m *Manager) Stop(ctx context.Context, id string) (ExecResult, error) {
	return m.runAction(ctx, id, "stop")
}

func (m *Manager) Restart(ctx context.Context, id string) (ExecResult, error) {
	manifest, err := m.Manifest(id)
	if err != nil {
		return ExecResult{}, err
	}
	if manifest.Restart != "" {
		return m.runCommand(ctx, manifest, "restart", manifest.Restart, m.ActionTimeout)
	}
	if manifest.Stop == "" || manifest.Start == "" {
		return ExecResult{}, errors.New("restart requires restart or both stop and start")
	}
	stopResult, err := m.runCommand(ctx, manifest, "stop", manifest.Stop, m.ActionTimeout)
	if err != nil {
		return stopResult, err
	}
	time.Sleep(600 * time.Millisecond)
	startResult, err := m.runCommand(ctx, manifest, "start", manifest.Start, m.ActionTimeout)
	startResult.Output = strings.TrimRight(stopResult.Output, "\n") + "\n\n" + startResult.Output
	return startResult, err
}

func (m *Manager) RunCommand(ctx context.Context, serviceID string, commandID string) (ExecResult, error) {
	manifest, err := m.Manifest(serviceID)
	if err != nil {
		return ExecResult{}, err
	}
	for _, command := range manifest.Commands {
		if command.ID == commandID {
			return m.runCommand(ctx, manifest, command.ID, command.Run, m.ActionTimeout)
		}
	}
	return ExecResult{}, fmt.Errorf("command %q not found for service %q", commandID, serviceID)
}

func (m *Manager) RunStatus(ctx context.Context, serviceID string) (ExecResult, error) {
	manifest, err := m.Manifest(serviceID)
	if err != nil {
		return ExecResult{}, err
	}
	if manifest.Status == "" {
		return ExecResult{}, errors.New("service has no status command")
	}
	return m.runCommand(ctx, manifest, "status", manifest.Status, m.StatusTimeout)
}

func (m *Manager) RunShellCommand(ctx context.Context, serviceID string, command string) (ExecResult, error) {
	manifest, err := m.Manifest(serviceID)
	if err != nil {
		return ExecResult{}, err
	}
	return m.runCommand(ctx, manifest, "terminal-command", command, m.ActionTimeout)
}

func (m *Manager) runAction(ctx context.Context, id string, action string) (ExecResult, error) {
	manifest, err := m.Manifest(id)
	if err != nil {
		return ExecResult{}, err
	}
	var command string
	switch action {
	case "start":
		command = manifest.Start
	case "stop":
		command = manifest.Stop
	default:
		return ExecResult{}, fmt.Errorf("unknown action %q", action)
	}
	if command == "" {
		return ExecResult{}, fmt.Errorf("service has no %s command", action)
	}
	return m.runCommand(ctx, manifest, action, command, m.ActionTimeout)
}

func (m *Manager) statusForManifest(ctx context.Context, manifest Manifest) (string, string, string) {
	if manifest.Status != "" {
		result, err := m.runCommand(ctx, manifest, "status", manifest.Status, m.StatusTimeout)
		status, text := parseStatus(result.Output, result.ExitCode, err)
		return status, text, result.Output
	}

	switch manifest.Kind {
	case "process":
		if manifest.PIDFile != "" {
			status, text := statusFromPIDFile(manifest.ResolvedPIDFile())
			return status, text, ""
		}
	case "docker":
		if manifest.Container != "" {
			command := "docker inspect -f '{{.State.Status}}' " + ShellQuote(manifest.Container)
			result, err := m.runLocal(ctx, manifest, "docker-status", command, m.StatusTimeout)
			status, text := parseStatus(result.Output, result.ExitCode, err)
			return status, text, result.Output
		}
	case "launchd":
		if manifest.Label != "" {
			command := fmt.Sprintf("launchctl print gui/$(id -u)/%s", ShellQuote(manifest.Label))
			result, err := m.runLocal(ctx, manifest, "launchd-status", command, m.StatusTimeout)
			status, text := parseStatus(result.Output, result.ExitCode, err)
			return status, text, result.Output
		}
	}

	return "unknown", "No status check configured", ""
}

func parseStatus(output string, exitCode int, err error) (string, string) {
	clean := strings.TrimSpace(output)
	first := firstLine(clean)
	lower := strings.ToLower(clean)
	if err != nil && clean == "" {
		return "unknown", err.Error()
	}
	if strings.Contains(lower, "not running") || strings.Contains(lower, "inactive") ||
		strings.Contains(lower, "dead") || strings.Contains(lower, "exited") ||
		strings.Contains(lower, "stopped") {
		return "stopped", fallback(first, "Stopped")
	}
	if strings.Contains(lower, "active (running)") || strings.Contains(lower, "running:") ||
		strings.Contains(lower, "running") || strings.Contains(lower, "pid =") ||
		strings.TrimSpace(lower) == "true" {
		return "running", fallback(first, "Running")
	}
	if exitCode != 0 {
		return "failed", fallback(first, fmt.Sprintf("Exit %d", exitCode))
	}
	if clean != "" {
		return "unknown", first
	}
	return "unknown", "No status output"
}

func statusFromPIDFile(path string) (string, string) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "stopped", "No pid file"
		}
		return "unknown", err.Error()
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil || pid <= 0 {
		return "failed", "Invalid pid file"
	}
	if err := syscall.Kill(pid, 0); err != nil {
		return "stopped", fmt.Sprintf("Stale pid %d", pid)
	}
	return "running", fmt.Sprintf("pid=%d", pid)
}

func (m *Manager) runCommand(ctx context.Context, manifest Manifest, commandID string, command string, timeout time.Duration) (ExecResult, error) {
	if manifest.Kind == "ssh" {
		return m.runSSH(ctx, manifest, commandID, command, timeout)
	}
	return m.runLocal(ctx, manifest, commandID, command, timeout)
}

func (m *Manager) runLocal(ctx context.Context, manifest Manifest, commandID string, command string, timeout time.Duration) (ExecResult, error) {
	started := time.Now()
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, "/bin/zsh", "-lc", command)
	if manifest.CWD != "" {
		cmd.Dir = expandHome(manifest.CWD)
	}
	cmd.Env = append(os.Environ(), "SYSTEMTRACKER=1")
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()
	return finishResult(manifest.ID, commandID, command, started, output.String(), exitCode(err)), normalizeExecError(runCtx, err)
}

func (m *Manager) runSSH(ctx context.Context, manifest Manifest, commandID string, command string, timeout time.Duration) (ExecResult, error) {
	started := time.Now()
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	args := SSHArgs(manifest.Host, manifest.CWD, command, false)
	cmd := exec.CommandContext(runCtx, "ssh", args...)
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()
	rendered := "ssh " + strings.Join(args, " ")
	return finishResult(manifest.ID, commandID, rendered, started, output.String(), exitCode(err)), normalizeExecError(runCtx, err)
}

func finishResult(serviceID string, commandID string, command string, started time.Time, output string, code int) ExecResult {
	finished := time.Now()
	return ExecResult{
		ServiceID:  serviceID,
		CommandID:  commandID,
		Command:    command,
		Output:     output,
		ExitCode:   code,
		StartedAt:  started.Format(time.RFC3339),
		FinishedAt: finished.Format(time.RFC3339),
		DurationMS: finished.Sub(started).Milliseconds(),
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}

func normalizeExecError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return nil
	}
	return err
}

func (m *Manager) StreamLogs(ctx context.Context, serviceID string, streamID string, emit func(LogEvent)) error {
	manifest, err := m.Manifest(serviceID)
	if err != nil {
		return err
	}

	var cmd *exec.Cmd
	switch {
	case manifest.Kind == "ssh" && manifest.Logs != "":
		args := SSHArgs(manifest.Host, manifest.CWD, manifest.Logs, false)
		cmd = exec.CommandContext(ctx, "ssh", args...)
	case manifest.Logs != "":
		cmd = exec.CommandContext(ctx, "/bin/zsh", "-lc", manifest.Logs)
		cmd.Dir = expandHome(manifest.CWD)
	case manifest.LogFile != "":
		path := manifest.ResolvedLogFile()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		cmd = exec.CommandContext(ctx, "tail", "-n", "200", "-F", path)
	case manifest.Kind == "docker" && manifest.Container != "":
		cmd = exec.CommandContext(ctx, "docker", "logs", "-f", "--tail", "200", manifest.Container)
	default:
		return errors.New("service has no logs command or log_file")
	}

	if manifest.Kind != "ssh" && manifest.CWD != "" && cmd.Dir == "" {
		cmd.Dir = expandHome(manifest.CWD)
	}
	cmd.Env = append(os.Environ(), "SYSTEMTRACKER=1")

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}

	done := make(chan error, 2)
	readPipe := func(reader io.Reader) {
		scanner := bufio.NewScanner(reader)
		scanner.Buffer(make([]byte, 0, 64*1024), 2*1024*1024)
		for scanner.Scan() {
			line := ClassifyLine(serviceID, streamID, scanner.Text())
			emit(LogEvent{ServiceID: serviceID, StreamID: streamID, Line: line})
		}
		done <- scanner.Err()
	}
	go readPipe(stdout)
	go readPipe(stderr)

	waitErr := cmd.Wait()
	for i := 0; i < 2; i++ {
		if scanErr := <-done; scanErr != nil && !errors.Is(ctx.Err(), context.Canceled) {
			emit(LogEvent{ServiceID: serviceID, StreamID: streamID, Error: scanErr.Error()})
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return waitErr
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	if path == "~" {
		home, err := os.UserHomeDir()
		if err == nil {
			return home
		}
	}
	return path
}

func firstLine(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	if index := strings.IndexByte(text, '\n'); index >= 0 {
		return strings.TrimSpace(text[:index])
	}
	return text
}

func fallback(value string, fallbackValue string) string {
	if strings.TrimSpace(value) == "" {
		return fallbackValue
	}
	return value
}
