package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"context"
	"testing"
	"time"
)

func TestImagesToSave(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	setImages := []models.ImageFile{
		{ID: "poster", Type: "poster", Modified: day(9)},
		{ID: "backdrop", Type: "backdrop", Modified: day(9)},
		{ID: "e1", Type: "titlecard", Modified: day(9)},
		{ID: "logo", Type: "logo", Modified: day(9)},
	}
	results := []mediaserver.ImageResult{
		{Image: setImages[0]},
		{Image: setImages[1], Err: logging.LogErrorInfo{Message: "failed"}},
		{Image: setImages[2], Err: logging.LogErrorInfo{Message: "failed"}},
	}
	previous := map[string]models.ImageFile{
		"backdrop|backdrop": {ID: "backdrop", Type: "backdrop", Modified: day(1)},
	}

	saved := map[string]time.Time{}
	for _, image := range imagesToSave(setImages, results, previous) {
		saved[image.ID] = image.Modified
	}
	// The poster downloaded, so it's saved with its new date
	if !saved["poster"].Equal(day(9)) {
		t.Errorf("poster saved with %v, want the new date", saved["poster"])
	}
	// The backdrop failed, so it keeps what was saved before
	if !saved["backdrop"].Equal(day(1)) {
		t.Errorf("backdrop saved with %v, want the date saved before", saved["backdrop"])
	}
	// The title card failed and wasn't saved before, so it isn't saved
	if _, ok := saved["e1"]; ok {
		t.Error("the failed new title card shouldn't be saved")
	}
	// Images the job didn't download are saved as they are
	if !saved["logo"].Equal(day(9)) {
		t.Errorf("logo saved with %v, want it saved as it is", saved["logo"])
	}
}

func TestSavedBeforeJob(t *testing.T) {
	oldGet := getSavedSets
	t.Cleanup(func() { getSavedSets = oldGet })
	downloaded := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	getSavedSets = func(_ context.Context, _ models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		return database.PagedSavedItems{Items: []models.DBSavedItem{
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "4K"}, PosterSets: []models.DBPosterSetDetail{
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "a"}, Images: []models.ImageFile{{ID: "other-edition", Type: "poster"}}}},
			}},
			{MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Title: "Saved"}, PosterSets: []models.DBPosterSetDetail{
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "a"}, Images: []models.ImageFile{{ID: "p", Type: "poster"}}}, LastDownloaded: downloaded},
			}},
		}}, logging.LogErrorInfo{}
	}

	before := savedBeforeJob(context.Background(), models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies"})
	if _, ok := before.images["a"]["poster|p"]; !ok || len(before.images["a"]) != 1 {
		t.Errorf("saved images = %+v, want only the item's own edition", before.images)
	}
	if !before.dates["a"].Equal(downloaded) {
		t.Errorf("saved date = %v, want %v", before.dates["a"], downloaded)
	}
	if before.item == nil || before.item.Title != "Saved" {
		t.Errorf("saved item = %+v, want the item's own edition", before.item)
	}
}

func TestSetDownloadDate(t *testing.T) {
	saved := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	// None of the set's images downloaded, so it keeps its saved date
	if got := setDownloadDate(false, saved); !got.Equal(saved) {
		t.Errorf("date = %v, want the saved date", got)
	}
	// An image downloaded, so the set was downloaded now
	if got := setDownloadDate(true, saved); time.Since(got) > time.Minute {
		t.Errorf("date = %v, want now", got)
	}
	// A new set is saved with now, even when nothing downloaded
	if got := setDownloadDate(false, time.Time{}); time.Since(got) > time.Minute {
		t.Errorf("date = %v, want now", got)
	}
}

func TestKeepChangesForFailedImages(t *testing.T) {
	n := func(i int) *int { return &i }
	file := func(path string) models.MediaItemFile { return models.MediaItemFile{Path: path} }
	episode := func(s, e int, path string) models.MediaItemEpisode {
		return models.MediaItemEpisode{SeasonNumber: s, EpisodeNumber: e, File: file(path)}
	}

	t.Run("movie", func(t *testing.T) {
		saved := models.MediaItem{Movie: &models.MediaItemMovie{File: file("old.mkv")}}
		item := models.MediaItem{RatingKey: "new", Movie: &models.MediaItemMovie{File: file("new.mkv")}}
		got := keepChangesForFailedImages(item, &saved, []models.ImageFile{{Type: "poster"}})
		if got.Movie.File.Path != "old.mkv" {
			t.Errorf("file = %q, want the saved file", got.Movie.File.Path)
		}
		if got.RatingKey != "new" {
			t.Errorf("rating key = %q, want the new one", got.RatingKey)
		}
		if item.Movie.File.Path != "new.mkv" {
			t.Error("the item passed in shouldn't change")
		}
	})

	t.Run("nothing failed", func(t *testing.T) {
		saved := models.MediaItem{Movie: &models.MediaItemMovie{File: file("old.mkv")}}
		item := models.MediaItem{Movie: &models.MediaItemMovie{File: file("new.mkv")}}
		if got := keepChangesForFailedImages(item, &saved, nil); got.Movie.File.Path != "new.mkv" {
			t.Errorf("file = %q, want the new file", got.Movie.File.Path)
		}
	})

	t.Run("item not saved yet", func(t *testing.T) {
		item := models.MediaItem{Movie: &models.MediaItemMovie{File: file("new.mkv")}}
		if got := keepChangesForFailedImages(item, nil, []models.ImageFile{{Type: "poster"}}); got.Movie.File.Path != "new.mkv" {
			t.Errorf("file = %q, want the new file", got.Movie.File.Path)
		}
	})

	t.Run("show", func(t *testing.T) {
		saved := models.MediaItem{Series: &models.MediaItemSeries{Location: "/old", Seasons: []models.MediaItemSeason{
			{SeasonNumber: 1, Episodes: []models.MediaItemEpisode{episode(1, 1, "old-e1.mkv"), episode(1, 2, "old-e2.mkv")}},
		}}}
		item := models.MediaItem{Series: &models.MediaItemSeries{Location: "/new", Seasons: []models.MediaItemSeason{
			{SeasonNumber: 1, Episodes: []models.MediaItemEpisode{episode(1, 1, "new-e1.mkv"), episode(1, 2, "new-e2.mkv"), episode(1, 3, "e3.mkv")}},
			{SeasonNumber: 2, Episodes: []models.MediaItemEpisode{episode(2, 1, "s2e1.mkv")}},
		}}}
		failed := []models.ImageFile{
			{Type: "backdrop"},
			{Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(1)},
			{Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(3)},
			{Type: "season_poster", SeasonNumber: n(2)},
		}
		got := keepChangesForFailedImages(item, &saved, failed)

		if got.Series.Location != "/old" {
			t.Errorf("location = %q, want the saved location", got.Series.Location)
		}
		if len(got.Series.Seasons) != 1 {
			t.Fatalf("seasons = %+v, want the new season left out", got.Series.Seasons)
		}
		episodes := got.Series.Seasons[0].Episodes
		if len(episodes) != 2 {
			t.Fatalf("episodes = %+v, want the new episode left out", episodes)
		}
		// The failed title card keeps the saved file, the one that downloaded has the new file
		if episodes[0].File.Path != "old-e1.mkv" || episodes[1].File.Path != "new-e2.mkv" {
			t.Errorf("episode files = %q, %q, want old-e1.mkv, new-e2.mkv", episodes[0].File.Path, episodes[1].File.Path)
		}
		if len(item.Series.Seasons) != 2 || len(item.Series.Seasons[0].Episodes) != 3 {
			t.Error("the item passed in shouldn't change")
		}
	})
}

func TestAppliedItemPoster(t *testing.T) {
	item := models.MediaItem{TMDB_ID: "10", Type: "show"}
	tests := []struct {
		name       string
		downloaded []models.ImageFile
		want       bool
	}{
		{"titlecards only", []models.ImageFile{{Type: "titlecard", ItemTMDB_ID: "10"}}, false},
		{"nothing downloaded", nil, false},
		{"backdrop and season poster", []models.ImageFile{{Type: "backdrop"}, {Type: "season_poster", ItemTMDB_ID: "10"}}, false},
		{"the item's poster", []models.ImageFile{{Type: "titlecard"}, {Type: "poster", ItemTMDB_ID: "10"}}, true},
		{"another movie's poster in a collection set", []models.ImageFile{{Type: "poster", ItemTMDB_ID: "11"}}, false},
	}
	for _, tt := range tests {
		if got := appliedItemPoster(item, tt.downloaded); got != tt.want {
			t.Errorf("%s: appliedItemPoster = %v, want %v", tt.name, got, tt.want)
		}
	}
}
