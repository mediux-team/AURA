package logging

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestItemRunsAreLinkedToTheirJob(t *testing.T) {
	file, console := captureConsole(t)
	ctx, job := CreateLoggingContext(context.Background(), "Auto Download")
	jobStep := job.AddAction("Auto Download", LevelInfo)
	ctx = WithCurrentAction(ctx, jobStep)

	for _, title := range []string{"The Matrix (1999)", "Heat (1995)"} {
		itemCtx, item := ItemRun(ctx, title)
		if CurrentActionFromContext(itemCtx) != nil || LogDataFromContext(itemCtx) != item {
			t.Fatal("the item's context should have the item's run and no current step")
		}
		step := item.AddAction(title, LevelInfo)
		if title == "Heat (1995)" {
			step.SetError("set not found", "", nil)
		} else {
			step.Done("2 images queued")
		}
		item.Log()
	}
	jobStep.Done("2 items checked")
	job.Log()

	lines := strings.Split(strings.TrimSpace(file.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d: %s", len(lines), file.String())
	}
	var item, jobLine struct {
		RunID    string         `json:"run_id"`
		ParentID string         `json:"parent_run_id"`
		Items    map[string]int `json:"items"`
	}
	_ = json.Unmarshal([]byte(lines[0]), &item)
	_ = json.Unmarshal([]byte(lines[2]), &jobLine)
	if item.ParentID != job.ID || jobLine.RunID != job.ID {
		t.Errorf("item parent = %q, job = %q", item.ParentID, job.ID)
	}
	if jobLine.Items["success"] != 1 || jobLine.Items["error"] != 1 {
		t.Errorf("job items = %v", jobLine.Items)
	}

	out := console.String()
	if !strings.Contains(out, "[INFO]  Auto Download › The Matrix (1999): 2 images queued") ||
		!strings.Contains(out, "Auto Download › Heat (1995): failed: set not found") ||
		!strings.Contains(out, "Auto Download: 2 items checked  items_error=1 items_success=1") {
		t.Errorf("console = %s", out)
	}
}

func TestFollowUpRunIsLinked(t *testing.T) {
	ctx, job := CreateLoggingContext(context.Background(), "Download Queue Processing")
	followCtx, ld := CreateLoggingContext(FollowUp(ctx), "Labels and Tags")
	if ld == job || ld.ParentID != job.ID || ld.ParentName != "Download Queue Processing" {
		t.Errorf("got run %p parent %q %q", ld, ld.ParentID, ld.ParentName)
	}
	if CurrentActionFromContext(followCtx) != nil {
		t.Error("the follow-up shouldn't add to the job's steps")
	}
	ld.Discard()
	job.Discard()
}
