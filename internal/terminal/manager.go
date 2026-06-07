package terminal

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/creack/pty"

	"systemtracker/internal/services"
)

type Event struct {
	SessionID string `json:"session_id"`
	ServiceID string `json:"service_id"`
	Data      string `json:"data,omitempty"`
	Error     string `json:"error,omitempty"`
	Closed    bool   `json:"closed"`
}

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*session
	emit     func(Event)
}

type session struct {
	id        string
	serviceID string
	cancel    context.CancelFunc
	cmd       *exec.Cmd
	pty       *os.File
}

func NewManager() *Manager {
	return &Manager{sessions: map[string]*session{}}
}

func (m *Manager) SetEmitter(emit func(Event)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emit = emit
}

func (m *Manager) Open(ctx context.Context, manifest services.Manifest) (string, error) {
	sessionID := fmt.Sprintf("term-%d", time.Now().UnixNano())
	sessionCtx, cancel := context.WithCancel(ctx)
	cmd := terminalCommand(sessionCtx, manifest)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "SYSTEMTRACKER=1")

	handle, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 26, Cols: 100})
	if err != nil {
		cancel()
		return "", err
	}

	entry := &session{
		id:        sessionID,
		serviceID: manifest.ID,
		cancel:    cancel,
		cmd:       cmd,
		pty:       handle,
	}

	m.mu.Lock()
	m.sessions[sessionID] = entry
	m.mu.Unlock()

	go m.readLoop(entry)
	return sessionID, nil
}

func terminalCommand(ctx context.Context, manifest services.Manifest) *exec.Cmd {
	switch manifest.Kind {
	case "ssh":
		args := services.SSHArgs(manifest.Host, manifest.CWD, "exec bash -l", true)
		return exec.CommandContext(ctx, "ssh", args...)
	case "docker":
		if manifest.Container != "" {
			return exec.CommandContext(ctx, "docker", "exec", "-it", manifest.Container, "sh", "-l")
		}
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	cmd := exec.CommandContext(ctx, shell, "-l")
	if manifest.CWD != "" {
		cmd.Dir = manifest.CWD
	}
	return cmd
}

func (m *Manager) Write(sessionID string, data string) error {
	entry, err := m.get(sessionID)
	if err != nil {
		return err
	}
	_, err = entry.pty.Write([]byte(data))
	return err
}

func (m *Manager) Resize(sessionID string, cols int, rows int) error {
	entry, err := m.get(sessionID)
	if err != nil {
		return err
	}
	if cols <= 0 || rows <= 0 {
		return errors.New("cols and rows must be positive")
	}
	return pty.Setsize(entry.pty, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
}

func (m *Manager) Close(sessionID string) error {
	m.mu.Lock()
	entry, ok := m.sessions[sessionID]
	if ok {
		delete(m.sessions, sessionID)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	entry.cancel()
	_ = entry.pty.Close()
	if entry.cmd.Process != nil {
		_ = entry.cmd.Process.Kill()
	}
	m.emitEvent(Event{SessionID: sessionID, ServiceID: entry.serviceID, Closed: true})
	return nil
}

func (m *Manager) CloseAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions))
	for id := range m.sessions {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	for _, id := range ids {
		_ = m.Close(id)
	}
}

func (m *Manager) get(sessionID string) (*session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("terminal session %q not found", sessionID)
	}
	return entry, nil
}

func (m *Manager) readLoop(entry *session) {
	buffer := make([]byte, 4096)
	for {
		n, err := entry.pty.Read(buffer)
		if n > 0 {
			m.emitEvent(Event{
				SessionID: entry.id,
				ServiceID: entry.serviceID,
				Data:      string(buffer[:n]),
			})
		}
		if err != nil {
			m.mu.Lock()
			delete(m.sessions, entry.id)
			m.mu.Unlock()
			m.emitEvent(Event{
				SessionID: entry.id,
				ServiceID: entry.serviceID,
				Error:     err.Error(),
				Closed:    true,
			})
			return
		}
	}
}

func (m *Manager) emitEvent(event Event) {
	m.mu.Lock()
	emit := m.emit
	m.mu.Unlock()
	if emit != nil {
		emit(event)
	}
}
