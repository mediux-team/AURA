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
	SourceLogs    = "logs"
)

// LogEvent is a log entry that was just written, for the Logs page
type LogEvent struct {
	Type  string               `json:"type"` // entry
	Entry logging.WrittenEntry `json:"entry"`
}

// isLogsPageRequest reports whether the entry is the Logs page loading, or this stream.
// They aren't sent, or each new entry would make the Logs page load again and log another.
func isLogsPageRequest(entry logging.WrittenEntry) bool {
	return logging.IsLogsPageLoad(entry.Method, entry.Path, entry.Status)
}

// Event is an event from one part of aura
type Event struct {
	Source string `json:"source"` // queue, tasks, library or logs
	Event  any    `json:"event"`  // A downloadqueue.QueueEvent, tasks.Event, mediaserver.LibraryProgress or LogEvent
}

// StreamEvents godoc
// @Summary      Stream App Events
// @Description  Server-Sent Events stream of everything the app shows live, so a page needs one connection. Each event has its source: queue (Download Queue events, like GET /api/download/queue/stream), tasks (background tasks) library (how far loading the libraries has got, like GET /api/mediaserver/library/refresh/stream) or logs (each log entry as it's written). Sends a snapshot of the queue, tasks and library on connect.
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
	writtenLogs := logging.SubscribeWritten()
	defer logging.UnsubscribeWritten(writtenLogs)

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
	go forward(ctx, writtenLogs, events, func(entry logging.WrittenEntry) Event {
		if isLogsPageRequest(entry) {
			return Event{}
		}
		return Event{Source: SourceLogs, Event: LogEvent{Type: "entry", Entry: entry}}
	})

	httpx.StreamEvents(ctx, stream, events, func(event Event) { stream.Send(event) })
}

// forward sends each event of a source to the stream until the stream ends, leaving out the ones toEvent gives no source
func forward[T any](ctx context.Context, in <-chan T, out chan<- Event, toEvent func(T) Event) {
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-in:
			if !ok {
				return
			}
			// An event without a source isn't sent
			next := toEvent(event)
			if next.Source == "" {
				continue
			}
			select {
			case out <- next:
			case <-ctx.Done():
				return
			}
		}
	}
}
