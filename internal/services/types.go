package services

type Command struct {
	ID    string `json:"id" yaml:"id"`
	Label string `json:"label" yaml:"label"`
	Run   string `json:"run" yaml:"run"`
}

type Manifest struct {
	ID        string    `json:"id" yaml:"id"`
	Name      string    `json:"name" yaml:"name"`
	Group     string    `json:"group" yaml:"group"`
	Kind      string    `json:"kind" yaml:"kind"`
	CWD       string    `json:"cwd" yaml:"cwd"`
	Host      string    `json:"host,omitempty" yaml:"host,omitempty"`
	Start     string    `json:"start,omitempty" yaml:"start,omitempty"`
	Stop      string    `json:"stop,omitempty" yaml:"stop,omitempty"`
	Restart   string    `json:"restart,omitempty" yaml:"restart,omitempty"`
	Status    string    `json:"status,omitempty" yaml:"status,omitempty"`
	Logs      string    `json:"logs,omitempty" yaml:"logs,omitempty"`
	LogFile   string    `json:"log_file,omitempty" yaml:"log_file,omitempty"`
	PIDFile   string    `json:"pid_file,omitempty" yaml:"pid_file,omitempty"`
	Container string    `json:"container,omitempty" yaml:"container,omitempty"`
	Label     string    `json:"label,omitempty" yaml:"label,omitempty"`
	Commands  []Command `json:"commands,omitempty" yaml:"commands,omitempty"`
}

type ServiceView struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Group        string    `json:"group"`
	Kind         string    `json:"kind"`
	CWD          string    `json:"cwd"`
	Host         string    `json:"host,omitempty"`
	Status       string    `json:"status"`
	StatusText   string    `json:"status_text"`
	StatusOutput string    `json:"status_output"`
	LogFile      string    `json:"log_file,omitempty"`
	PIDFile      string    `json:"pid_file,omitempty"`
	Container    string    `json:"container,omitempty"`
	Label        string    `json:"label,omitempty"`
	HasLogs      bool      `json:"has_logs"`
	CanStart     bool      `json:"can_start"`
	CanStop      bool      `json:"can_stop"`
	CanRestart   bool      `json:"can_restart"`
	Commands     []Command `json:"commands"`
}

type ExecResult struct {
	ServiceID  string `json:"service_id"`
	CommandID  string `json:"command_id"`
	Command    string `json:"command"`
	Output     string `json:"output"`
	ExitCode   int    `json:"exit_code"`
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	DurationMS int64  `json:"duration_ms"`
}

type LogLine struct {
	ServiceID string  `json:"service_id"`
	StreamID  string  `json:"stream_id"`
	Time      string  `json:"time"`
	Text      string  `json:"text"`
	Level     string  `json:"level"`
	Badge     string  `json:"badge"`
	Progress  float64 `json:"progress"`
}

type LogEvent struct {
	ServiceID string  `json:"service_id"`
	StreamID  string  `json:"stream_id"`
	Line      LogLine `json:"line"`
	Error     string  `json:"error,omitempty"`
	Done      bool    `json:"done"`
}

type StatusEvent struct {
	ServiceID string `json:"service_id"`
	Status    string `json:"status"`
	Text      string `json:"text"`
}
