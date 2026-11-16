package logging

import (
	"testing"
	"time"
)

func TestPublishWrittenSummarizesTheEntry(t *testing.T) {
	written := SubscribeWritten()
	defer UnsubscribeWritten(written)

	receive := func() WrittenEntry {
		select {
		case entry := <-written:
			return entry
		case <-time.After(time.Second):
			t.Fatal("the written entry wasn't sent")
		}
		return WrittenEntry{}
	}

	// A step's warning makes the entry a warning, and it isn't a page load then
	publishWritten(&LogData{Message: "/api/db", Status: StatusSuccess, Route: &LogRouteInfo{Method: "GET", Path: "/api/db"},
		Actions: []*LogAction{{Status: StatusSuccess, SubActions: []*LogAction{{Status: StatusWarn}}}}})
	if entry := receive(); entry.Status != StatusWarn || entry.PageLoad || entry.Method != "GET" || entry.Path != "/api/db" {
		t.Errorf("warned = %+v, want a warning that isn't a page load", entry)
	}

	// A GET that went fine is a page load
	publishWritten(&LogData{Message: "/api/db", Status: StatusSuccess, Route: &LogRouteInfo{Method: "GET", Path: "/api/db"}})
	if entry := receive(); entry.Status != StatusSuccess || !entry.PageLoad {
		t.Errorf("load = %+v, want a page load", entry)
	}

	// A background task has no request
	publishWritten(&LogData{Message: "AutoDownload", Status: StatusError})
	if entry := receive(); entry.Status != StatusError || entry.PageLoad || entry.Path != "" {
		t.Errorf("task = %+v, want a failed task", entry)
	}
}
