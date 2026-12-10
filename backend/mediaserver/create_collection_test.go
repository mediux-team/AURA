package mediaserver

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestCreateCollectionForMovie(t *testing.T) {
	previousCollection, previousCreate, previousAdd, previousMembers, previousCreated := movieCollection, createMovieCollection, addToMovieCollection, loadCollectionMembers, getCreatedCollection
	previousOverview := collectionOverview
	t.Cleanup(func() {
		collectionOverview = previousOverview
		movieCollection, createMovieCollection, addToMovieCollection, loadCollectionMembers, getCreatedCollection = previousCollection, previousCreate, previousAdd, previousMembers, previousCreated
	})
	// aura has created collection 900 once it's created
	recorded := false
	getCreatedCollection = func(ctx context.Context, serverID, libraryTitle, tmdbID string) (database.CreatedCollection, bool, logging.LogErrorInfo) {
		return database.CreatedCollection{RatingKey: "900", Title: "The Lord of the Rings Collection"}, recorded, logging.LogErrorInfo{}
	}
	// The media server has only Fellowship in it
	loadCollectionMembers = func(ctx context.Context, collection *models.CollectionItem) logging.LogErrorInfo {
		collection.MediaItems = []models.MediaItem{{TMDB_ID: "120"}}
		return logging.LogErrorInfo{}
	}
	var addedMissing []models.MediaItem
	var addedAfter int
	addToMovieCollection = func(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) logging.LogErrorInfo {
		addedMissing, addedAfter = items, collection.ChildCount
		return logging.LogErrorInfo{}
	}
	t.Cleanup(cache.LibraryStore.ClearAllSections)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)

	movieCollection = func(ctx context.Context, movieTMDBID string) (string, []string, logging.LogErrorInfo) {
		if movieTMDBID == "99" {
			return "", nil, logging.LogErrorInfo{}
		}
		return "119", []string{"120", "121", "122"}, logging.LogErrorInfo{}
	}
	collectionOverview = func(ctx context.Context, collectionTMDBID string) (string, logging.LogErrorInfo) {
		return "Overview of " + collectionTMDBID, logging.LogErrorInfo{}
	}
	var createdWith []models.MediaItem
	var createdOverview string
	createMovieCollection = func(ctx context.Context, library models.LibrarySection, title, tmdbID, overview string, items []models.MediaItem) (models.CollectionItem, logging.LogErrorInfo) {
		createdWith, createdOverview, recorded = items, overview, true
		collection := models.CollectionItem{RatingKey: "900", Title: title, TMDB_ID: tmdbID, LibraryTitle: library.Title, MediaItems: items}
		cache.CollectionsStore.UpsertCollection(&collection)
		return collection, logging.LogErrorInfo{}
	}
	section := &models.LibrarySection{MediaItems: []models.MediaItem{
		{TMDB_ID: "120", LibraryTitle: "Movies", RatingKey: "r120"},
		{TMDB_ID: "122", LibraryTitle: "Movies", RatingKey: "r122"},
	}}
	section.ID, section.Title, section.Type = "2", "Movies", "movie"
	cache.LibraryStore.UpdateSection(section)
	ctx := context.Background()

	if _, _, Err := CreateCollectionForMovie(ctx, "99", "Movies", "None"); Err.Message == "" {
		t.Error("a movie in no TMDB collection should fail")
	}

	// Created with the library's movies from the collection
	collection, created, Err := CreateCollectionForMovie(ctx, "120", "Movies", "The Lord of the Rings Collection")
	if Err.Message != "" || !created || collection.RatingKey != "900" || len(createdWith) != 2 || createdWith[1].RatingKey != "r122" {
		t.Fatalf("created = %v %+v %q, with %+v", created, collection, Err.Message, createdWith)
	}
	// The TMDB collection's overview is its description
	if createdOverview != "Overview of 119" {
		t.Errorf("created with overview %q", createdOverview)
	}

	// Asked again, the collection is there and isn't created twice. As aura created it, the movie it's missing is added.
	createdWith = nil
	collection, created, Err = CreateCollectionForMovie(ctx, "122", "Movies", "The Lord of the Rings Collection")
	if Err.Message != "" || created || collection.RatingKey != "900" || createdWith != nil {
		t.Errorf("second = %v %+v %q", created, collection, Err.Message)
	}
	if len(addedMissing) != 1 || addedMissing[0].RatingKey != "r122" || addedAfter != 1 {
		t.Errorf("added missing %+v after %d", addedMissing, addedAfter)
	}

	// The collection aura created was deleted on the media server, so it's forgotten and a new one is created
	forgotten := ""
	previousForget := forgetCreatedCollection
	t.Cleanup(func() { forgetCreatedCollection = previousForget })
	forgetCreatedCollection = func(ctx context.Context, serverID, ratingKey string) logging.LogErrorInfo {
		forgotten, recorded = ratingKey, false
		return logging.LogErrorInfo{}
	}
	loadCollectionMembers = func(ctx context.Context, collection *models.CollectionItem) logging.LogErrorInfo {
		return logging.LogErrorInfo{Message: "Silo Server returned a 404 status code", Detail: map[string]any{"status_code": 404}}
	}
	createdWith = nil
	collection, created, Err = CreateCollectionForMovie(ctx, "120", "Movies", "The Lord of the Rings Collection")
	if Err.Message != "" || !created || forgotten != "900" || len(createdWith) != 2 {
		t.Errorf("after deleting = %v %+v %q, forgot %q", created, collection, Err.Message, forgotten)
	}

	// When the media server can't be reached, nothing is created
	loadCollectionMembers = func(ctx context.Context, collection *models.CollectionItem) logging.LogErrorInfo {
		return logging.LogErrorInfo{Message: "connection refused"}
	}
	createdWith, forgotten = nil, ""
	if _, created, Err := CreateCollectionForMovie(ctx, "120", "Movies", "The Lord of the Rings Collection"); Err.Message == "" || created || createdWith != nil || forgotten != "" {
		t.Errorf("unreachable = %v %q, forgot %q", created, Err.Message, forgotten)
	}

	// A collection with the same title is used too, and it isn't changed as aura didn't create it
	addedMissing, recorded = nil, false
	cache.CollectionsStore.SetAllCollections([]models.CollectionItem{{RatingKey: "mine", Title: "the lord of the rings collection", LibraryTitle: "Movies"}})
	collection, created, _ = CreateCollectionForMovie(ctx, "120", "Movies", "The Lord of the Rings Collection")
	if created || collection.RatingKey != "mine" || addedMissing != nil {
		t.Errorf("same title = %v %+v, added %+v", created, collection, addedMissing)
	}
}
