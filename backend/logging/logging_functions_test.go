package logging

import (
	"context"
	"testing"
)

func TestSubActionWithoutCurrentAction(t *testing.T) {
	// A context without an action still gives a sub-action that can be used
	ctx, logAction := AddSubActionToContext(context.Background(), "test", LevelInfo)
	if logAction == nil {
		t.Fatal("expected a sub-action")
	}
	logAction.SetError("failed", "", nil)
	if logAction.Error == nil || logAction.Error.Message != "failed" {
		t.Errorf("Error = %+v", logAction.Error)
	}
	if CurrentActionFromContext(ctx) != logAction {
		t.Error("the sub-action should be the current action")
	}
}

func TestFailuresAsWarnings(t *testing.T) {
	// A failed step inside a step with FailuresAsWarnings is a warning, and the run doesn't fail
	ld := &LogData{Message: "Labels and Tags"}
	step := ld.AddAction("Labels and Tags", LevelInfo)
	step.FailuresAsWarnings()
	request := step.AddSubAction("Sonarr: GET /api/v3/series", LevelTrace)
	request.SetError("connection refused", "Check that Sonarr is running", nil)
	step.Complete()

	if request.Status != StatusWarn || request.Error == nil || request.Warnings["error"] != "connection refused" {
		t.Errorf("request step = %s, %+v, %v", request.Status, request.Error, request.Warnings)
	}
	if step.Status == StatusError {
		t.Error("the step shouldn't fail")
	}
	if stepError(request) != nil {
		t.Error("the console shouldn't show the warning as a failure")
	}
}

func TestHideEmptySteps(t *testing.T) {
	// Checks that pass without saying anything are left out, the ones with a warning stay
	ld := NewLogData("Bootstrap")
	step := ld.AddAction("Validating Config", LevelDebug)
	step.HideEmptySteps()
	section := step.AddSubAction("Validating Jobs Config", LevelTrace)
	section.AddSubAction("Validating Job Setting", LevelTrace)
	warned := step.AddSubAction("Validating Images Config", LevelTrace)
	warned.AppendWarning("images", "cache folder missing")
	step.Complete()

	kept := filterSteps(ld.Actions, LevelError)
	if len(kept) != 1 || len(kept[0].SubActions) != 1 || kept[0].SubActions[0] != warned {
		t.Errorf("kept %d steps, want only the one that warned", len(kept[0].SubActions))
	}
	ld.Discard()
}
