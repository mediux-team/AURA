package routes_logging

import "testing"

func TestLogLineHasText(t *testing.T) {
	line := []byte(`{"level":"info","message":"Download Queue","actions":[{"name":"Downloading Star Wars","results":{"count":2}}]}`)
	for text, want := range map[string]bool{"star wars": true, "download queue": true, "level": false, "results": false, "heat": false} {
		if got := logLineHasText(line, text); got != want {
			t.Errorf("logLineHasText(%q) = %v, want %v", text, got, want)
		}
	}
}
