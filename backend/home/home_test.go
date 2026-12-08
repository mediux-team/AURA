package home

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"sync"
	"testing"
	"time"
)

func testLibrary(t *testing.T) {
	t.Helper()
	previous := cache.LibraryStore
	t.Cleanup(func() { cache.LibraryStore = previous })
	cache.LibraryStore = cache.Cache_NewLibraryCache()
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
		MediaItems: []models.MediaItem{
			{RatingKey: "1", TMDB_ID: "603", Type: "movie", Title: "The Matrix", LibraryTitle: "Movies"},
			{RatingKey: "2", TMDB_ID: "604", Type: "movie", Title: "The Matrix Reloaded", LibraryTitle: "Movies",
				DBSavedSets: []models.DBSavedSet{{ID: "saved"}}},
			{RatingKey: "3", TMDB_ID: "605", Type: "movie", Title: "Amélie", LibraryTitle: "Movies", IgnoredInDB: true, IgnoredMode: "always"},
		},
	})
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies 4K", Type: "movie"},
		MediaItems: []models.MediaItem{
			{RatingKey: "11", TMDB_ID: "603", Type: "movie", Title: "The Matrix", LibraryTitle: "Movies 4K"},
		},
	})
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{RatingKey: "10", TMDB_ID: "1396", Type: "show", Title: "Breaking Bad", LibraryTitle: "Series"},
		},
	})
}

func testFeed(t *testing.T, now time.Time, sets []mediux.ChangedSet) {
	t.Helper()
	t.Cleanup(func() {
		feedCache.sets, feedCache.hidden, feedCache.collections = nil, nil, nil
		feedCache.readAt, feedCache.refreshing = time.Time{}, false
	})
	feedCache.sets, feedCache.readAt = sets, now
}

func TestNewSets(t *testing.T) {
	testLibrary(t)
	previousFavorites := config.Current.UserPreferences.FavoriteCreators
	t.Cleanup(func() { config.Current.UserPreferences.FavoriteCreators = previousFavorites })
	config.Current.UserPreferences.FavoriteCreators = []string{"willtong93"}

	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	testFeed(t, now, []mediux.ChangedSet{
		{ID: "a", Type: "movie", ItemTMDB_ID: "603", Creator: "someone", CreatedAt: now.AddDate(0, -2, 0), UpdatedAt: now.Add(-time.Hour)},
		{ID: "b", Type: "show", ItemTMDB_ID: "1396", Creator: "WillTong93", CreatedAt: now.AddDate(0, 0, -1), UpdatedAt: now.Add(-48 * time.Hour)},
		{ID: "saved", Type: "movie", ItemTMDB_ID: "604", Creator: "someone", UpdatedAt: now},     // Already saved for the item
		{ID: "ignored", Type: "movie", ItemTMDB_ID: "605", Creator: "someone", UpdatedAt: now},   // The item is always ignored
		{ID: "missing", Type: "movie", ItemTMDB_ID: "999", Creator: "someone", UpdatedAt: now},   // Not on the media server
		{ID: "wrong-type", Type: "show", ItemTMDB_ID: "603", Creator: "someone", UpdatedAt: now}, // A show with a movie's TMDB ID
		{ID: "hidden", Type: "movie", ItemTMDB_ID: "603", Creator: "HiddenOne", UpdatedAt: now},  // By a creator you hide
		{ID: "collection", Type: "collection", ItemTMDB_ID: "2344", Creator: "someone", UpdatedAt: now.Add(-30 * time.Minute)},
		{ID: "saved", Type: "collection", ItemTMDB_ID: "2344", Creator: "someone", UpdatedAt: now},  // Already saved for its only movie
		{ID: "unread", Type: "collection", ItemTMDB_ID: "2344", Creator: "someone", UpdatedAt: now}, // MediUX couldn't read it
		{ID: "hidden-collection", Type: "collection", ItemTMDB_ID: "2344", Creator: "HiddenOne", UpdatedAt: now},
	})
	previousCreators := getFollowedAndHidden
	t.Cleanup(func() { getFollowedAndHidden = previousCreators })
	getFollowedAndHidden = func(context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return []models.MediuxCreatorInfo{{Username: "hiddenone", Hide: true}, {Username: "someone", Follow: true}}, logging.LogErrorInfo{}
	}
	feedCache.hidden = hiddenCreators(context.Background())

	// The collection set has images for a movie not on the media server, an always ignored one, then The Matrix
	collectionReads := []string{}
	previousCollectionSet := getCollectionSet
	t.Cleanup(func() { getCollectionSet = previousCollectionSet })
	var readsMu sync.Mutex
	getCollectionSet = func(_ context.Context, setID string) ([]string, *models.ImageFile, logging.LogErrorInfo) {
		// Read from several goroutines at once
		readsMu.Lock()
		collectionReads = append(collectionReads, setID)
		readsMu.Unlock()
		switch setID {
		case "collection":
			return []string{"999", "605", "603"}, &models.ImageFile{ID: "collection-cover"}, logging.LogErrorInfo{}
		case "saved":
			return []string{"604"}, nil, logging.LogErrorInfo{}
		}
		return nil, nil, logging.LogErrorInfo{Message: "MediUX returned 500"}
	}
	feedCache.collections = readCollectionSets(context.Background(), feedCache.sets, feedCache.hidden)
	if len(collectionReads) != 3 {
		t.Errorf("read collection sets %v, want collection, saved and unread", collectionReads)
	}
	// Only changed collection sets are read again
	collectionReads = nil
	readCollectionSets(context.Background(), feedCache.sets, feedCache.hidden)
	if len(collectionReads) != 1 || collectionReads[0] != "unread" {
		t.Errorf("read collection sets %v again, want only unread", collectionReads)
	}

	// Set a's cover is kept, b's can't be read
	t.Cleanup(func() { coverCache.covers = nil })
	coverCache.covers = map[string]*models.ImageFile{"a|" + now.Add(-time.Hour).String(): {ID: "cover"}}
	testCovers(t)

	result := newSets(context.Background(), now, NewSetsQuery{})
	if result.Error != "" {
		t.Fatalf("unexpected error %q", result.Error)
	}
	if len(result.Sets) != 3 {
		t.Fatalf("got %d sets, want 3: %+v", len(result.Sets), result.Sets)
	}
	// The favorite creator's set comes first, even though it's older
	first, collection, second := result.Sets[0], result.Sets[1], result.Sets[2]
	if first.SetID != "b" || first.FavoriteRank != 1 || !first.New || first.Item.RatingKey != "10" {
		t.Errorf("first set = %+v", first)
	}
	// One card for the set, though two libraries have the item
	if second.SetID != "a" || second.FavoriteRank != 0 || second.New {
		t.Errorf("second set = %+v", second)
	}
	if first.Image != nil || second.Image == nil || second.Image.ID != "cover" {
		t.Errorf("covers = %+v, %+v", first.Image, second.Image)
	}
	// The collection set is shown for The Matrix, with its own cover
	if collection.SetID != "collection" || collection.SetType != "collection" || collection.Item.RatingKey != "1" ||
		collection.Image == nil || collection.Image.ID != "collection-cover" {
		t.Errorf("collection set = %+v", collection)
	}

	// Newest first leaves the favorite creator's set where its date puts it
	newest := newSets(context.Background(), now, NewSetsQuery{NewestFirst: true})
	if len(newest.Sets) != 3 || newest.Sets[0].SetID == "b" {
		t.Errorf("newest first = %+v", newest.Sets)
	}
	for i := 1; i < len(newest.Sets); i++ {
		if newest.Sets[i].UpdatedAt.After(newest.Sets[i-1].UpdatedAt) {
			t.Errorf("set %s is newer than the one before it", newest.Sets[i].SetID)
		}
	}
}

// testCovers reads every cover but b's from a stand-in for MediUX
func testCovers(t *testing.T) {
	t.Helper()
	previous := getSetCover
	t.Cleanup(func() { getSetCover = previous })
	getSetCover = func(_ context.Context, _ string, setID string) (*models.ImageFile, logging.LogErrorInfo) {
		if setID == "b" {
			return nil, logging.LogErrorInfo{Message: "MediUX returned 500"}
		}
		return &models.ImageFile{ID: setID + "-cover"}, logging.LogErrorInfo{}
	}
}

func TestNewSetsEverything(t *testing.T) {
	testLibrary(t)
	testCovers(t)
	t.Cleanup(func() { coverCache.covers = nil })
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	testFeed(t, now, []mediux.ChangedSet{
		{ID: "a", Type: "movie", ItemTMDB_ID: "603", Creator: "someone", UpdatedAt: now.Add(-time.Hour)},
		{ID: "saved", Type: "movie", ItemTMDB_ID: "604", Creator: "someone", UpdatedAt: now.Add(-2 * time.Hour)},
		{ID: "ignored", Type: "movie", ItemTMDB_ID: "605", Creator: "Other", UpdatedAt: now.Add(-3 * time.Hour)},
		{ID: "missing", Type: "movie", ItemTMDB_ID: "999", ItemTitle: "Dune", ItemYear: 2021, Creator: "someone", UpdatedAt: now.Add(-4 * time.Hour)},
		{ID: "missing-show", Type: "show", ItemTMDB_ID: "998", Creator: "someone", UpdatedAt: now.Add(-5 * time.Hour)},
		{ID: "hidden", Type: "movie", ItemTMDB_ID: "999", Creator: "HiddenOne", UpdatedAt: now},
	})
	feedCache.hidden = map[string]bool{"hiddenone": true}

	all := newSets(context.Background(), now, NewSetsQuery{All: true})
	if all.Total != 5 || len(all.Sets) != 5 {
		t.Fatalf("got %d of %d sets, want every set but the hidden creator's: %+v", len(all.Sets), all.Total, all.Sets)
	}
	// The saved and always ignored items are shown too, the missing ones without an item
	saved, missing := all.Sets[1], all.Sets[3]
	if !saved.InLibrary || !saved.Saved || saved.Item.RatingKey != "2" {
		t.Errorf("saved set = %+v", saved)
	}
	if missing.InLibrary || missing.Item.RatingKey != "" || missing.ItemTitle != "Dune" || missing.ItemYear != 2021 ||
		missing.Image == nil || missing.Image.ID != "missing-cover" {
		t.Errorf("missing set = %+v", missing)
	}

	// Filters and pages
	notInLibrary := newSets(context.Background(), now, NewSetsQuery{All: true, NotInLibrary: true})
	if notInLibrary.Total != 2 || notInLibrary.Sets[0].SetID != "missing" {
		t.Errorf("not in library = %+v", notInLibrary.Sets)
	}
	shows := newSets(context.Background(), now, NewSetsQuery{All: true, Type: "show"})
	if shows.Total != 1 || shows.Sets[0].SetID != "missing-show" {
		t.Errorf("shows = %+v", shows.Sets)
	}
	byCreator := newSets(context.Background(), now, NewSetsQuery{All: true, Creator: "OTH"})
	if byCreator.Total != 1 || byCreator.Sets[0].SetID != "ignored" {
		t.Errorf("by creator = %+v", byCreator.Sets)
	}
	page := newSets(context.Background(), now, NewSetsQuery{All: true, Page: 2, PerPage: 2})
	if page.Total != 5 || len(page.Sets) != 2 || page.Sets[0].SetID != "ignored" || page.Page != 2 {
		t.Errorf("page 2 = %+v", page)
	}
	past := newSets(context.Background(), now, NewSetsQuery{All: true, Page: 9, PerPage: 2})
	if past.Total != 5 || len(past.Sets) != 0 {
		t.Errorf("a page past the end = %+v", past)
	}

	// Your items only, as before
	library := newSets(context.Background(), now, NewSetsQuery{})
	if library.Total != 1 || library.Sets[0].SetID != "a" || !library.Sets[0].InLibrary {
		t.Errorf("your items = %+v", library.Sets)
	}
	// Covers read for one page are kept for the others
	if len(coverCache.covers) != 5 {
		t.Errorf("kept %d covers, want the 5 movie and show sets shown", len(coverCache.covers))
	}
}

func TestNewSetsCachedFeed(t *testing.T) {
	testLibrary(t)
	now := time.Now()
	refreshes := 0
	previousRefresh := refreshInBackground
	t.Cleanup(func() { refreshInBackground = previousRefresh })
	refreshInBackground = func() { refreshes++ }

	// A feed read a minute ago is used without asking MediUX
	testFeed(t, now.Add(-time.Minute), []mediux.ChangedSet{{ID: "a", Type: "movie", ItemTMDB_ID: "603", UpdatedAt: now}})
	if result := newSets(context.Background(), now, NewSetsQuery{}); len(result.Sets) != 1 || refreshes != 0 {
		t.Fatalf("got %d sets and %d refreshes from the cached feed, want 1 and 0", len(result.Sets), refreshes)
	}

	// An old feed is still used right away, and read again once in the background
	feedCache.readAt = now.Add(-newSetsCache - time.Minute)
	for range 2 {
		if result := newSets(context.Background(), now, NewSetsQuery{}); len(result.Sets) != 1 {
			t.Fatalf("got %d sets from the old feed, want 1", len(result.Sets))
		}
	}
	if refreshes != 1 {
		t.Errorf("got %d refreshes, want 1", refreshes)
	}
}

func TestLibraryStats(t *testing.T) {
	testLibrary(t)
	stats := libraryStats()
	if stats.Items != 5 || stats.ItemsWithSets != 1 || stats.SavedSets != 1 {
		t.Errorf("stats = %+v", stats)
	}
}

func TestCountCollections(t *testing.T) {
	saved := []database.SavedCollection{
		{LibraryTitle: "Movies", CollectionTMDB_ID: "2344", CollectionTitle: "The Matrix Collection", ImageType: "collection_poster"},
		{LibraryTitle: "Movies", CollectionTMDB_ID: "2344", CollectionTitle: "The Matrix Collection", ImageType: "collection_backdrop"},
		{LibraryTitle: "Movies 4K", CollectionTMDB_ID: "2344", CollectionTitle: "The Matrix Collection", ImageType: "collection_poster"},
		{LibraryTitle: "Movies", CollectionTitle: "Marvel", ImageType: "collection_poster"},
	}
	if count := countCollections(saved); count != 3 {
		t.Errorf("countCollections = %d, want 3", count)
	}
}

func TestRecentlyAdded(t *testing.T) {
	previous := cache.LibraryStore
	t.Cleanup(func() { cache.LibraryStore = previous })
	cache.LibraryStore = cache.Cache_NewLibraryCache()
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
		MediaItems: []models.MediaItem{
			{RatingKey: "1", TMDB_ID: "1", Type: "movie", Title: "Older", LibraryTitle: "Movies", HasMediuxSets: true, AddedAt: 100},
			{RatingKey: "2", TMDB_ID: "2", Type: "movie", Title: "No Sets", LibraryTitle: "Movies", AddedAt: 500},
			{RatingKey: "3", TMDB_ID: "3", Type: "movie", Title: "Saved", LibraryTitle: "Movies", HasMediuxSets: true, AddedAt: 500,
				DBSavedSets: []models.DBSavedSet{{ID: "saved"}}},
		},
	})
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies 4K", Type: "movie"},
		MediaItems: []models.MediaItem{
			// Saved in the other library
			{RatingKey: "13", TMDB_ID: "3", Type: "movie", Title: "Saved", LibraryTitle: "Movies 4K", HasMediuxSets: true, AddedAt: 600},
		},
	})
	cache.LibraryStore.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{RatingKey: "10", TMDB_ID: "10", Type: "show", Title: "New Episode", LibraryTitle: "Series", HasMediuxSets: true,
				AddedAt: 50, LatestEpisodeAddedAt: 50 + newEpisodeAfter + 1},
		},
	})

	items := recentlyAdded()
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2: %+v", len(items), items)
	}
	if items[0].Item.Title != "New Episode" || !items[0].NewEpisode || items[1].Item.Title != "Older" || items[1].NewEpisode {
		t.Errorf("items = %+v", items)
	}
}
