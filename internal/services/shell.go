package services

import "strings"

func ShellQuote(value string) string {
	if value == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

func RemoteShellCommand(cwd string, command string) string {
	command = strings.TrimSpace(command)
	if strings.TrimSpace(cwd) == "" {
		return command
	}
	return "cd " + RemotePathExpr(cwd) + " && " + command
}

func RemotePathExpr(path string) string {
	path = strings.TrimSpace(path)
	switch {
	case path == "~":
		return "$HOME"
	case strings.HasPrefix(path, "~/"):
		return "$HOME/" + ShellQuote(path[2:])
	default:
		return ShellQuote(path)
	}
}

func SSHArgs(host string, cwd string, command string, interactive bool) []string {
	args := []string{"-o", "BatchMode=yes", "-o", "ConnectTimeout=8"}
	if interactive {
		args = append(args, "-tt")
	}
	args = append(args, host, RemoteShellCommand(cwd, command))
	return args
}
