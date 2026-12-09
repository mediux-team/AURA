package autodownload

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"testing"
	"time"
)

func TestCheckSavedCollections(t *testing.T) {
	day := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	saved := []database.SavedCollection{
		{LibraryTitle: "Movies", CollectionTitle: "Dune Collection", ImageType: "collection_poster", SetID: "1", ImageID: "p1", AutoDownload: true, LastDownloaded: day, ServerRatingKey: "55"},
		{LibraryTitle: "Movies", CollectionTitle: "Dune Collection", ImageType: "collection_backdrop", SetID: "1", ImageID: "b1", AutoDownload: true, LastDownloaded: day, ServerRatingKey: "55"},
		{LibraryTitle: "Movies", CollectionTitle: "Alien Collection", ImageType: "collection_poster", SetID: "2", ImageID: "a1", AutoDownload: false, LastDownloaded: day},
	}
	sets := map[string]mediux.CollectionSet{
		// The poster changed after it was downloaded, the backdrop didn't
		"1": {Set: models.BaseSetInfo{ID: "1", Title: "Dune Collection Set", Creator: "willtong93"}, CollectionID: "726871", MovieIDs: []string{"438631", "693134"},
			Images: []models.ImageFile{{ID: "p1", Type: "collection_poster", Modified: day.Add(time.Hour)}, {ID: "b1", Type: "collection_backdrop", Modified: day.Add(-time.Hour)}}},
	}
	match := cache.CollectionMatch{Collection: models.CollectionItem{RatingKey: "55", Title: "Dune Collection", LibraryTitle: "Movies"}, Overlap: 2}
	queued := []models.DBSavedItem{}
	matched := []string{}
	skipped := 0

	previous := struct {
		list   func(context.Context) ([]database.SavedCollection, logging.LogErrorInfo)
		set    func(context.Context, string, string, string, string) logging.LogErrorInfo
		get    func(context.Context, string) (mediux.CollectionSet, logging.LogErrorInfo)
		movies func(context.Context, string) ([]string, logging.LogErrorInfo)
		find   func(string, string, []string) (cache.CollectionMatch, bool)
		byKey  func(string, string) (models.CollectionItem, bool)
		skip   func(context.Context, *savedCollection, collectionUpdate, string)
		add    func(context.Context, models.DBSavedItem) logging.LogErrorInfo
	}{listSavedCollections, setSavedCollection, getCollectionSet, getCollectionMovieIDs, findSavedCollection, findCollectionByKey, sendSkippedCollection, addToQueue}
	t.Cleanup(func() {
		listSavedCollections, setSavedCollection, getCollectionSet, getCollectionMovieIDs = previous.list, previous.set, previous.get, previous.movies
		findSavedCollection, findCollectionByKey, sendSkippedCollection, addToQueue = previous.find, previous.byKey, previous.skip, previous.add
	})
	listSavedCollections = func(context.Context) ([]database.SavedCollection, logging.LogErrorInfo) {
		return saved, logging.LogErrorInfo{}
	}
	setSavedCollection = func(_ context.Context, _, _, tmdbID, ratingKey string) logging.LogErrorInfo {
		matched = append(matched, tmdbID+"|"+ratingKey)
		return logging.LogErrorInfo{}
	}
	getCollectionSet = func(_ context.Context, id string) (mediux.CollectionSet, logging.LogErrorInfo) {
		return sets[id], logging.LogErrorInfo{}
	}
	getCollectionMovieIDs = func(context.Context, string) ([]string, logging.LogErrorInfo) {
		return []string{"438631", "693134"}, logging.LogErrorInfo{}
	}
	findSavedCollection = func(string, string, []string) (cache.CollectionMatch, bool) { return match, true }
	picked := map[string]models.CollectionItem{}
	findCollectionByKey = func(_, ratingKey string) (models.CollectionItem, bool) {
		collection, found := picked[ratingKey]
		return collection, found
	}
	sendSkippedCollection = func(context.Context, *savedCollection, collectionUpdate, string) { skipped++ }
	addToQueue = func(_ context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}

	// Only the changed poster is queued, to the same collection, and Alien has Auto Download off
	if n := CheckSavedCollections(testContext(), nil, models.SourceAutoDownload); n != 1 || len(queued) != 1 {
		t.Fatalf("queued %d jobs, want 1", n)
	}
	images := queued[0].CollectionImages
	if len(images.Images) != 1 || images.Images[0].ID != "p1" || images.CollectionID != "726871" || images.Collection.RatingKey != "55" ||
		images.OnlyImages[0].ReasonTitle != "Image Updated" || queued[0].Source != models.SourceAutoDownload {
		t.Errorf("queued = %+v", images)
	}
	if len(matched) != 1 || matched[0] != "726871|55" {
		t.Errorf("matched = %v, want the TMDB ID and the collection saved", matched)
	}

	// Only the sets that changed on MediUX
	queued = nil
	if n := CheckSavedCollections(testContext(), map[string]bool{"9": true}, models.SourceUpdatedSets); n != 0 {
		t.Errorf("queued %d for another set, want 0", n)
	}

	// A recreated collection with the same movies gets the images, one with other movies is skipped and told about
	match.Collection.RatingKey = "77"
	if n := CheckSavedCollections(testContext(), nil, models.SourceAutoDownload); n != 1 {
		t.Errorf("recreated collection: queued %d, want 1", n)
	}
	match.Overlap, match.Others = 1, 5
	queued = nil
	if n := CheckSavedCollections(testContext(), nil, models.SourceAutoDownload); n != 0 || skipped != 1 {
		t.Errorf("different collection: queued %d, skipped %d, want 0 and 1", n, skipped)
	}

	// The collection the images were applied to, like a box set picked in the Download Modal, is kept while the library has it
	picked["55"] = models.CollectionItem{RatingKey: "55", Title: "Sci-Fi Box Set", LibraryTitle: "Movies"}
	queued, matched = nil, nil
	if n := CheckSavedCollections(testContext(), nil, models.SourceAutoDownload); n != 1 || queued[0].CollectionImages.Collection.Title != "Sci-Fi Box Set" {
		t.Errorf("picked collection: queued %+v, want the Sci-Fi Box Set", queued)
	}
	if len(matched) != 1 || matched[0] != "726871|55" {
		t.Errorf("matched = %v, want the picked collection kept", matched)
	}

	// Redownload queues every saved image, with the reason Redownload
	dune := database.SavedCollectionKey{LibraryTitle: "Movies", CollectionTitle: "Dune Collection"}
	queued = nil
	if n, err := RedownloadSavedCollection(testContext(), dune); err != nil || n != 1 || len(queued[0].CollectionImages.Images) != 2 ||
		queued[0].CollectionImages.OnlyImages[0].ReasonTitle != "Redownload" || queued[0].Source != models.SourceBulkRedownload {
		t.Errorf("redownload: queued %d, err %v, jobs %+v", n, err, queued)
	}

	// Recheck works with Auto Download off, and says when a collection isn't saved
	saved[0].AutoDownload, saved[1].AutoDownload = false, false
	queued = nil
	if n, err := RecheckSavedCollection(testContext(), dune); err != nil || n != 1 || len(queued[0].CollectionImages.Images) != 1 {
		t.Errorf("recheck with Auto Download off: queued %d, err %v", n, err)
	}
	if _, err := RecheckSavedCollection(testContext(), database.SavedCollectionKey{LibraryTitle: "Movies", CollectionTitle: "Missing"}); err == nil {
		t.Error("recheck of a collection that isn't saved: no error")
	}
}

func TestUpgradePicks(t *testing.T) {
	order := models.FavoriteOrder{Main: []string{"top", "middle", "low"}}
	group := &savedCollection{images: []database.SavedCollection{
		{ImageType: "collection_poster", SetID: "1", SetCreator: "middle"},
		{ImageType: "collection_backdrop", SetID: "2", SetCreator: "top"},
	}}
	picks := []CollectionImagesPick{
		// A higher ranked creator for the poster, but not the backdrop
		{Set: models.BaseSetInfo{ID: "9", Creator: "top"}, Images: []models.ImageFile{{Type: "collection_poster"}, {Type: "collection_backdrop"}}},
		// The saved set itself
		{Set: models.BaseSetInfo{ID: "2", Creator: "top"}, Images: []models.ImageFile{{Type: "collection_backdrop"}}},
	}
	got := upgradePicks(group, picks, order)
	if len(got) != 1 || got[0].Set.ID != "9" || len(got[0].Images) != 1 || got[0].Images[0].Type != "collection_poster" {
		t.Errorf("upgrades = %+v, want only set 9's poster", got)
	}

	// Nothing ranks higher
	group.images[0].SetCreator = "top"
	if got := upgradePicks(group, picks, order); len(got) != 0 {
		t.Errorf("upgrades = %+v, want none", got)
	}
}
