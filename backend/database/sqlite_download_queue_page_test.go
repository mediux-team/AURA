package database

import (
	"aura/models"
	"slices"
	"testing"
)

func TestGetDownloadQueuePage(t *testing.T) {
	db := openTestMediaDB(t)
	sources := []string{models.SourceAutoDownload, models.SourcePlexRefresh, "", models.SourcePlexRefresh, models.SourcePlexRefresh}
	for i, source := range sources {
		item := models.DBSavedItem{MediaItem: models.MediaItem{TMDB_ID: string(rune('1' + i)), LibraryTitle: "Movies", Title: "Movie"}, Source: source}
		if _, Err := db.EnqueueDownloadQueueJob(testContext(), item); Err.Message != "" {
			t.Fatal(Err.Message)
		}
	}
	// The second job is downloading
	exec(t, db.conn, `UPDATE DownloadQueueJobs SET status = 'processing', started_at = CURRENT_TIMESTAMP WHERE id = 2`)

	page, Err := db.GetDownloadQueuePage(testContext(), "", "", 2, 0)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	ids := func(jobs []DownloadQueueJob) (out []int64) {
		for _, job := range jobs {
			out = append(out, job.ID)
		}
		return out
	}
	// The job downloading first, then in the order they download
	if got := ids(page.Jobs); !slices.Equal(got, []int64{2, 1}) {
		t.Errorf("first page = %v, want [2 1]", got)
	}
	if page.Total != 5 || page.AllTotal != 5 {
		t.Errorf("total = %d, all total = %d, want 5 and 5", page.Total, page.AllTotal)
	}
	if page.NextJobID != 1 {
		t.Errorf("next job = %d, want 1", page.NextJobID)
	}
	if len(page.Processing) != 1 || page.Processing[0].ID != 2 || page.Processing[0].Payload.Source != models.SourcePlexRefresh {
		t.Errorf("processing = %+v, want job 2 from Plex refresh", page.Processing)
	}
	// A job without a source is from the Download Window
	want := map[string]int{models.SourceAutoDownload: 1, models.SourcePlexRefresh: 3, models.SourceDownloadWindow: 1}
	for source, count := range want {
		if page.Sources[source] != count {
			t.Errorf("sources = %v, want %v", page.Sources, want)
			break
		}
	}
	// The job's item is read with it
	if page.Jobs[1].Payload.MediaItem.TMDB_ID != "1" {
		t.Errorf("job item = %+v, want its media item", page.Jobs[1].Payload.MediaItem)
	}

	// The next page
	page, _ = db.GetDownloadQueuePage(testContext(), "", "", 2, 2)
	if got := ids(page.Jobs); !slices.Equal(got, []int64{3, 4}) {
		t.Errorf("second page = %v, want [3 4]", got)
	}

	// Only one source's jobs
	page, _ = db.GetDownloadQueuePage(testContext(), models.SourcePlexRefresh, "", -1, 0)
	if got := ids(page.Jobs); !slices.Equal(got, []int64{2, 4, 5}) || page.Total != 3 || page.AllTotal != 5 {
		t.Errorf("Plex refresh = %v, total %d of %d, want [2 4 5], 3 of 5", got, page.Total, page.AllTotal)
	}
	page, _ = db.GetDownloadQueuePage(testContext(), models.SourceDownloadWindow, "", -1, 0)
	if got := ids(page.Jobs); !slices.Equal(got, []int64{3}) {
		t.Errorf("Download Window = %v, want [3]", got)
	}

	jobIDs, Err := db.GetDownloadQueueJobIDs(testContext())
	if Err.Message != "" || !slices.Equal(jobIDs, []int64{1, 2, 3, 4, 5}) {
		t.Errorf("job IDs = %v, %s", jobIDs, Err.Message)
	}
}

func TestGetDownloadQueuePageEmpty(t *testing.T) {
	db := openTestMediaDB(t)
	page, Err := db.GetDownloadQueuePage(testContext(), "", "", 20, 0)
	if Err.Message != "" || len(page.Jobs) != 0 || page.Total != 0 || page.NextJobID != 0 || page.Jobs == nil || page.Processing == nil {
		t.Errorf("empty page = %+v, %s", page, Err.Message)
	}
}

func TestGetDownloadQueuePageSearch(t *testing.T) {
	db := openTestMediaDB(t)
	items := []models.DBSavedItem{
		{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Title: "Star Wars"}},
		{MediaItem: models.MediaItem{TMDB_ID: "2", LibraryTitle: "Movies", Title: "Alien"}, PosterSets: []models.DBPosterSetDetail{
			{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set", Title: "Alien Set", Creator: "starcreator"}}},
		}},
		{MediaItem: models.MediaItem{TMDB_ID: "3", LibraryTitle: "4K Movies", Title: "Heat"}, Source: models.SourcePlexRefresh},
		{MediaItem: models.MediaItem{TMDB_ID: "4", LibraryTitle: "Movies", Title: "100% Wolf"}},
	}
	for _, item := range items {
		if _, Err := db.EnqueueDownloadQueueJob(testContext(), item); Err.Message != "" {
			t.Fatal(Err.Message)
		}
	}
	ids := func(jobs []DownloadQueueJob) (out []int64) {
		for _, job := range jobs {
			out = append(out, job.ID)
		}
		return out
	}

	// The item's title, or its set's creator
	page, Err := db.GetDownloadQueuePage(testContext(), "", "STAR", -1, 0)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if got := ids(page.Jobs); !slices.Equal(got, []int64{1, 2}) || page.Total != 2 {
		t.Errorf("star = %v, total %d, want [1 2] and 2", got, page.Total)
	}
	// The sources and all total are still of the whole queue
	if page.AllTotal != 4 || page.Sources[models.SourcePlexRefresh] != 1 {
		t.Errorf("all total = %d, sources = %v, want 4 with Plex refresh", page.AllTotal, page.Sources)
	}

	// The library, with a source
	page, _ = db.GetDownloadQueuePage(testContext(), models.SourcePlexRefresh, "4k", -1, 0)
	if got := ids(page.Jobs); !slices.Equal(got, []int64{3}) || page.Total != 1 {
		t.Errorf("4k from Plex refresh = %v, total %d, want [3] and 1", got, page.Total)
	}

	// % is matched as itself
	page, _ = db.GetDownloadQueuePage(testContext(), "", "0%", -1, 0)
	if got := ids(page.Jobs); !slices.Equal(got, []int64{4}) {
		t.Errorf("0%% = %v, want [4]", got)
	}
}
