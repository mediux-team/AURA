package logging

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestLongResultsAreCut(t *testing.T) {
	out := captureLog(t)
	ld := NewLogData("Refresh")
	step := ld.AddAction("Refresh", LevelInfo)
	ids := make([]string, 120)
	names := map[string]int{}
	for i := range ids {
		ids[i] = "id"
		names[strings.Repeat("k", i+1)] = i
	}
	step.AppendResult("ids", ids)
	step.AppendResult("names", names)
	step.AppendResult("body", strings.Repeat("x", 5000))
	step.Done("120 items")
	ld.Log()

	var line struct {
		Actions []*LogAction `json:"actions"`
	}
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	result := line.Actions[0].Result
	if list := result["ids"].([]any); len(list) != 51 || list[50] != "… and 70 more" {
		t.Errorf("ids = %d items, last %v", len(list), list[len(list)-1])
	}
	if m := result["names"].(map[string]any); len(m) != 51 || m["…"] != "and 70 more" {
		t.Errorf("names = %d keys", len(m))
	}
	if body := result["body"].(string); !strings.HasSuffix(body, "(3000 more characters)") {
		t.Errorf("body ends %q", body[len(body)-30:])
	}
}

func TestNestedStepsBelowTheLevelAreLeftOut(t *testing.T) {
	out := captureLog(t)
	LogLevel = zerolog.InfoLevel
	ld := NewLogData("Refresh")
	top := ld.AddAction("Refresh", LevelInfo)
	top.AddSubAction("Making GET request", LevelTrace).Done("200")
	library := top.AddSubAction("Library Movies", LevelDebug)
	library.AddSubAction("Skipped an item", LevelDebug).AppendWarning("no TMDB ID", "Heat")
	library.Complete()
	top.Done("1 library")
	ld.Log()

	var line struct {
		Actions []*LogAction `json:"actions"`
	}
	if err := json.Unmarshal(out.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	steps := line.Actions[0].SubActions
	// The trace request is left out, the debug library is kept for its warning
	if len(steps) != 1 || steps[0].Name != "Library Movies" || len(steps[0].SubActions) != 1 {
		t.Errorf("steps = %s", out.String())
	}
}
