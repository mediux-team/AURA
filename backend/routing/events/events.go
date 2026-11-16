package routes_events

import (
	"aura/database"
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/mediaserver"
	"aura/tasks"
	"aura/utils/httpx"
	"context"
	"net/http"
)

// Where an event comes from
const (
	SourceQueue   = "queue"
	SourceTasks   = "tasks"
	SourceLibrary = "library"
)

// Event is an event from one part of aura
type Event struct {
	Source string `json:"source"` // queue, tasks or library
	Event  any    `json:"event"`  // A downloadqueue.QueueEvent, tasks.Event or mediaserver.LibraryProgress
}

// StreamEvents godoc
// @Summary      Stream App Events
// @Description  Server-Sent Events stream of everything the app shows live, so a page needs one connection. Each event has its source: queue (Download Queue events, like GET /api/download/queue/stream), tasks (background tasks) or library (how far loading the libraries has got, like GET /api/mediaserver/library/refresh/stream). Sends a snapshot of each on connect.
// @Tags         Events
// @Produce      text/event-stream
// @Security     SessionCookie
// @Router       /api/events [get]
func StreamEvents(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Stream App Events", logging.LevelTrace)
	ctx = logging.WithCurrentAction(ctx, logAction)

	stream, ok := httpx.StartSSE(w)
	if !ok {
		return
	}

	queueEvents := downloadqueue.QueueBroadcaster.Subscribe()
	defer downloadqueue.QueueBroadcaster.Unsubscribe(queueEvents)
	taskChanges := tasks.Subscribe()
	defer tasks.Unsubscribe(taskChanges)
	libraryProgress, library := mediaserver.SubscribeLibraryProgress()
	defer mediaserver.UnsubscribeLibraryProgress(libraryProgress)

	// The Download Queue snapshot has the job IDs, the Download Queue page gets the jobs a page at a time
	jobIDs, Err := database.GetDownloadQueueJobIDs(ctx)
	if Err.Message != "" {
		jobIDs = []int64{}
	}
	stream.Send(Event{Source: SourceQueue, Event: downloadqueue.QueueEvent{Type: "snapshot", JobIDs: jobIDs}})
	// So the progress shows straight away while jobs are downloading
	for _, progress := range downloadqueue.QueueBroadcaster.AllProgress() {
		stream.Send(Event{Source: SourceQueue, Event: downloadqueue.QueueEvent{Type: "job_progress", Progress: &progress}})
	}
	stream.Send(Event{Source: SourceTasks, Event: tasks.Event{Type: "snapshot", Tasks: tasks.List()}})
	stream.Send(Event{Source: SourceLibrary, Event: library})

	// Each source keeps its order, the sources are sent as their events come
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	events := make(chan Event, 64)
	go forward(ctx, queueEvents, events, func(event downloadqueue.QueueEvent) Event {
		return Event{Source: SourceQueue, Event: event}
	})
	go forward(ctx, taskChanges, events, func(task tasks.Task) Event {
		return Event{Source: SourceTasks, Event: tasks.Event{Type: "task", Task: &task}}
	})
	go forward(ctx, libraryProgress, events, func(progress mediaserver.LibraryProgress) Event {
		return Event{Source: SourceLibrary, Event: progress}
	})

	httpx.StreamEvents(ctx, stream, events, func(event Event) { stream.Send(event) })
}

// forward sends each event of a source to the stream until the stream ends
func forward[T any](ctx context.Context, in <-chan T, out chan<- Event, toEvent func(T) Event) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-in:
			if !ok {
				return
			}
			select {
			case out <- toEvent(event):
			case <-ctx.Done():
				return
			}
		}
	}
}
