package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"aura/tasks"
	"context"
	"slices"
	"testing"
	"time"
)

// waitForTask waits for a background task to finish
func waitForTask(t *testing.T, id string) tasks.Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if task, ok := tasks.Get(id); ok && !task.Running {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the task didn't finish")
	return tasks.Task{}
}

func TestRetryAllFailedDownloads(t *testing.T) {
	ctx, stubs := setupRetryStubs(t)
	failures := []database.DownloadHistoryEntry{
		{ID: 10, TMDB_ID: "100", LibraryTitle: "Movies", MediaItemTitle: "Hope", SetID: "a", Source: models.SourceAutoUpgrade,
			FailedImages: []models.ImageDownloadResult{{ImageType: "poster"}}},
		{ID: 11, TMDB_ID: "100", LibraryTitle: "Movies", MediaItemTitle: "Hope", SetID: "b", RetryCount: 2},
		{ID: 12, TMDB_ID: "100", LibraryTitle: "Movies", MediaItemTitle: "Hope", SetID: "gone"},
		{ID: 13, TMDB_ID: "200", LibraryTitle: "Movies", MediaItemTitle: "Waiting", SetID: "c"},
	}
	getAllFailures = func(context.Context) ([]database.DownloadHistoryEntry, logging.LogErrorInfo) {
		return failures, logging.LogErrorInfo{}
	}
	t.Cleanup(func() {
		getAllFailures = func(ctx context.Context) ([]database.DownloadHistoryEntry, logging.LogErrorInfo) {
			entries, _, Err := database.GetDownloadHistory(ctx, "", -1, 0)
			return entries, Err
		}
	})
	stubs.jobs = []database.DownloadQueueJob{{TMDB_ID: "200", LibraryTitle: "Movies", Status: "pending"}}

	started, err := RetryAllFailedDownloads(ctx)
	if err != nil {
		t.Fatal(err)
	}
	task := waitForTask(t, started.ID)
	result, _ := task.Result.(RetryAllResult)
	if result != (RetryAllResult{Jobs: 1, Retried: 2, AlreadyQueued: 1, Failed: 1}) || task.Failed != 1 {
		t.Fatalf("result = %+v, failed %d", result, task.Failed)
	}

	// The item's two failed sets go in one job, as a manual retry with the most retries, from the newest failure's source
	if len(stubs.queued) != 1 {
		t.Fatalf("jobs = %d, want 1", len(stubs.queued))
	}
	job := stubs.queued[0]
	if len(job.PosterSets) != 2 || job.PosterSets[0].ID != "a" || job.PosterSets[1].ID != "b" {
		t.Errorf("sets = %+v, want a and b", job.PosterSets)
	}
	if job.Source != models.SourceAutoUpgrade || job.Retry == nil || *job.Retry != (models.RetryInfo{Number: 3, Manual: true}) {
		t.Errorf("source %q, retry %+v", job.Source, job.Retry)
	}
	// Only the poster that failed in set a, all of set b
	if only := job.PosterSets[0].OnlyImages; len(only) != 1 || only[0].ID != "latest-a" || job.PosterSets[1].OnlyImages != nil {
		t.Errorf("only images = %+v / %+v", only, job.PosterSets[1].OnlyImages)
	}
	if !slices.Equal(stubs.retried, []int64{10, 11}) {
		t.Errorf("retried = %v, want 10 and 11", stubs.retried)
	}

	// It doesn't start while MediUX asks aura to slow down, or without failures
	stubs.paused = time.Now().Add(time.Minute)
	if _, err := RetryAllFailedDownloads(ctx); err == nil {
		t.Error("Retry All while MediUX is paused should fail")
	}
	stubs.paused = time.Time{}
	failures = nil
	if _, err := RetryAllFailedDownloads(ctx); err == nil {
		t.Error("Retry All without failed downloads should fail")
	}
}

func TestAddRetrySet(t *testing.T) {
	set := func(only ...string) models.DBPosterSetDetail {
		detail := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "a"}}}
		for _, id := range only {
			detail.OnlyImages = append(detail.OnlyImages, models.QueuedImage{ID: id})
		}
		return detail
	}
	// A set that failed twice downloads the images of both failures
	sets := addRetrySet(addRetrySet(nil, set("1")), set("1", "2"))
	if len(sets) != 1 || len(sets[0].OnlyImages) != 2 {
		t.Errorf("sets = %+v, want one set with images 1 and 2", sets)
	}
	// Or the whole set, if one failure was for the whole set
	sets = addRetrySet(sets, set())
	if len(sets) != 1 || sets[0].OnlyImages != nil {
		t.Errorf("sets = %+v, want the whole set", sets)
	}
}
