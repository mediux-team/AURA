package routes_events

import (
	downloadqueue "aura/download/queue"
	"aura/tasks"
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type testEvent struct {
	Source string         `json:"source"`
	Event  map[string]any `json:"event"`
}

func TestStreamEventsSendsEverySourceOnOneStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(StreamEvents))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	events := make(chan testEvent, 32)
	go func() {
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			data, ok := strings.CutPrefix(scanner.Text(), "data: ")
			if !ok {
				continue
			}
			var event testEvent
			if err := json.Unmarshal([]byte(data), &event); err == nil {
				events <- event
			}
		}
		close(events)
	}()
	next := func() testEvent {
		select {
		case event, ok := <-events:
			if !ok {
				t.Fatal("the stream ended")
			}
			return event
		case <-ctx.Done():
			t.Fatal("no event came")
		}
		return testEvent{}
	}

	// A snapshot of each source when the stream connects
	snapshots := map[string]bool{}
	for range 3 {
		event := next()
		snapshots[event.Source] = true
		if event.Source != SourceLibrary && event.Event["type"] != "snapshot" {
			t.Errorf("first %s event = %v, want the snapshot", event.Source, event.Event)
		}
	}
	if !snapshots[SourceQueue] || !snapshots[SourceTasks] || !snapshots[SourceLibrary] {
		t.Fatalf("snapshots = %v, want queue, tasks and library", snapshots)
	}

	// Then the changes of each source
	downloadqueue.QueueBroadcaster.Publish(downloadqueue.QueueEvent{Type: "queue_reordered"})
	tasks.Start(tasks.KindSavedSetsBulk, "Test task", 1, func(task *tasks.Handle) {})
	gotQueue, gotTaskFinished := false, false
	for !gotQueue || !gotTaskFinished {
		event := next()
		switch {
		case event.Source == SourceQueue && event.Event["type"] == "queue_reordered":
			gotQueue = true
		case event.Source == SourceTasks && event.Event["type"] == "task":
			task, _ := event.Event["task"].(map[string]any)
			if task["title"] == "Test task" && task["running"] == false {
				gotTaskFinished = true
			}
		}
	}
}
