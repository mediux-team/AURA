package jobs

import (
	"aura/logging"
	"context"
	"testing"
)

func TestRunTracking(t *testing.T) {
	const key JobKey = "test_job"
	t.Cleanup(func() {
		runsMu.Lock()
		delete(lastRuns, key)
		delete(runningSince, key)
		runsMu.Unlock()
	})

	// Running while it goes
	result := runResult{err: jobStoppedUnexpectedly}
	finish := startRun(key)
	if running, since, _ := runState(key); !running || since == "" {
		t.Fatalf("running = %v since %q, want running", running, since)
	}

	// A run that stops early is a failed run
	finish(&result)
	running, _, last := runState(key)
	if running || last == nil || last.Error != jobStoppedUnexpectedly {
		t.Fatalf("after a panic: running %v, last %+v", running, last)
	}

	// The steps with an error are counted, with their sub-steps
	ld := &logging.LogData{Actions: []*logging.LogAction{
		{Name: "a", Error: &logging.LogErrorInfo{Message: "x"}},
		{Name: "b", SubActions: []*logging.LogAction{{Name: "c", Error: &logging.LogErrorInfo{Message: "y"}}, {Name: "d"}}},
	}}
	finish = startRun(key)
	result = resultOf(ld, "")
	finish(&result)
	if _, _, last := runState(key); last == nil || last.Error != "" || last.Problems != 2 {
		t.Fatalf("last run = %+v, want no error and 2 problems", last)
	}
}

func TestEndJobUsesTheOneOutcomeInIt(t *testing.T) {
	ld := logging.NewLogData("Refresh")
	action := ld.AddAction("Refresh", logging.LevelInfo)
	load := action.AddSubAction("Fetching", logging.LevelDebug)
	load.AddSubAction("Loading Libraries", logging.LevelDebug).SetOutcome("4 of 4 libraries, 3755 items")
	load.AddSubAction("Saving", logging.LevelDebug)
	endJob(withManualRun(context.Background()), action, JobKeyRefreshMediaItemsAndCollections, logging.LogErrorInfo{})
	ld.Discard()
	if action.Outcome != "4 of 4 libraries, 3755 items" || action.Result["started"] != "manually" {
		t.Errorf("outcome %q, result %v", action.Outcome, action.Result)
	}
}
