package services

import (
	"reflect"
	"testing"
)

func TestShellQuote(t *testing.T) {
	got := ShellQuote("it's ok")
	want := `'it'"'"'s ok'`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSSHArgs(t *testing.T) {
	got := SSHArgs("gpu", "~/gdrive_worker", "systemctl --user status demo.service", false)
	want := []string{
		"-o", "BatchMode=yes",
		"-o", "ConnectTimeout=8",
		"gpu",
		"cd $HOME/'gdrive_worker' && systemctl --user status demo.service",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
}
