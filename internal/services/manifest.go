package services

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var serviceIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func LoadDir(dir string) ([]Manifest, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var manifests []Manifest
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".yaml") && !strings.HasSuffix(name, ".yml") {
			continue
		}
		manifest, err := LoadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		manifests = append(manifests, manifest)
	}

	sort.Slice(manifests, func(i, j int) bool {
		left := strings.ToLower(manifests[i].Group + "/" + manifests[i].Name)
		right := strings.ToLower(manifests[j].Group + "/" + manifests[j].Name)
		if left == right {
			return manifests[i].ID < manifests[j].ID
		}
		return left < right
	})
	return manifests, nil
}

func LoadFile(path string) (Manifest, error) {
	handle, err := os.Open(path)
	if err != nil {
		return Manifest{}, err
	}
	defer handle.Close()

	var manifest Manifest
	decoder := yaml.NewDecoder(handle)
	decoder.KnownFields(true)
	if err := decoder.Decode(&manifest); err != nil {
		return Manifest{}, err
	}
	manifest.normalize()
	if err := manifest.Validate(); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func (m *Manifest) normalize() {
	m.ID = strings.TrimSpace(m.ID)
	m.Name = strings.TrimSpace(m.Name)
	m.Group = strings.TrimSpace(m.Group)
	m.Kind = strings.ToLower(strings.TrimSpace(m.Kind))
	m.CWD = strings.TrimSpace(m.CWD)
	m.Host = strings.TrimSpace(m.Host)
	m.Start = strings.TrimSpace(m.Start)
	m.Stop = strings.TrimSpace(m.Stop)
	m.Restart = strings.TrimSpace(m.Restart)
	m.Status = strings.TrimSpace(m.Status)
	m.Logs = strings.TrimSpace(m.Logs)
	m.LogFile = strings.TrimSpace(m.LogFile)
	m.PIDFile = strings.TrimSpace(m.PIDFile)
	m.Container = strings.TrimSpace(m.Container)
	m.Label = strings.TrimSpace(m.Label)
	for i := range m.Commands {
		m.Commands[i].ID = strings.TrimSpace(m.Commands[i].ID)
		m.Commands[i].Label = strings.TrimSpace(m.Commands[i].Label)
		m.Commands[i].Run = strings.TrimSpace(m.Commands[i].Run)
	}
}

func (m Manifest) Validate() error {
	if !serviceIDPattern.MatchString(m.ID) {
		return fmt.Errorf("id must match %s", serviceIDPattern.String())
	}
	if m.Name == "" {
		return errors.New("name is required")
	}
	if m.Group == "" {
		return errors.New("group is required")
	}
	switch m.Kind {
	case "process", "ssh", "docker", "launchd":
	default:
		return fmt.Errorf("kind must be process, ssh, docker, or launchd")
	}
	if m.Kind == "ssh" && m.Host == "" {
		return errors.New("ssh services require host")
	}
	if m.Kind == "docker" && m.Container == "" && m.Status == "" {
		return errors.New("docker services require container or status")
	}
	if m.Kind == "launchd" && m.Label == "" && m.Status == "" {
		return errors.New("launchd services require label or status")
	}
	if m.Start == "" && m.Stop == "" && m.Status == "" && len(m.Commands) == 0 {
		return errors.New("at least one action or command is required")
	}
	seen := map[string]bool{}
	for _, command := range m.Commands {
		if !serviceIDPattern.MatchString(command.ID) {
			return fmt.Errorf("command id %q must match %s", command.ID, serviceIDPattern.String())
		}
		if command.Label == "" {
			return fmt.Errorf("command %q label is required", command.ID)
		}
		if command.Run == "" {
			return fmt.Errorf("command %q run is required", command.ID)
		}
		if seen[command.ID] {
			return fmt.Errorf("duplicate command id %q", command.ID)
		}
		seen[command.ID] = true
	}
	return nil
}

func (m Manifest) ResolvedLogFile() string {
	return resolveMaybeRelative(m.CWD, m.LogFile)
}

func (m Manifest) ResolvedPIDFile() string {
	return resolveMaybeRelative(m.CWD, m.PIDFile)
}

func resolveMaybeRelative(cwd string, path string) string {
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err == nil {
			if path == "~" {
				return home
			}
			if strings.HasPrefix(path, "~/") {
				return filepath.Join(home, path[2:])
			}
		}
	}
	if filepath.IsAbs(path) || cwd == "" {
		return path
	}
	return filepath.Join(cwd, path)
}

func (m Manifest) ToView(status string, text string, output string) ServiceView {
	return ServiceView{
		ID:           m.ID,
		Name:         m.Name,
		Group:        m.Group,
		Kind:         m.Kind,
		CWD:          m.CWD,
		Host:         m.Host,
		Status:       status,
		StatusText:   text,
		StatusOutput: output,
		LogFile:      m.ResolvedLogFile(),
		PIDFile:      m.ResolvedPIDFile(),
		Container:    m.Container,
		Label:        m.Label,
		HasLogs:      m.LogFile != "" || m.Logs != "" || (m.Kind == "docker" && m.Container != ""),
		CanStart:     m.Start != "",
		CanStop:      m.Stop != "",
		CanRestart:   m.Restart != "" || (m.Stop != "" && m.Start != ""),
		Commands:     append([]Command(nil), m.Commands...),
	}
}
