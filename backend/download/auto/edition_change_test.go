package autodownload

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestReapplyToNewEdition(t *testing.T) {
	previous := struct {
		get    func(context.Context, models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo)
		latest func(context.Context, string, string, models.MediaItem) (models.PosterSet, logging.LogErrorInfo)
		add    func(context.Context, models.DBSavedItem) logging.LogErrorInfo
	}{getSavedSets, getLatestSet, addToQueue}
	t.Cleanup(func() { getSavedSets, getLatestSet, addToQueue = previous.get, previous.latest, previous.add })

	item := models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "Directors Cut", RatingKey: "200", Type: "movie", Title: "Movie"}
	getSavedSets = func(context.Context, models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		return database.PagedSavedItems{Items: []models.DBSavedItem{{
			MediaItem: models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: "Directors Cut"},
			PosterSets: []models.DBPosterSetDetail{
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "posters", Type: "movie"}}, SelectedTypes: models.SelectedTypes{Poster: true}},
				{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "nothing", Type: "movie"}}},
			},
		}}}, logging.LogErrorInfo{}
	}
	getLatestSet = func(_ context.Context, setID, _ string, _ models.MediaItem) (models.PosterSet, logging.LogErrorInfo) {
		return models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: setID, Type: "movie"}, Images: []models.ImageFile{
			{ID: setID + "-poster", Type: "poster", ItemTMDB_ID: "1"},
			{ID: setID + "-backdrop", Type: "backdrop", ItemTMDB_ID: "1"},
			{ID: setID + "-other", Type: "poster", ItemTMDB_ID: "2"},
		}}, logging.LogErrorInfo{}
	}
	var queued []models.DBSavedItem
	addToQueue = func(_ context.Context, job models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, job)
		return logging.LogErrorInfo{}
	}

	if Err := ReapplyToNewEdition(testContext(), item, ""); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(queued) != 1 {
		t.Fatalf("jobs = %d, want 1", len(queued))
	}
	job := queued[0]
	if job.MediaItem.RatingKey != "200" || job.Source != models.SourceAutoDownload {
		t.Errorf("job = %+v, want the new edition from Auto Download", job.MediaItem)
	}
	// Only the set with a selected type, and only its poster
	if len(job.PosterSets) != 1 || job.PosterSets[0].ID != "posters" {
		t.Fatalf("sets = %+v, want only the set with a selected type", job.PosterSets)
	}
	only := job.PosterSets[0].OnlyImages
	if len(only) != 1 || only[0].ID != "posters-poster" || only[0].ReasonTitle != "Edition Changed" ||
		only[0].Reason != "The movie changed from no edition to the Directors Cut edition" {
		t.Errorf("images = %+v, want the poster with why", only)
	}
	if images := job.PosterSets[0].Images; len(images) != 2 {
		t.Errorf("set images = %d, want the movie's 2", len(images))
	}
}
