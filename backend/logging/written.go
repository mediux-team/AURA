package logging

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

// WrittenEntry is a log entry that was just written to the log file, for the Logs page's live updates
type WrittenEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`           // success, warn or error, from the entry and its steps
	Method    string    `json:"method,omitempty"` // The request's method, empty for a background task
	Path      string    `json:"path,omitempty"`   // The request's path, empty for a background task
	PageLoad  bool      `json:"page_load"`        // A request that only loaded data and went fine
}

// IsLogsPageLoad reports whether a request is the Logs page loading, or the app's events stream, and went fine.
// They're left out of the Logs page, each live update loads it again and would add another.
func IsLogsPageLoad(method, path, status string) bool {
	return strings.EqualFold(method, http.MethodGet) && status == StatusSuccess && (path == "/api/logs" || path == "/api/events")
}

var (
	writtenMu          sync.Mutex
	writtenSubscribers = map[chan WrittenEntry]struct{}{}
)

// SubscribeWritten sends each log entry written from now on to the channel
func SubscribeWritten() chan WrittenEntry {
	ch := make(chan WrittenEntry, 64)
	writtenMu.Lock()
	writtenSubscribers[ch] = struct{}{}
	writtenMu.Unlock()
	return ch
}

// UnsubscribeWritten stops sending log entries to the channel
func UnsubscribeWritten(ch chan WrittenEntry) {
	writtenMu.Lock()
	defer writtenMu.Unlock()
	if _, ok := writtenSubscribers[ch]; ok {
		delete(writtenSubscribers, ch)
		close(ch)
	}
}

// actionsHaveStatus reports whether one of the actions, or their steps, has the status
func actionsHaveStatus(actions []*LogAction, status string) bool {
	for _, action := range actions {
		if action != nil && (action.Status == status || actionsHaveStatus(action.SubActions, status)) {
			return true
		}
	}
	return false
}

// publishWritten tells the subscribers about an entry written to the log file. A slow subscriber misses it.
func publishWritten(ld *LogData) {
	writtenMu.Lock()
	defer writtenMu.Unlock()
	if len(writtenSubscribers) == 0 {
		return
	}

	entry := WrittenEntry{Timestamp: ld.Timestamp, Message: ld.Message, Status: StatusSuccess}
	switch {
	case ld.Status == StatusError || actionsHaveStatus(ld.Actions, StatusError):
		entry.Status = StatusError
	case ld.Status == StatusWarn || actionsHaveStatus(ld.Actions, StatusWarn):
		entry.Status = StatusWarn
	}
	if ld.Route != nil {
		entry.Method, entry.Path = ld.Route.Method, ld.Route.Path
		entry.PageLoad = strings.EqualFold(ld.Route.Method, http.MethodGet) && entry.Status == StatusSuccess
	}

	for ch := range writtenSubscribers {
		select {
		case ch <- entry:
		default:
		}
	}
}
