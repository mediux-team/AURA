package logging

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/rs/zerolog"
)

// captureLog sends the log file's lines to a buffer, at the trace level. The console's lines are left out.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	out, _ := captureConsole(t)
	return out
}

// captureConsole sends the log file's lines and the console's lines to buffers, at the trace level, without colors
func captureConsole(t *testing.T) (file, console *bytes.Buffer) {
	t.Helper()
	previous, previousRuns, previousLevel, previousGlobal := LOGGER, runLogger, LogLevel, zerolog.GlobalLevel()
	previousOut, previousColor, previousJSON := consoleOut, consoleColor, consoleJSON
	t.Cleanup(func() {
		LOGGER, runLogger, LogLevel = previous, previousRuns, previousLevel
		zerolog.SetGlobalLevel(previousGlobal)
		consoleOut, consoleColor, consoleJSON = previousOut, previousColor, previousJSON
	})
	file, console = &bytes.Buffer{}, &bytes.Buffer{}
	logger := zerolog.New(file).Level(zerolog.TraceLevel)
	LOGGER, runLogger, LogLevel = &logger, &logger, zerolog.TraceLevel
	zerolog.SetGlobalLevel(zerolog.TraceLevel)
	consoleOut, consoleColor, consoleJSON = console, false, false
	return file, console
}

func TestRunLineHasItsIDs(t *testing.T) {
	out := captureLog(t)
	ld := NewLogData("Auto Download")
	ld.ParentID = "parent01"
	ld.AddAction("Checking", LevelInfo).Complete()
	ld.Log()

	var line map[string]any
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if id, _ := line["run_id"].(string); len(id) != 8 || id != ld.ID {
		t.Errorf("run_id = %v, want the run's 8 character ID %q", line["run_id"], ld.ID)
	}
	if line["parent_run_id"] != "parent01" {
		t.Errorf("parent_run_id = %v", line["parent_run_id"])
	}
	if NewLogData("other").ID == ld.ID {
		t.Error("each run should get its own ID")
	}
}
