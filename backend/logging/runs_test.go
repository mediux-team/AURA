package logging

import (
	"context"
	"encoding/json"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDiscardedRunIsNotWritten(t *testing.T) {
	out := captureLog(t)
	ld := NewLogData("GET /logo.png")
	if !slices.Contains(OpenRuns(), ld) {
		t.Fatal("a new run should be open")
	}
	ld.Discard()
	ld.Log()
	if out.Len() != 0 || slices.Contains(OpenRuns(), ld) {
		t.Errorf("discarded run was written: %s", out.String())
	}
}

func TestWrittenRunIsNoLongerOpen(t *testing.T) {
	captureLog(t)
	ld := NewLogData("Backup Database")
	ld.AddAction("Backup Database", LevelInfo).Done("1 backup kept")
	ld.Log()
	if slices.Contains(OpenRuns(), ld) {
		t.Error("a written run should not be open")
	}
}

func TestOpenRunsAreWrittenOnShutdown(t *testing.T) {
	out := captureLog(t)
	ld := NewLogData("Refresh Media Items")
	ld.AddAction("Refresh Media Items", LevelInfo).AddSubAction("Library 4K Movies", LevelInfo)
	func() { NewLogData("Dropped poll") }()
	if FlushOpenRuns("aura shut down") < 1 {
		t.Fatal("the open run should be counted")
	}
	// The run ending after it was written isn't written again
	ld.Log()

	lines := 0
	for line := range strings.SplitSeq(strings.TrimSpace(out.String()), "\n") {
		var run struct {
			RunID   string       `json:"run_id"`
			Status  string       `json:"status"`
			Actions []*LogAction `json:"actions"`
		}
		if err := json.Unmarshal([]byte(line), &run); err != nil || run.RunID != ld.ID {
			continue
		}
		lines++
		last := run.Actions[len(run.Actions)-1]
		if last.Name != "Stopped before it finished" || last.Result["reason"] != "aura shut down" || run.Status == StatusSuccess {
			t.Errorf("run = %s", line)
		}
	}
	if strings.Contains(out.String(), "Dropped poll") {
		t.Errorf("a dropped run was written as unfinished: %s", out.String())
	}
	if lines != 1 {
		t.Errorf("run written %d times, want once: %s", lines, out.String())
	}
}

func TestRecoverWritesThePanic(t *testing.T) {
	out := captureLog(t)
	ld := NewLogData("Upgrade Saved Sets")
	func() {
		defer ld.Recover()
		ld.AddAction("Upgrade Saved Sets", LevelInfo)
		panic("index out of range")
	}()

	var run struct {
		Status  string       `json:"status"`
		Actions []*LogAction `json:"actions"`
	}
	if err := json.Unmarshal(out.Bytes(), &run); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	step := run.Actions[len(run.Actions)-1]
	if run.Status != StatusError || step.Name != "Panic" || step.Error == nil || step.Error.Message != "index out of range" ||
		!strings.Contains(step.Error.Detail["stack"].(string), "TestRecoverWritesThePanic") {
		t.Errorf("run = %s", out.String())
	}
}

func TestDroppedRunIsReportedInDevMode(t *testing.T) {
	out := captureLog(t)
	devMode.Store(true)
	t.Cleanup(func() { devMode.Store(false) })

	func() { NewLogData("Forgotten run") }()
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(out.String(), "Forgotten run") && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
		// It's reported when the next run starts
		NewLogData("next").Discard()
	}
	if !strings.Contains(out.String(), "The run 'Forgotten run' was dropped") {
		t.Errorf("not reported: %s", out.String())
	}
}

func TestQuietRunIsNotReportedWhenDropped(t *testing.T) {
	devMode.Store(true)
	t.Cleanup(func() { devMode.Store(false) })
	func() {
		CreateLoggingContext(WithQuiet(context.Background()), "Skipped Route")
		CreateLoggingContext(context.Background(), "Shown Run")
	}()
	runtime.GC()
	runtime.GC()
	openMu.Lock()
	dropped, shown := slices.Contains(droppedNames, "Skipped Route"), slices.Contains(droppedNames, "Shown Run")
	openMu.Unlock()
	if !shown {
		t.Skip("the runs weren't collected yet")
	}
	if dropped {
		t.Error("a quiet run should not be reported when it's dropped")
	}
}

func TestPageClosedTurnsFailuresIntoWarnings(t *testing.T) {
	ld := NewLogData("/api/mediux/image")
	step := ld.AddAction("Getting Image", LevelInfo)
	request := step.AddSubAction("MediUX: GET /assets/1", LevelTrace)
	request.SetError("GET request to MediUX stopped", "", nil)
	step.Complete()
	ld.Status = StatusError

	ld.PageClosed()
	ld.Discard()
	if ld.Status != StatusWarn || step.Status != StatusWarn || request.Status != StatusWarn {
		t.Errorf("statuses = %s %s %s", ld.Status, step.Status, request.Status)
	}
	if step.Warnings["request"] == nil || request.Error == nil {
		t.Errorf("the run should say the page was closed and keep the error: %v %v", step.Warnings, request.Error)
	}
}
