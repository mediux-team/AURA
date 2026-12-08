package autodownload

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"sync"
	"testing"
	"time"
)

func TestQueuedUpdate(t *testing.T) {
	saved := models.DBPosterSetDetail{
		PosterSet:     models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "b", Title: "B"}, Images: []models.ImageFile{{ID: "e1", Type: "titlecard"}}},
		SelectedTypes: models.SelectedTypes{Titlecard: true},
		AutoDownload:  true,
	}
	latest := models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "b", Title: "B updated"}, Images: []models.ImageFile{{ID: "e1", Type: "titlecard"}, {ID: "e2", Type: "titlecard"}}}
	changed := []ImageFileWithReason{{ImageFile: models.ImageFile{ID: "e2", Type: "titlecard"}, ReasonTitle: "Episode Added", Reason: "Season 01 Episode 02 added"}}

	update := queuedUpdate(saved, latest, changed)
	// The set is saved with its latest images, and keeps its options
	if update.Title != "B updated" || len(update.Images) != 2 || !update.SelectedTypes.Titlecard || !update.AutoDownload {
		t.Errorf("update = %+v, want the latest set with the saved options", update)
	}
	// Only the changed image is downloaded, with why
	if len(update.OnlyImages) != 1 || update.OnlyImages[0].ID != "e2" || update.OnlyImages[0].ReasonTitle != "Episode Added" {
		t.Errorf("OnlyImages = %+v, want only the added episode", update.OnlyImages)
	}
}

func TestLatestSavedItem(t *testing.T) {
	oldGet := getSavedSets
	t.Cleanup(func() { getSavedSets = oldGet })
	var filter models.DBFilter
	getSavedSets = func(_ context.Context, f models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		filter = f
		return database.PagedSavedItems{Items: []models.DBSavedItem{
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "Director's Cut"}, PosterSets: []models.DBPosterSetDetail{{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "cut"}}}}},
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies"}, PosterSets: []models.DBPosterSetDetail{{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "now"}}}}},
		}}, logging.LogErrorInfo{}
	}

	saved, found, Err := latestSavedItem(testContext(), models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies"})
	if Err.Message != "" || !found {
		t.Fatalf("latestSavedItem = %v %s", found, Err.Message)
	}
	if filter.ItemTMDB_ID != "1" || filter.ItemLibraryTitle != "Movies" {
		t.Errorf("filter = %+v, want the item's TMDB ID and library", filter)
	}
	// The item's own edition, as it is in the database now
	if len(saved.PosterSets) != 1 || saved.PosterSets[0].ID != "now" {
		t.Errorf("saved sets = %+v, want the set saved now for the item without an edition", saved.PosterSets)
	}

	if _, found, _ := latestSavedItem(testContext(), models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "Extended"}); found {
		t.Error("an edition without saved sets shouldn't be found")
	}
}

func TestFormatReasonDate(t *testing.T) {
	oldLocal := time.Local
	t.Cleanup(func() { time.Local = oldLocal })
	time.Local = time.FixedZone("EST", -5*60*60)

	// A MediUX date in UTC is shown in the server's time zone
	if got := formatReasonDate(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)); got != "1/1/2026 at 10:04:05 PM" {
		t.Errorf("formatReasonDate = %q", got)
	}
}

func TestCheckItemsRunsSeveralAtOnce(t *testing.T) {
	oldCheck := checkItem
	t.Cleanup(func() { checkItem = oldCheck })

	// The first item waits until every other item has been checked
	slow := make(chan struct{})
	var mu sync.Mutex
	checked := 0
	checkItem = func(_ context.Context, item models.DBSavedItem) AutoDownloadResult {
		if item.MediaItem.TMDB_ID == "slow" {
			select {
			case <-slow:
			case <-time.After(5 * time.Second):
				t.Error("the slow item held up the other items")
			}
			return AutoDownloadResult{OverallResult: "warning"}
		}
		mu.Lock()
		checked++
		if checked == 4 {
			close(slow)
		}
		mu.Unlock()
		if item.MediaItem.TMDB_ID == "bad" {
			return AutoDownloadResult{OverallResult: "error"}
		}
		return AutoDownloadResult{OverallResult: "success"}
	}

	items := []models.DBSavedItem{
		{MediaItem: models.MediaItem{TMDB_ID: "slow"}},
		{MediaItem: models.MediaItem{TMDB_ID: "1"}},
		{MediaItem: models.MediaItem{TMDB_ID: "2"}},
		{MediaItem: models.MediaItem{TMDB_ID: "bad"}},
		{MediaItem: models.MediaItem{TMDB_ID: "3"}},
	}
	counts, _ := checkItems(context.Background(), items, models.SourceAutoDownload)
	if counts["success"] != 3 || counts["error"] != 1 || counts["warning"] != 1 {
		t.Errorf("counts = %v, want 3 success, 1 error and 1 warning", counts)
	}
}

func TestEachItemIsARunOfTheCheck(t *testing.T) {
	oldCheck := checkItem
	t.Cleanup(func() { checkItem = oldCheck })
	itemRuns := map[string]*logging.LogData{}
	var mu sync.Mutex
	checkItem = func(ctx context.Context, item models.DBSavedItem) AutoDownloadResult {
		mu.Lock()
		itemRuns[item.MediaItem.TMDB_ID] = logging.LogDataFromContext(ctx)
		mu.Unlock()
		switch item.MediaItem.TMDB_ID {
		case "bad":
			return AutoDownloadResult{OverallResult: "error", OverallMessage: "Media Item not found in cache"}
		case "same":
			return AutoDownloadResult{OverallResult: "skipped", OverallMessage: "All sets were skipped"}
		}
		return AutoDownloadResult{OverallResult: "success", OverallMessage: "1 sets were successful"}
	}

	ctx, job := logging.CreateLoggingContext(context.Background(), "AutoDownload Check")
	items := []models.DBSavedItem{
		{MediaItem: models.MediaItem{TMDB_ID: "good", Title: "Heat"}},
		{MediaItem: models.MediaItem{TMDB_ID: "bad", Title: "Alien"}},
		{MediaItem: models.MediaItem{TMDB_ID: "same", Title: "Up"}},
	}
	checkItems(ctx, items, models.SourceAutoDownload)

	for id, run := range itemRuns {
		if run == nil || run == job || run.ParentID != job.ID {
			t.Fatalf("item %s run = %+v, want an item run of the check", id, run)
		}
	}
	good, bad, same := itemRuns["good"].Actions[0], itemRuns["bad"].Actions[0], itemRuns["same"].Actions[0]
	if good.Outcome != "1 sets were successful" || good.Level != logging.LevelInfo {
		t.Errorf("good = %q at %s", good.Outcome, good.Level)
	}
	if bad.Status != logging.StatusError || bad.Error == nil || bad.Error.Message != "Media Item not found in cache" {
		t.Errorf("bad = %s, %+v", bad.Status, bad.Error)
	}
	// An item with nothing to download is only shown at the debug level
	if same.Level != logging.LevelDebug || same.Outcome != "All sets were skipped" {
		t.Errorf("same = %q at %s", same.Outcome, same.Level)
	}
	if job.Items["success"] != 2 || job.Items["error"] != 1 {
		t.Errorf("job items = %v", job.Items)
	}
}
