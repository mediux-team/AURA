package downloadwindow

import (
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func movie(tmdbID string) models.DBSavedItem {
	return models.DBSavedItem{
		MediaItem: models.MediaItem{TMDB_ID: tmdbID, Title: "Movie " + tmdbID, LibraryTitle: "Movies", RatingKey: "key-" + tmdbID, Type: "movie"},
		PosterSets: []models.DBPosterSetDetail{{
			PosterSet:     models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set-" + tmdbID, Type: "movie", Creator: "creator"}},
			SelectedTypes: models.SelectedTypes{Poster: true},
		}},
	}
}

func TestSubmitQueuesAndSavesEachEntry(t *testing.T) {
	previousQueue, previousDetails, previousUpsert, previousFill := addToQueue, getMediaItemDetails, upsertSavedItem, fillCollection
	t.Cleanup(func() {
		addToQueue, getMediaItemDetails, upsertSavedItem, fillCollection = previousQueue, previousDetails, previousUpsert, previousFill
	})
	filled := []string{}
	fillCollection = func(_ context.Context, movieTMDBID string, collection models.CollectionItem) (int, logging.LogErrorInfo) {
		filled = append(filled, movieTMDBID+"|"+collection.RatingKey)
		return 1, logging.LogErrorInfo{}
	}
	queued := []models.DBSavedItem{}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) (int64, logging.LogErrorInfo) {
		queued = append(queued, item)
		return int64(len(queued)), logging.LogErrorInfo{}
	}
	getMediaItemDetails = func(ctx context.Context, item *models.MediaItem) (bool, logging.LogErrorInfo) {
		if item.TMDB_ID == "404" {
			return false, logging.LogErrorInfo{}
		}
		item.Year = 2001 // The latest details
		return true, logging.LogErrorInfo{}
	}
	saved := []models.DBSavedItem{}
	upsertSavedItem = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		saved = append(saved, item)
		return logging.LogErrorInfo{}
	}

	invalid := movie("3")
	invalid.MediaItem.RatingKey = ""
	collection := &models.DBSavedItem{MediaItem: models.MediaItem{TMDB_ID: "1"}, CollectionImages: &models.QueuedCollectionImages{Collection: models.CollectionItem{RatingKey: "c", LibraryTitle: "Movies"}, Images: []models.ImageFile{{ID: "cp", Type: "collection_poster"}}}}
	response := Submit(context.Background(), SubmitRequest{
		Entries: []SubmitEntry{
			{Item: movie("1")},
			{Item: movie("2"), AddToDBOnly: true},
			{Item: invalid},
			{Item: movie("404"), AddToDBOnly: true},
		},
		AutoAddNewCollectionItems: true,
		CollectionImages:          collection,
	})

	results := response.Results
	if len(results) != 4 {
		t.Fatalf("results = %+v", results)
	}
	// Queued with the window as its source, the set adds new collection items
	if results[0].JobID != 1 || results[0].Error != "" || queued[0].Source != models.SourceDownloadWindow || !queued[0].PosterSets[0].AutoAddNewCollectionItems {
		t.Errorf("queued = %+v, %+v", results[0], queued[0])
	}
	// Saved without downloading, with the item's latest details
	if results[1].SavedItem == nil || results[1].JobID != 0 || len(saved) != 1 || saved[0].MediaItem.Year != 2001 {
		t.Errorf("saved = %+v, %+v", results[1], saved)
	}
	if results[2].Error == "" || results[3].Error == "" {
		t.Errorf("invalid = %+v, not found = %+v", results[2], results[3])
	}
	// The collection images get their own job
	if response.Collection == nil || response.Collection.JobID != 2 || queued[1].Source != models.SourceDownloadWindow {
		t.Errorf("collection = %+v", response.Collection)
	}
	// The collection gets the movies it's missing
	if len(filled) != 1 || filled[0] != "1|c" {
		t.Errorf("filled = %v, want the movie's collection", filled)
	}
}

func TestSubmitCreatesTheCollectionFirst(t *testing.T) {
	previousQueue, previousCreate, previousFill := addToQueue, createCollection, fillCollection
	t.Cleanup(func() { addToQueue, createCollection, fillCollection = previousQueue, previousCreate, previousFill })
	fillCollection = func(context.Context, string, models.CollectionItem) (int, logging.LogErrorInfo) {
		t.Error("a created collection already has the movies")
		return 0, logging.LogErrorInfo{}
	}
	queued := []models.DBSavedItem{}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) (int64, logging.LogErrorInfo) {
		queued = append(queued, item)
		return int64(len(queued)), logging.LogErrorInfo{}
	}
	var asked []string
	createCollection = func(ctx context.Context, movieTMDBID, libraryTitle, title string) (models.CollectionItem, bool, logging.LogErrorInfo) {
		asked = []string{movieTMDBID, libraryTitle, title}
		if movieTMDBID == "404" {
			return models.CollectionItem{}, false, logging.LogErrorInfo{Message: "The movie isn't in a TMDB collection"}
		}
		return models.CollectionItem{RatingKey: "new", Title: title, LibraryTitle: libraryTitle, MediaItems: []models.MediaItem{{TMDB_ID: "10"}}}, true, logging.LogErrorInfo{}
	}
	images := func() *models.DBSavedItem {
		return &models.DBSavedItem{CollectionImages: &models.QueuedCollectionImages{Images: []models.ImageFile{{ID: "cp", Type: "collection_poster"}}}}
	}

	// The collection images go to the new collection
	response := Submit(context.Background(), SubmitRequest{CollectionImages: images(),
		CreateCollection: &CreateCollection{MovieTMDBID: "10", LibraryTitle: "Movies", Title: "The Collection"}})
	if len(asked) != 3 || asked[0] != "10" || asked[2] != "The Collection" {
		t.Errorf("asked to create %v", asked)
	}
	if !response.CollectionCreated || response.CreatedCollection == nil || response.CreatedCollection.RatingKey != "new" || response.CreatedCollection.MediaItems != nil {
		t.Errorf("created = %v %+v", response.CollectionCreated, response.CreatedCollection)
	}
	if response.Collection == nil || response.Collection.JobID != 1 || queued[0].CollectionImages.Collection.RatingKey != "new" {
		t.Fatalf("collection job = %+v, %+v", response.Collection, queued)
	}

	// Without a collection, the images aren't queued and the error is returned
	response = Submit(context.Background(), SubmitRequest{CollectionImages: images(),
		CreateCollection: &CreateCollection{MovieTMDBID: "404", LibraryTitle: "Movies", Title: "None"}})
	if response.Collection == nil || response.Collection.Error == "" || len(queued) != 1 || response.CreatedCollection != nil {
		t.Errorf("failed create = %+v, queued %d", response.Collection, len(queued))
	}
}
