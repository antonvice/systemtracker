package terminal

import (
	"context"
	"strings"
	"testing"

	"systemtracker/internal/services"
)

func TestSSHTerminalCommandIsFishSafe(t *testing.T) {
	cmd := terminalCommand(context.Background(), services.Manifest{
		ID:   "gpu",
		Kind: "ssh",
		Host: "gpu",
		CWD:  "~/gdrive_worker",
	})
	rendered := strings.Join(cmd.Args, " ")
	if strings.Contains(rendered, "${") {
		t.Fatalf("ssh terminal command should not use POSIX parameter expansion: %s", rendered)
	}
	if !strings.Contains(rendered, "exec bash -l") {
		t.Fatalf("ssh terminal command should launch bash login shell: %s", rendered)
	}
}
