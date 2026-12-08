package logging

import (
	"context"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func consoleLines(out string) []string {
	return strings.Split(strings.TrimRight(out, "\n"), "\n")
}

func TestStepIsPrintedWhenItEnds(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("Auto Download")
	top := ld.AddAction("Auto Download", LevelInfo)
	step := top.AddSubAction("Checking sets", LevelInfo)
	step.AppendResult("items", 12)
	step.Done("3 new sets")

	line := console.String()
	if !strings.Contains(line, "[INFO]  Auto Download › Checking sets: 3 new sets  items=12") {
		t.Errorf("line = %q", line)
	}
	// The top step of the run's name is said by the run's line
	top.Done("2 items downloaded")
	if got := len(consoleLines(console.String())); got != 1 {
		t.Errorf("printed %d lines, want 1: %s", got, console.String())
	}
	ld.Log()
	last := consoleLines(console.String())[1]
	if !strings.Contains(last, "[INFO]  Auto Download: 2 items downloaded") {
		t.Errorf("run line = %q", last)
	}
}

func TestRequestPrintsOnlyItsLine(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("/api/media")
	ld.Route = &LogRouteInfo{Method: "GET", Path: "/api/media", ResponseBytes: 512}
	ld.AddAction("Reading the media", LevelInfo).Done("1 item")
	ld.Log()

	lines := consoleLines(console.String())
	if len(lines) != 1 || !strings.Contains(lines[0], "GET /api/media") || !strings.Contains(lines[0], "size=\"512 B\"") {
		t.Errorf("lines = %q", lines)
	}
}

func TestQuietRunIsNotPrinted(t *testing.T) {
	file, console := captureConsole(t)
	_, ld := CreateLoggingContext(WithQuiet(context.Background()), "Polling")
	ld.AddAction("Reading", LevelInfo).Done("nothing new")
	ld.Log()
	if console.Len() != 0 {
		t.Errorf("console = %q", console.String())
	}
	if file.Len() == 0 {
		t.Error("the quiet run should still be in the log file")
	}
}

func TestErrorIsPrintedOnceWithItsStep(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("Refresh")
	parent := ld.AddAction("Saving", LevelInfo)
	parent.AddSubAction("Writing the row", LevelInfo).SetError("database is locked", "try again", nil)
	parent.Complete()

	lines := consoleLines(console.String())
	if len(lines) != 2 {
		t.Fatalf("lines = %q", lines)
	}
	if !strings.Contains(lines[0], "[ERROR] Refresh › Saving › Writing the row: failed: database is locked (try again)") {
		t.Errorf("step line = %q", lines[0])
	}
	if !strings.Contains(lines[1], "[ERROR] Refresh › Saving: failed: a step failed") {
		t.Errorf("parent line = %q", lines[1])
	}
}

func TestLongPathIsShortened(t *testing.T) {
	_, console := captureConsole(t)
	step := NewLogData("Run").AddAction("A", LevelInfo)
	for _, name := range []string{"B", "C", "D", "E"} {
		step = step.AddSubAction(name, LevelInfo)
	}
	step.Done("done")
	if line := console.String(); !strings.Contains(line, "Run › … › C › D › E: done") {
		t.Errorf("line = %q", line)
	}
}

func TestStepsBelowTheLevelAreNotPrinted(t *testing.T) {
	_, console := captureConsole(t)
	LogLevel = zerolog.InfoLevel
	ld := NewLogData("Run")
	ld.AddAction("Debug step", LevelDebug).Done("hidden")
	ld.AddAction("Info step", LevelInfo).Done("shown")
	if line := console.String(); strings.Contains(line, "hidden") || !strings.Contains(line, "shown") {
		t.Errorf("console = %q", line)
	}
}

func TestEventHasNoDuration(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("Run")
	Event(WithLogData(context.Background(), ld), LevelWarn, "Skipped a chunk", map[string]any{"chunk": "users-3"})
	if line := console.String(); !strings.Contains(line, "[WARN]  Run › Skipped a chunk  chunk=users-3\n") {
		t.Errorf("line = %q", line)
	}
}

func TestQuietRunShowsOnceItHasWork(t *testing.T) {
	_, console := captureConsole(t)
	_, ld := CreateLoggingContext(WithQuiet(context.Background()), "Download Queue Worker")
	ld.AddAction("Checking for retries", LevelInfo).Done("2 due")
	ld.Show()
	ld.AddAction("Retrying", LevelInfo).Done("2 queued")
	ld.Log()

	lines := consoleLines(console.String())
	if len(lines) != 2 || !strings.Contains(lines[0], "Retrying: 2 queued") || !strings.Contains(lines[1], "Download Queue Worker") {
		t.Errorf("lines = %q", lines)
	}
}

func TestLevelsLineUp(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("Run")
	ld.AddAction("Info step", LevelInfo).Done("one")
	ld.AddAction("Debug step", LevelDebug).Done("two")
	lines := consoleLines(console.String())
	if len(lines) != 2 || strings.Index(lines[0], "Run ›") != strings.Index(lines[1], "Run ›") {
		t.Errorf("lines don't line up: %q", lines)
	}
}

func TestRepeatedNamesAreShownOnce(t *testing.T) {
	_, console := captureConsole(t)
	ld := NewLogData("Download Queue Worker")
	ld.AddAction("Claim Next Job", LevelInfo).AddSubAction("Claim Next Job", LevelInfo).Done("job 12")
	if line := console.String(); !strings.Contains(line, "Download Queue Worker › Claim Next Job: job 12") {
		t.Errorf("line = %q", line)
	}
}

func TestFastReadsShowAtDebugOnTheConsole(t *testing.T) {
	read := &LogData{Status: StatusSuccess, Route: &LogRouteInfo{Method: "GET"}, ElapsedMicroseconds: 2000}
	slow := &LogData{Status: StatusSuccess, Route: &LogRouteInfo{Method: "GET"}, ElapsedMicroseconds: 3_000_000}
	change := &LogData{Status: StatusSuccess, Route: &LogRouteInfo{Method: "PATCH"}, ElapsedMicroseconds: 2000}
	failed := &LogData{Status: StatusError, Route: &LogRouteInfo{Method: "GET"}, ElapsedMicroseconds: 2000}
	for _, c := range []struct {
		ld   *LogData
		want string
	}{{read, LevelDebug}, {slow, LevelInfo}, {change, LevelInfo}, {failed, LevelInfo}} {
		if got := consoleRequestLevel(c.ld, LevelInfo); got != c.want {
			t.Errorf("%s %s: got %s, want %s", c.ld.Route.Method, c.ld.Status, got, c.want)
		}
	}
}
