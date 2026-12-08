package tasks

import (
	"errors"
	"testing"
	"time"
)

func reset(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		mu.Lock()
		tasks, lastSent = map[string]*Task{}, map[string]time.Time{}
		mu.Unlock()
	})
}

// next waits for the next change to a task
func next(t *testing.T, ch chan Task) Task {
	t.Helper()
	select {
	case task := <-ch:
		return task
	case <-time.After(5 * time.Second):
		t.Fatal("no change was sent")
		return Task{}
	}
}

// waitFor waits for a change that matches
func waitFor(t *testing.T, ch chan Task, match func(Task) bool) Task {
	t.Helper()
	for {
		if task := next(t, ch); match(task) {
			return task
		}
	}
}

func TestTaskRunsAndSendsItsProgress(t *testing.T) {
	reset(t)
	ch := Subscribe()
	defer Unsubscribe(ch)

	release := make(chan struct{})
	started := Start(KindSavedSetsBulk, "Redownload 3 saved sets", 3, func(task *Handle) {
		task.Progress(1, "Ice Age")
		task.AddError("Ice Age: Silo is down")
		<-release
		task.Progress(3, "")
		task.Finish(map[string]int{"queued": 2})
	})
	if !started.Running || started.Total != 3 || started.ID == "" {
		t.Fatalf("started = %+v", started)
	}
	if first := next(t, ch); first.ID != started.ID || !first.Running {
		t.Errorf("first change = %+v", first)
	}
	if running, ok := Running(KindSavedSetsBulk); !ok || running.ID != started.ID {
		t.Error("the task should be running")
	}
	failed := waitFor(t, ch, func(task Task) bool { return task.Failed == 1 })
	if len(failed.Errors) != 1 || failed.Errors[0] != "Ice Age: Silo is down" {
		t.Errorf("errors = %v", failed.Errors)
	}

	close(release)
	finished := waitFor(t, ch, func(task Task) bool { return !task.Running })
	if finished.Done != 3 || finished.FinishedAt == nil || finished.Error != "" || finished.Result == nil {
		t.Errorf("finished = %+v", finished)
	}
	if got, ok := Get(started.ID); !ok || got.Running {
		t.Errorf("Get = %+v, %v", got, ok)
	}
	if list := List(); len(list) != 1 || list[0].ID != started.ID {
		t.Errorf("List = %+v", list)
	}
}

func TestTaskFailureAndPanic(t *testing.T) {
	reset(t)
	ch := Subscribe()
	defer Unsubscribe(ch)

	failed := Start(KindRefreshMetadata, "Refresh", 1, func(task *Handle) { task.Fail(errors.New("Plex is down")) })
	if got := waitFor(t, ch, func(task Task) bool { return task.ID == failed.ID && !task.Running }); got.Error != "Plex is down" {
		t.Errorf("failed = %+v", got)
	}

	panicked := Start(KindRefreshMetadata, "Refresh", 1, func(task *Handle) { panic("boom") })
	if got := waitFor(t, ch, func(task Task) bool { return task.ID == panicked.ID && !task.Running }); got.Error != "unexpected error: boom" {
		t.Errorf("panicked = %+v", got)
	}
}

func TestProgressIsThrottledButTheEndIsAlwaysSent(t *testing.T) {
	reset(t)
	ch := Subscribe()
	defer Unsubscribe(ch)

	done := make(chan struct{})
	Start(KindRefreshMetadata, "Refresh", 1000, func(task *Handle) {
		for i := 1; i <= 1000; i++ {
			task.Progress(i, "")
		}
		close(done)
	})
	<-done
	sent := 0
	var last Task
	for last = next(t, ch); last.Running; last = next(t, ch) {
		sent++
	}
	if sent > 20 {
		t.Errorf("%d progress changes were sent, they should be throttled", sent)
	}
	if last.Done != 1000 {
		t.Errorf("the end should have every item done, got %d", last.Done)
	}
}

func TestCancel(t *testing.T) {
	reset(t)
	ch := Subscribe()
	defer Unsubscribe(ch)

	started := Start(KindCollectionSuggestions, "Scan", 0, func(task *Handle) {
		<-task.Context().Done()
		task.Fail(task.Context().Err())
	})
	if !Cancel(started.ID) {
		t.Fatal("Cancel = false for a running task")
	}
	got := waitFor(t, ch, func(task Task) bool { return task.ID == started.ID && !task.Running })
	if !got.Cancelled || got.Error != "" {
		t.Errorf("cancelled = %+v, want cancelled with no error", got)
	}
	if Cancel(started.ID) {
		t.Error("Cancel = true for a finished task")
	}
}
