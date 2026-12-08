package routes_logging

import (
	"aura/logging"
	"testing"
)

func TestLogLineHasText(t *testing.T) {
	line := []byte(`{"level":"info","message":"Download Queue","actions":[{"name":"Downloading Star Wars","results":{"count":2}}]}`)
	for text, want := range map[string]bool{"star wars": true, "download queue": true, "level": false, "results": false, "heat": false} {
		if got := logLineHasText(line, text); got != want {
			t.Errorf("logLineHasText(%q) = %v, want %v", text, got, want)
		}
	}
}

func TestLogEntryKinds(t *testing.T) {
	pageLoad := &logging.LogData{Status: logging.StatusSuccess, Route: &logging.LogRouteInfo{Method: "GET", Path: "/api/logs"}}
	change := &logging.LogData{Status: logging.StatusSuccess, Route: &logging.LogRouteInfo{Method: "PATCH", Path: "/api/config"}}
	// A step's warning makes the entry a warning, even when the entry says success
	warnedLoad := &logging.LogData{Status: logging.StatusSuccess, Route: &logging.LogRouteInfo{Method: "GET", Path: "/api/db"},
		Actions: []*logging.LogAction{{Status: logging.StatusSuccess, SubActions: []*logging.LogAction{{Status: logging.StatusWarn}}}}}
	failedTask := &logging.LogData{Status: logging.StatusError, Level: "error", Message: "AutoDownload"}

	cases := []struct {
		name     string
		entry    *logging.LogData
		kinds    []string
		pageLoad bool
	}{
		{"page load", pageLoad, []string{logKindRequests}, true},
		{"change", change, []string{logKindRequests}, false},
		{"warned load", warnedLoad, []string{logKindRequests, logKindWarnings}, false},
		{"failed task", failedTask, []string{logKindTasks, logKindErrors}, false},
	}
	for _, c := range cases {
		for _, kind := range []string{logKindErrors, logKindWarnings, logKindRequests, logKindTasks} {
			want := false
			for _, k := range c.kinds {
				want = want || k == kind
			}
			if got := isLogEntryKind(c.entry, kind); got != want {
				t.Errorf("%s: isLogEntryKind(%s) = %v, want %v", c.name, kind, got, want)
			}
		}
		if got := isPageLoad(c.entry); got != c.pageLoad {
			t.Errorf("%s: isPageLoad = %v, want %v", c.name, got, c.pageLoad)
		}
	}
}

func TestLogsPageLoadsAreLeftOut(t *testing.T) {
	ok := func(method, path string) *logging.LogData {
		return &logging.LogData{Status: logging.StatusSuccess, Route: &logging.LogRouteInfo{Method: method, Path: path}}
	}
	failed := ok("GET", "/api/logs")
	failed.Status = logging.StatusError
	for _, c := range []struct {
		entry *logging.LogData
		want  bool
	}{
		{ok("GET", "/api/logs"), true},
		{ok("GET", "/api/events"), true},
		{ok("GET", "/api/db"), false},
		{ok("DELETE", "/api/logs"), false},
		{failed, false}, // A failed load still shows
	} {
		got := isPageLoad(c.entry) && logging.IsLogsPageLoad(c.entry.Route.Method, c.entry.Route.Path, logging.StatusSuccess)
		if got != c.want {
			t.Errorf("%s %s (%s) left out = %v, want %v", c.entry.Route.Method, c.entry.Route.Path, c.entry.Status, got, c.want)
		}
	}
}

func TestItemRunsAreFilteredByTheirJob(t *testing.T) {
	runNames := map[string]string{"job00001": "AutoDownload Check"}
	for _, c := range []struct {
		entry *logging.LogData
		want  string
	}{
		{&logging.LogData{Message: "AutoDownload Check", ID: "job00001"}, "AutoDownload Check"},
		{&logging.LogData{Message: "Solo (2018) · Movies", ParentID: "job00001", ParentName: "AutoDownload Check"}, "AutoDownload Check"},
		{&logging.LogData{Message: "Solo (2018) · Movies", ParentID: "job00001"}, "AutoDownload Check"}, // Written before items had their job's name
		{&logging.LogData{Message: "Solo (2018) · Movies", ParentID: "gone0001"}, ""},
	} {
		if got := taskName(c.entry, runNames); got != c.want {
			t.Errorf("taskName(%q) = %q, want %q", c.entry.Message, got, c.want)
		}
	}
}
