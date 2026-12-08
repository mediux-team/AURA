package logging

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestDoneSaysWhatTheStepDid(t *testing.T) {
	step := NewLogData("run").AddAction("Downloading", LevelInfo)
	step.Donef("%d images downloaded", 3)
	if step.Outcome != "3 images downloaded" || !step.Completed || step.Status != StatusSuccess {
		t.Errorf("step = %+v", step)
	}
}

func TestEventIsAStepOfTheCurrentStep(t *testing.T) {
	ld := NewLogData("run")
	step := ld.AddAction("Checking", LevelInfo)
	ctx := WithCurrentAction(WithLogData(context.Background(), ld), step)

	Event(ctx, LevelInfo, "Renamed a creator", map[string]any{"from": "look.shinji", "to": "lookshinji"})
	Event(ctx, LevelError, "Couldn't save", map[string]any{"table": "PosterSets"})

	if len(step.SubActions) != 2 {
		t.Fatalf("steps = %d, want 2 events", len(step.SubActions))
	}
	renamed := step.SubActions[0]
	if renamed.Kind != KindEvent || renamed.Name != "Renamed a creator" || renamed.Result["to"] != "lookshinji" || !renamed.Completed {
		t.Errorf("event = %+v", renamed)
	}
	// An error event makes its step an error
	step.Complete()
	if step.Status != StatusError || step.Error == nil || step.Error.Message != "Couldn't save" {
		t.Errorf("step = %s, %+v", step.Status, step.Error)
	}

	// In a run without a current step, it's one of the run's steps
	ld = NewLogData("run")
	Event(WithLogData(context.Background(), ld), LevelWarn, "Skipped a chunk", nil)
	if len(ld.Actions) != 1 || ld.Actions[0].Kind != KindEvent || ld.Actions[0].Status != StatusWarn {
		t.Errorf("actions = %+v", ld.Actions)
	}
}

func TestEventOutsideARunIsWritten(t *testing.T) {
	out := captureLog(t)
	Event(context.Background(), LevelInfo, "Shutting down", map[string]any{"reason": "stopped"})

	var line struct {
		Message string       `json:"message"`
		RunID   string       `json:"run_id"`
		Actions []*LogAction `json:"actions"`
	}
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatalf("%v: %s", err, out.String())
	}
	if line.Message != "Shutting down" || line.RunID == "" || len(line.Actions) != 1 || line.Actions[0].Kind != KindEvent ||
		line.Actions[0].Result["reason"] != "stopped" {
		t.Errorf("line = %s", out.String())
	}
}

func TestEmptyStepsAreReportedOnceInDevMode(t *testing.T) {
	out, console := captureConsole(t)
	devMode.Store(true)
	t.Cleanup(func() { devMode.Store(false) })
	emptySteps.Clear()

	run := NewLogData("run")
	run.AddAction("Nothing to say", LevelInfo).Complete()
	run.AddAction("Nothing to say", LevelInfo).Complete()
	run.AddAction("Has an outcome", LevelInfo).Done("1 item checked")
	if got := strings.Count(out.String(), "ended without an outcome"); got != 1 {
		t.Errorf("reported %d times, want once: %s", got, out.String())
	}
	// The console gets one line for the run, not one for each step
	run.Log()
	if strings.Contains(console.String(), "The step") ||
		!strings.Contains(console.String(), "[TRACE] run: 1 step ended without an outcome: Nothing to say") {
		t.Errorf("console = %q", console.String())
	}
}
