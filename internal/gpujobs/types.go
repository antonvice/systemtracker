package gpujobs

type CreateRequest struct {
	Name      string `json:"name"`
	LocalPath string `json:"local_path"`
	Project   string `json:"project"`
	Command   string `json:"command"`
}

type Job struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Project         string `json:"project"`
	LocalPath       string `json:"local_path"`
	RemotePath      string `json:"remote_path"`
	OutputPath      string `json:"output_path"`
	LocalOutputPath string `json:"local_output_path"`
	Command         string `json:"command"`
	Session         string `json:"session"`
	Status          string `json:"status"`
	ExitCode        string `json:"exit_code"`
	CreatedAt       string `json:"created_at"`
	StartedAt       string `json:"started_at"`
	FinishedAt      string `json:"finished_at"`
	LogTail         string `json:"log_tail"`
	LastError       string `json:"last_error"`
}

type GPUStatus struct {
	Online       bool      `json:"online"`
	Host         string    `json:"host"`
	CheckedAt    string    `json:"checked_at"`
	Error        string    `json:"error"`
	CPUCount     int       `json:"cpu_count"`
	CPUFree      int       `json:"cpu_free"`
	MemTotalMB   int       `json:"mem_total_mb"`
	MemUsedMB    int       `json:"mem_used_mb"`
	MemFreeMB    int       `json:"mem_free_mb"`
	LoadAverage  string    `json:"load_average"`
	Uptime       string    `json:"uptime"`
	GPUs         []GPUInfo `json:"gpus"`
	TmuxSessions []string  `json:"tmux_sessions"`
	RunningJobs  int       `json:"running_jobs"`
	KnownJobs    int       `json:"known_jobs"`
}

type GPUInfo struct {
	Name        string `json:"name"`
	MemoryMB    int    `json:"memory_mb"`
	UsedMB      int    `json:"used_mb"`
	FreeMB      int    `json:"free_mb"`
	Utilization int    `json:"utilization"`
	Temperature int    `json:"temperature"`
	PowerW      string `json:"power_w"`
}
