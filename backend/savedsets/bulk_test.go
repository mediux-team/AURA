package savedsets

import (
	"aura/database"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/models"
	"aura/tasks"
	"context"
	"testing"
	"time"
)

func savedItem(tmdbID string) models.DBSavedItem {
	return models.DBSavedItem{
		MediaItem:  models.MediaItem{TMDB_ID: tmdbID, Title: "Movie " + tmdbID, LibraryTitle: "Movies"},
		PosterSets: []models.DBPosterSetDetail{{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set-" + tmdbID}}, AutoDownload: true}},
	}
}

// setupBulk has saved items 1, 2 and 3, and records what each action did
func setupBulk(t *testing.T) *[]string {
	t.Helper()
	previous := []any{getSavedSets, addToQueue, checkItem, upsertSavedItem, deleteSavedItem, applyLabelsTags}
	t.Cleanup(func() {
		getSavedSets = previous[0].(func(context.Context, models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo))
		addToQueue = previous[1].(func(context.Context, models.DBSavedItem) logging.LogErrorInfo)
		checkItem = previous[2].(func(context.Context, models.DBSavedItem) autodownload.AutoDownloadResult)
		upsertSavedItem = previous[3].(func(context.Context, models.DBSavedItem) logging.LogErrorInfo)
		deleteSavedItem = previous[4].(func(context.Context, string, string, string) logging.LogErrorInfo)
		applyLabelsTags = previous[5].(func(context.Context, models.DBSavedItem) logging.LogErrorInfo)
	})
	previousWatch := []any{isItemWatched, watchItem, stopWatching}
	t.Cleanup(func() {
		isItemWatched = previousWatch[0].(func(context.Context, string, string, string) (bool, logging.LogErrorInfo))
		watchItem = previousWatch[1].(func(context.Context, models.MediaItem) logging.LogErrorInfo)
		stopWatching = previousWatch[2].(func(context.Context, string, string, string) logging.LogErrorInfo)
	})
	calls := &[]string{}
	// Item 3 is already notified about
	isItemWatched = func(ctx context.Context, tmdbID, library, edition string) (bool, logging.LogErrorInfo) {
		return tmdbID == "3", logging.LogErrorInfo{}
	}
	watchItem = func(ctx context.Context, item models.MediaItem) logging.LogErrorInfo {
		*calls = append(*calls, "watch "+item.TMDB_ID)
		return logging.LogErrorInfo{}
	}
	stopWatching = func(ctx context.Context, tmdbID, library, edition string) logging.LogErrorInfo {
		*calls = append(*calls, "stop "+tmdbID)
		return logging.LogErrorInfo{}
	}
	getSavedSets = func(ctx context.Context, filter models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		return database.PagedSavedItems{Items: []models.DBSavedItem{savedItem("1"), savedItem("2"), savedItem("3")}}, logging.LogErrorInfo{}
	}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		*calls = append(*calls, "queue "+item.MediaItem.TMDB_ID+" "+item.Source)
		return logging.LogErrorInfo{}
	}
	checkItem = func(ctx context.Context, item models.DBSavedItem) autodownload.AutoDownloadResult {
		if item.MediaItem.TMDB_ID == "2" {
			return autodownload.AutoDownloadResult{Item: item.MediaItem.Title, OverallResult: "error", OverallMessage: "MediUX is down"}
		}
		return autodownload.AutoDownloadResult{Item: item.MediaItem.Title, OverallResult: "skipped"}
	}
	upsertSavedItem = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		*calls = append(*calls, "save "+item.MediaItem.TMDB_ID)
		if item.PosterSets[0].AutoDownload {
			*calls = append(*calls, "on")
		}
		return logging.LogErrorInfo{}
	}
	deleteSavedItem = func(ctx context.Context, tmdbID, library, edition string) logging.LogErrorInfo {
		*calls = append(*calls, "delete "+tmdbID)
		return logging.LogErrorInfo{}
	}
	applyLabelsTags = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		*calls = append(*calls, "labels "+item.MediaItem.TMDB_ID)
		return logging.LogErrorInfo{}
	}
	return calls
}

func runAndWait(t *testing.T, action string, items []Item) tasks.Task {
	t.Helper()
	started, err := StartBulk(action, items)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if task, _ := tasks.Get(started.ID); !task.Running {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the task didn't finish")
	return tasks.Task{}
}

func TestBulkActions(t *testing.T) {
	calls := setupBulk(t)
	items := []Item{{TMDB_ID: "1", LibraryTitle: "Movies"}, {TMDB_ID: "3", LibraryTitle: "Movies"}}

	for action, want := range map[string][]string{
		ActionRedownload:      {"queue 1 bulk_redownload", "queue 3 bulk_redownload"},
		ActionAutoDownloadOff: {"save 1", "save 3"},
		ActionAutoDownloadOn:  {"save 1", "on", "save 3", "on"},
		ActionApplyLabelsTags: {"labels 1", "labels 3"},
		ActionDelete:          {"delete 1", "delete 3"},
		ActionNotifyOn:        {"watch 1"},
		ActionNotifyOff:       {"stop 1", "stop 3"},
	} {
		*calls = nil
		task := runAndWait(t, action, items)
		result, _ := task.Result.(BulkResult)
		if task.Error != "" || task.Failed != 0 || task.Done != 2 || result.Done != 2 {
			t.Errorf("%s task = %+v", action, task)
		}
		if len(*calls) != len(want) {
			t.Errorf("%s calls = %v, want %v", action, *calls, want)
			continue
		}
		for i := range want {
			if (*calls)[i] != want[i] {
				t.Errorf("%s calls = %v, want %v", action, *calls, want)
				break
			}
		}
	}
}

func TestBulkRecheckKeepsEachResultAndTheFailures(t *testing.T) {
	setupBulk(t)
	task := runAndWait(t, ActionRecheck, []Item{
		{TMDB_ID: "1", LibraryTitle: "Movies"},
		{TMDB_ID: "2", LibraryTitle: "Movies"},
		{TMDB_ID: "9", LibraryTitle: "Movies"}, // Not saved anymore
	})
	result, _ := task.Result.(BulkResult)
	if len(result.Rechecks) != 2 || result.Done != 1 || task.Failed != 2 || len(task.Errors) != 2 {
		t.Errorf("task = %+v, result = %+v", task, result)
	}
	if _, err := StartBulk("explode", []Item{{TMDB_ID: "1"}}); err == nil {
		t.Error("an unknown action should be refused")
	}
	if _, err := StartBulk(ActionDelete, nil); err == nil {
		t.Error("no items should be refused")
	}
}
