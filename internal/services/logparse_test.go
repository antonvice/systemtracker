package services

import "testing"

func TestClassifyLine(t *testing.T) {
	cases := []struct {
		line  string
		level string
		badge string
	}{
		{"INFO:sync:PROGRESS scanned=25/100 25.0%", "progress", "PROG"},
		{"WARNING: low disk", "warning", "WARN"},
		{"ERROR: failed upload", "error", "ERR"},
		{"SKIPPED SUMMARY duplicates=2", "skipped", "SKIP"},
		{"DONE PROCESSING, SLEEPING interval_seconds=600", "done", "DONE"},
	}

	for _, tc := range cases {
		got := ClassifyLine("svc", "stream", tc.line)
		if got.Level != tc.level || got.Badge != tc.badge {
			t.Fatalf("%q: got %s/%s", tc.line, got.Level, got.Badge)
		}
	}
}

func TestClassifyLineProgressValue(t *testing.T) {
	got := ClassifyLine("svc", "stream", "DATAPOINT PROGRESS phase=upload 42.5% bytes=1/2")
	if got.Progress != 42.5 {
		t.Fatalf("expected progress 42.5, got %f", got.Progress)
	}
}
