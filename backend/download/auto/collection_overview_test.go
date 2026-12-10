package autodownload

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestUpdateSavedCollectionOverview(t *testing.T) {
	saved := []database.SavedCollection{
		{LibraryTitle: "Movies", CollectionTMDB_ID: "726871", CollectionTitle: "Dune Collection", ImageType: "collection_poster", ServerRatingKey: "55"},
		{LibraryTitle: "Movies", CollectionTitle: "Alien Collection", ImageType: "collection_poster", ServerRatingKey: "56"},
	}
	onServer := models.CollectionItem{RatingKey: "55", Title: "Dune Collection", LibraryTitle: "Movies", Summary: "Old"}
	var sentTo, sent string

	previousList, previousByKey := listSavedCollections, findCollectionByKey
	previousOverview, previousSet := getCollectionOverview, setCollectionSummary
	t.Cleanup(func() {
		listSavedCollections, findCollectionByKey = previousList, previousByKey
		getCollectionOverview, setCollectionSummary = previousOverview, previousSet
	})
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)
	listSavedCollections = func(context.Context) ([]database.SavedCollection, logging.LogErrorInfo) {
		return saved, logging.LogErrorInfo{}
	}
	findCollectionByKey = func(_, ratingKey string) (models.CollectionItem, bool) {
		return onServer, ratingKey == onServer.RatingKey
	}
	getCollectionOverview = func(_ context.Context, tmdbID string) (string, logging.LogErrorInfo) {
		if tmdbID != "726871" {
			t.Errorf("overview asked for %q", tmdbID)
		}
		return "The Dune movies.", logging.LogErrorInfo{}
	}
	setCollectionSummary = func(_ context.Context, collection models.CollectionItem, summary string) logging.LogErrorInfo {
		sentTo, sent = collection.RatingKey, summary
		return logging.LogErrorInfo{}
	}
	ctx := context.Background()
	dune := database.SavedCollectionKey{LibraryTitle: "Movies", CollectionTMDB_ID: "726871", CollectionTitle: "Dune Collection"}

	// The collection it was applied to gets the TMDB collection's overview
	if _, err := UpdateSavedCollectionOverview(ctx, dune); err != nil || sentTo != "55" || sent != "The Dune movies." {
		t.Fatalf("err %v, sent %q to %q", err, sent, sentTo)
	}
	if cached, found := cache.CollectionsStore.GetCollectionByRatingKey("55"); !found || cached.Summary != "The Dune movies." {
		t.Errorf("cached = %+v", cached)
	}

	// Already the same, nothing is sent
	onServer.Summary, sentTo = "The Dune movies.", ""
	if _, err := UpdateSavedCollectionOverview(ctx, dune); err != nil || sentTo != "" {
		t.Errorf("err %v, sent to %q", err, sentTo)
	}

	// Without a TMDB collection there's no overview
	alien := database.SavedCollectionKey{LibraryTitle: "Movies", CollectionTitle: "Alien Collection"}
	if _, err := UpdateSavedCollectionOverview(ctx, alien); err == nil || sentTo != "" {
		t.Errorf("err %v, sent to %q", err, sentTo)
	}
}
