package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"systemtracker/internal/gpujobs"
	"systemtracker/internal/services"
	"systemtracker/internal/terminal"
)

type AppInfo struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	ServicesDir string `json:"services_dir"`
	GPUJobsPath string `json:"gpu_jobs_path"`
}

type AppService struct {
	manager   *services.Manager
	gpuJobs   *gpujobs.Manager
	terminals *terminal.Manager
	app       *application.App
	ctx       context.Context

	streamMu sync.Mutex
	streams  map[string]context.CancelFunc
}

func NewAppService() *AppService {
	servicesDir := findServicesDir()
	stateDir := findStateDir()
	return &AppService{
		manager:   services.NewManager(servicesDir),
		gpuJobs:   gpujobs.NewManager(filepath.Join(stateDir, "gpu_jobs.json")),
		terminals: terminal.NewManager(),
		streams:   map[string]context.CancelFunc{},
	}
}

func (s *AppService) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	s.app = application.Get()
	s.ctx = ctx
	s.terminals.SetEmitter(func(event terminal.Event) {
		if s.app != nil {
			s.app.Event.Emit("terminal:output", event)
		}
	})
	return nil
}

func (s *AppService) ServiceShutdown() error {
	s.stopAllStreams()
	s.terminals.CloseAll()
	return nil
}

func (s *AppService) AppInfo() AppInfo {
	return AppInfo{Name: "SystemTracker", Version: "0.1.0", ServicesDir: s.manager.Dir, GPUJobsPath: s.gpuJobs.StorePath}
}

func (s *AppService) ListServices(ctx context.Context) ([]services.ServiceView, error) {
	return s.manager.List(ctx)
}

func (s *AppService) GetService(ctx context.Context, id string) (services.ServiceView, error) {
	return s.manager.View(ctx, id)
}

func (s *AppService) StartService(ctx context.Context, id string) (services.ExecResult, error) {
	result, err := s.manager.Start(ctx, id)
	s.emitStatus(ctx, id)
	return result, err
}

func (s *AppService) StopService(ctx context.Context, id string) (services.ExecResult, error) {
	result, err := s.manager.Stop(ctx, id)
	s.emitStatus(ctx, id)
	return result, err
}

func (s *AppService) RestartService(ctx context.Context, id string) (services.ExecResult, error) {
	result, err := s.manager.Restart(ctx, id)
	s.emitStatus(ctx, id)
	return result, err
}

func (s *AppService) RunCommand(ctx context.Context, serviceID string, commandID string) (services.ExecResult, error) {
	result, err := s.manager.RunCommand(ctx, serviceID, commandID)
	s.emitStatus(ctx, serviceID)
	return result, err
}

func (s *AppService) RunStatus(ctx context.Context, serviceID string) (services.ExecResult, error) {
	result, err := s.manager.RunStatus(ctx, serviceID)
	s.emitStatus(ctx, serviceID)
	return result, err
}

func (s *AppService) RunShellCommand(ctx context.Context, serviceID string, command string) (services.ExecResult, error) {
	return s.manager.RunShellCommand(ctx, serviceID, command)
}

func (s *AppService) DeleteService(id string) error {
	s.stopAllStreams()
	return s.manager.Delete(id)
}

func (s *AppService) ListGPUJobs(ctx context.Context) ([]gpujobs.Job, error) {
	return s.gpuJobs.List(ctx)
}

func (s *AppService) RefreshGPUJobs(ctx context.Context) ([]gpujobs.Job, error) {
	return s.gpuJobs.Refresh(ctx)
}

func (s *AppService) CreateGPUJob(ctx context.Context, req gpujobs.CreateRequest) (gpujobs.Job, error) {
	return s.gpuJobs.Create(ctx, req)
}

func (s *AppService) StopGPUJob(ctx context.Context, id string) (gpujobs.Job, error) {
	return s.gpuJobs.Stop(ctx, id)
}

func (s *AppService) GetGPUStatus(ctx context.Context) gpujobs.GPUStatus {
	return s.gpuJobs.Status(ctx)
}

func (s *AppService) GetGPUJobLog(ctx context.Context, id string, lines int) (string, error) {
	return s.gpuJobs.Log(ctx, id, lines)
}

func (s *AppService) OpenGPUJobOutput(ctx context.Context, id string) error {
	return s.gpuJobs.OpenOutput(ctx, id)
}

func (s *AppService) StreamLogs(serviceID string) (string, error) {
	streamID := fmt.Sprintf("log-%d", time.Now().UnixNano())
	parent := s.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)

	s.streamMu.Lock()
	s.streams[streamID] = cancel
	s.streamMu.Unlock()

	go func() {
		defer func() {
			s.streamMu.Lock()
			delete(s.streams, streamID)
			s.streamMu.Unlock()
			s.emitLog(services.LogEvent{ServiceID: serviceID, StreamID: streamID, Done: true})
		}()
		err := s.manager.StreamLogs(ctx, serviceID, streamID, s.emitLog)
		if err != nil && ctx.Err() == nil {
			s.emitLog(services.LogEvent{ServiceID: serviceID, StreamID: streamID, Error: err.Error()})
		}
	}()

	return streamID, nil
}

func (s *AppService) StopLogStream(streamID string) error {
	s.streamMu.Lock()
	cancel, ok := s.streams[streamID]
	if ok {
		delete(s.streams, streamID)
	}
	s.streamMu.Unlock()
	if ok {
		cancel()
	}
	return nil
}

func (s *AppService) OpenTerminal(ctx context.Context, serviceID string) (string, error) {
	manifest, err := s.manager.Manifest(serviceID)
	if err != nil {
		return "", err
	}
	parent := s.ctx
	if parent == nil {
		parent = ctx
	}
	return s.terminals.Open(parent, manifest)
}

func (s *AppService) WriteTerminal(sessionID string, data string) error {
	return s.terminals.Write(sessionID, data)
}

func (s *AppService) ResizeTerminal(sessionID string, cols int, rows int) error {
	return s.terminals.Resize(sessionID, cols, rows)
}

func (s *AppService) CloseTerminal(sessionID string) error {
	return s.terminals.Close(sessionID)
}

func (s *AppService) emitLog(event services.LogEvent) {
	if s.app != nil {
		s.app.Event.Emit("service:log", event)
	}
}

func (s *AppService) emitStatus(ctx context.Context, id string) {
	if s.app == nil {
		return
	}
	view, err := s.manager.View(ctx, id)
	if err != nil {
		return
	}
	s.app.Event.Emit("service:status", services.StatusEvent{
		ServiceID: id,
		Status:    view.Status,
		Text:      view.StatusText,
	})
}

func (s *AppService) stopAllStreams() {
	s.streamMu.Lock()
	cancels := make([]context.CancelFunc, 0, len(s.streams))
	for _, cancel := range s.streams {
		cancels = append(cancels, cancel)
	}
	s.streams = map[string]context.CancelFunc{}
	s.streamMu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}

func findServicesDir() string {
	if configured := os.Getenv("SYSTEMTRACKER_SERVICES_DIR"); configured != "" {
		return configured
	}
	cwd, err := os.Getwd()
	if err == nil {
		candidate := filepath.Join(cwd, "services")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	home, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(home, "Documents", "systemtracker", "services")
	}
	return "services"
}

func findStateDir() string {
	if configured := os.Getenv("SYSTEMTRACKER_STATE_DIR"); configured != "" {
		return configured
	}
	home, err := os.UserHomeDir()
	if err == nil {
		return filepath.Join(home, ".systemtracker")
	}
	return ".systemtracker"
}
