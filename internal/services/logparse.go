package services

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var percentPattern = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)%`)

func ClassifyLine(serviceID string, streamID string, text string) LogLine {
	level := "info"
	badge := "LOG"
	upper := strings.ToUpper(text)
	progress := -1.0

	switch {
	case strings.Contains(upper, "ERROR") || strings.Contains(upper, "FAILED") || strings.Contains(upper, "TRACEBACK"):
		level = "error"
		badge = "ERR"
	case strings.Contains(upper, "WARNING") || strings.Contains(upper, "WARN"):
		level = "warning"
		badge = "WARN"
	case strings.Contains(upper, "PROGRESS") || strings.Contains(upper, "DATAPOINT PROGRESS"):
		level = "progress"
		badge = "PROG"
	case strings.Contains(upper, "SKIPPED SUMMARY") || strings.Contains(upper, "SKIPPED"):
		level = "skipped"
		badge = "SKIP"
	case strings.Contains(upper, "DONE PROCESSING") || strings.Contains(upper, "STREAM DONE"):
		level = "done"
		badge = "DONE"
	case strings.Contains(upper, "START") || strings.Contains(upper, "REMOTE TOTAL"):
		level = "start"
		badge = "RUN"
	}

	if match := percentPattern.FindStringSubmatch(text); len(match) == 2 {
		if value, err := strconv.ParseFloat(match[1], 64); err == nil {
			progress = value
		}
	}

	return LogLine{
		ServiceID: serviceID,
		StreamID:  streamID,
		Time:      time.Now().Format("15:04:05"),
		Text:      text,
		Level:     level,
		Badge:     badge,
		Progress:  progress,
	}
}
