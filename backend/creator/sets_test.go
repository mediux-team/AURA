package creator

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"testing"
	"time"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

func set(id, title string, updated time.Time, items ...string) models.SetRef {
	return models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Title: title, Creator: "creator", DateUpdated: updated}}, ItemIDs: items}
}

// setupCreator has a Series library with shows 1 and 2, a Movies library with movies 10 and 11, and a creator with sets for some of them
func setupCreator(t *testing.T) (*cache.MediaServerLibraryCache, *int) {
	t.Helper()
	store := cache.Cache_NewLibraryCache()
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "1", Title: "Breaking Bad", RatingKey: "s1", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "showA", Creator: "creator"}}},
			{TMDB_ID: "2", Title: "Better Call Saul", RatingKey: "s2", LibraryTitle: "Series"},
		},
	})
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "10", Title: "The Matrix", RatingKey: "m10", LibraryTitle: "Movies", DBSavedSets: []models.DBSavedSet{{ID: "other", Creator: "someone"}}},
			{TMDB_ID: "11", Title: "The Matrix Reloaded", RatingKey: "m11", LibraryTitle: "Movies"},
		},
	})

	day := func(d int) time.Time { return time.Date(2025, 1, d, 0, 0, 0, 0, time.UTC) }
	sets := models.CreatorSetsResponse{
		ShowSets: []models.SetRef{
			set("showA", "Breaking Bad Set", day(1), "1"),
			set("showB", "Better Call Saul Set", day(3), "2"),
			set("showC", "Not In Library", day(5), "99"),
		},
		MovieSets:      []models.SetRef{set("movieM", "Matrix Poster", day(2), "10")},
		CollectionSets: []models.SetRef{set("collectionC", "Matrix Collection", day(4), "10", "11")},
		Boxsets: []models.BoxsetRef{{
			BaseSetInfo: models.BaseSetInfo{ID: "box", Title: "Everything"},
			SetIDs:      map[string][]string{"show": {"showA", "showC"}, "movie": {"movieM"}},
		}},
		IncludedItems: map[string]models.IncludedItem{
			"1": {}, "2": {}, "10": {}, "11": {}, "99": {},
		},
	}
	for id, item := range sets.IncludedItems {
		item.MediuxInfo.TMDB_ID = id
		sets.IncludedItems[id] = item
	}
	// MediUX gives each set its type
	for setType, list := range map[string][]models.SetRef{"show": sets.ShowSets, "movie": sets.MovieSets, "collection": sets.CollectionSets} {
		for i := range list {
			list[i].Type = setType
		}
	}

	calls := new(int)
	previous, previousImages := getAllCreatorSets, loadSetImages
	t.Cleanup(func() {
		getAllCreatorSets, loadSetImages = previous, previousImages
		setsMu.Lock()
		setsCache = map[string]savedSets{}
		setsMu.Unlock()
	})
	getAllCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		*calls++
		return sets, logging.LogErrorInfo{}
	}
	// The sets keep the images they have
	loadSetImages = func(ctx context.Context, list []models.SetRef) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		for i := range list {
			if list[i].Images == nil {
				list[i].Images = []models.ImageFile{}
			}
		}
		return list, nil, logging.LogErrorInfo{}
	}
	return store, calls
}

func setIDs(result Result) []string {
	ids := []string{}
	for _, s := range result.Sets {
		ids = append(ids, s.ID)
	}
	for _, b := range result.Boxsets {
		ids = append(ids, b.ID)
		for _, s := range b.Sets {
			ids = append(ids, "  "+s.ID)
		}
	}
	return ids
}

func TestFindMatchesSetsToTheLibrary(t *testing.T) {
	store, _ := setupCreator(t)
	tests := []struct {
		name  string
		query Query
		want  []string
	}{
		{"show sets in a show library, newest first", Query{Library: "Series", Tab: TabShowSets}, []string{"showB", "showA"}},
		{"by title", Query{Library: "Series", Tab: TabShowSets, Sort: "title", Order: "asc"}, []string{"showB", "showA"}},
		{"movie sets", Query{Library: "Movies", Tab: TabMovieSets}, []string{"movieM"}},
		{"collection sets", Query{Library: "Movies", Tab: TabCollectionSets}, []string{"collectionC"}},
		{"boxset keeps the show sets in the library", Query{Library: "Series", Tab: TabBoxSets}, []string{"box", "  showA"}},
		{"boxset keeps the movie sets in the library", Query{Library: "Movies", Tab: TabBoxSets}, []string{"box", "  movieM"}},
		{"saved with the creator's set", Query{Library: "Series", Tab: TabShowSets, InDB: "inDB"}, []string{"showA"}},
		{"not saved", Query{Library: "Series", Tab: TabShowSets, InDB: "notInDB"}, []string{"showB"}},
		{"saved with another creator's set", Query{Library: "Movies", Tab: TabMovieSets, InDB: "otherSetInDB"}, []string{"movieM"}},
		{"search by item title", Query{Library: "Series", Tab: TabShowSets, Search: "saul"}, []string{"showB"}},
		{"search and filter together", Query{Library: "Series", Tab: TabShowSets, Search: "b", InDB: "notInDB"}, []string{"showB"}},
		{"boxset search by an item in it", Query{Library: "Series", Tab: TabBoxSets, Search: "breaking"}, []string{"box", "  showA"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.query.Username = "creator"
			result, Err := Find(testContext(), store, tt.query)
			if Err.Message != "" {
				t.Fatalf("Find: %s", Err.Message)
			}
			if got := setIDs(result); !slices.Equal(got, tt.want) {
				t.Errorf("Find = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindCountsAndIncludedItems(t *testing.T) {
	store, calls := setupCreator(t)

	result, _ := Find(testContext(), store, Query{Username: "creator", Library: "Movies", Tab: TabMovieSets})
	if result.Counts != (TabCounts{MovieSets: 1, CollectionSets: 1, BoxSets: 1}) {
		t.Errorf("counts = %+v", result.Counts)
	}
	if result.Totals != (TabCounts{ShowSets: 3, MovieSets: 1, CollectionSets: 1, BoxSets: 1}) {
		t.Errorf("totals = %+v", result.Totals)
	}
	// Only the items of the sets on the page, with the library item
	if len(result.IncludedItems) != 1 || result.IncludedItems["10"].MediaItem.RatingKey != "m10" {
		t.Errorf("included items = %+v", result.IncludedItems)
	}
	want := []LibrarySummary{{Title: "Movies", Type: "movie", Sets: 2}, {Title: "Series", Type: "show", Sets: 2}}
	if !slices.Equal(result.Libraries, want) {
		t.Errorf("libraries = %+v, want %+v", result.Libraries, want)
	}

	// Without a library, only the libraries are listed
	if result, _ := Find(testContext(), store, Query{Username: "creator"}); len(result.Sets) != 0 || len(result.Libraries) != 2 {
		t.Errorf("no library = %d sets, %d libraries", len(result.Sets), len(result.Libraries))
	}

	// MediUX is only asked again when refreshing
	if *calls != 1 {
		t.Errorf("MediUX was asked %d times, want once", *calls)
	}
	_, _ = Find(testContext(), store, Query{Username: "creator", Refresh: true})
	if *calls != 2 {
		t.Errorf("a refresh should ask MediUX again, asked %d times", *calls)
	}
}

func TestFindMixedLibrary(t *testing.T) {
	_, _ = setupCreator(t)
	// A mixed library has shows and movies, movie 2 shares its TMDB ID with the show Better Call Saul, which isn't in the library
	store := cache.Cache_NewLibraryCache()
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Everything", Type: "mixed"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "1", Type: "show", Title: "Breaking Bad", RatingKey: "s1", LibraryTitle: "Everything", DBSavedSets: []models.DBSavedSet{{ID: "showA", Creator: "creator"}}},
			{TMDB_ID: "2", Type: "movie", Title: "Ariel", RatingKey: "m2", LibraryTitle: "Everything"},
			{TMDB_ID: "10", Type: "movie", Title: "The Matrix", RatingKey: "m10", LibraryTitle: "Everything"},
		},
	})

	tests := []struct {
		tab  string
		want []string
	}{
		{TabShowSets, []string{"showA"}},
		{TabMovieSets, []string{"movieM"}},
		{TabCollectionSets, []string{"collectionC"}},
		{TabBoxSets, []string{"box", "  showA", "  movieM"}},
	}
	for _, tt := range tests {
		result, Err := Find(testContext(), store, Query{Username: "creator", Library: "Everything", Tab: tt.tab})
		if Err.Message != "" {
			t.Fatalf("Find: %s", Err.Message)
		}
		if got := setIDs(result); !slices.Equal(got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.tab, got, tt.want)
		}
		if tt.tab == TabShowSets && result.IncludedItems["1"].MediaItem.RatingKey != "s1" {
			t.Errorf("included items = %+v, want the show", result.IncludedItems)
		}
		// A movie that isn't in the library still has MediUX's info, so its title can be shown
		if missing, ok := result.IncludedItems["11"]; tt.tab == TabCollectionSets && (!ok || missing.MediuxInfo.TMDB_ID != "11" || missing.MediaItem.RatingKey != "") {
			t.Errorf("included items = %+v, want movie 11 without a library item", result.IncludedItems)
		}
	}

	result, _ := Find(testContext(), store, Query{Username: "creator"})
	want := []LibrarySummary{{Title: "Everything", Type: "mixed", Sets: 3}}
	if !slices.Equal(result.Libraries, want) {
		t.Errorf("libraries = %+v, want %+v", result.Libraries, want)
	}
}

func TestFindDatabaseFilters(t *testing.T) {
	store, _ := setupCreator(t)
	// Better Call Saul is saved with another of the creator's sets, the name in another case
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "1", Title: "Breaking Bad", RatingKey: "s1", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "showA", Creator: "creator"}}},
			{TMDB_ID: "2", Title: "Better Call Saul", RatingKey: "s2", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "elsewhere", Creator: "Creator"}}},
		},
	})
	tests := []struct {
		name  string
		query Query
		want  []string
	}{
		{"saved with any of the creator's sets", Query{Library: "Series", Tab: TabShowSets, InDB: "inDB"}, []string{"showB", "showA"}},
		{"nothing unsaved, an item missing from the library doesn't count", Query{Library: "Series", Tab: TabShowSets, InDB: "notInDB"}, []string{}},
		{"nothing saved from other creators", Query{Library: "Series", Tab: TabShowSets, InDB: "otherSetInDB"}, []string{}},
		// The collection has one movie saved from someone else and one that isn't saved
		{"collection with an unsaved movie", Query{Library: "Movies", Tab: TabCollectionSets, InDB: "notInDB"}, []string{"collectionC"}},
		{"collection with a movie from another creator", Query{Library: "Movies", Tab: TabCollectionSets, InDB: "otherSetInDB"}, []string{"collectionC"}},
		{"collection with nothing from the creator", Query{Library: "Movies", Tab: TabCollectionSets, InDB: "inDB"}, []string{}},
		{"boxset with a set saved from the creator", Query{Library: "Series", Tab: TabBoxSets, InDB: "inDB"}, []string{"box", "  showA"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.query.Username = "creator"
			result, Err := Find(testContext(), store, tt.query)
			if Err.Message != "" {
				t.Fatalf("Find: %s", Err.Message)
			}
			if got := setIDs(result); !slices.Equal(got, tt.want) {
				t.Errorf("Find = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFindUpgradeAndMissingTypesFilters(t *testing.T) {
	store, _ := setupCreator(t)
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			// Saved with this set, the poster only
			{TMDB_ID: "1", Title: "Breaking Bad", RatingKey: "s1", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "showA", Creator: "creator", SelectedTypes: models.SelectedTypes{Poster: true}}}},
			// Saved from a creator ranked below
			{TMDB_ID: "2", Title: "Better Call Saul", RatingKey: "s2", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "low", Creator: "lower", SelectedTypes: models.SelectedTypes{Poster: true}}}},
		},
	})
	// showA has a poster and a backdrop
	previous := getAllCreatorSets
	t.Cleanup(func() { getAllCreatorSets = previous })
	inner := getAllCreatorSets
	getAllCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		sets, Err := inner(ctx, username)
		for i := range sets.ShowSets {
			if sets.ShowSets[i].ID == "showA" {
				sets.ShowSets[i].Images = []models.ImageFile{{Type: "poster", ItemTMDB_ID: "1"}, {Type: "backdrop", ItemTMDB_ID: "1"}}
			}
		}
		return sets, Err
	}

	find := func(q Query) []string {
		q.Username, q.Library, q.Tab, q.Refresh = "creator", "Series", TabShowSets, true
		result, Err := Find(testContext(), store, q)
		if Err.Message != "" {
			t.Fatalf("Find: %s", Err.Message)
		}
		return setIDs(result)
	}
	if got := find(Query{InDB: "upgradeAvailable", Favorites: models.FavoriteOrder{Main: []string{"Creator", "lower"}}}); !slices.Equal(got, []string{"showB"}) {
		t.Errorf("upgrade available = %v, want [showB]", got)
	}
	if got := find(Query{InDB: "upgradeAvailable", Favorites: models.FavoriteOrder{Main: []string{"lower", "creator"}}}); len(got) != 0 {
		t.Errorf("upgrade from a higher ranked creator = %v, want none", got)
	}
	if got := find(Query{InDB: "missingTypes", DownloadDefaults: func(string) []string { return []string{"poster", "backdrop"} }}); !slices.Equal(got, []string{"showA"}) {
		t.Errorf("missing types = %v, want [showA]", got)
	}
	if got := find(Query{InDB: "missingTypes", DownloadDefaults: func(string) []string { return []string{"poster"} }}); len(got) != 0 {
		t.Errorf("missing types outside the Download Defaults = %v, want none", got)
	}
}

func TestFindUpdatedSinceDownloadFilter(t *testing.T) {
	store, _ := setupCreator(t)
	day := func(d int) time.Time { return time.Date(2025, 1, d, 0, 0, 0, 0, time.UTC) }
	season1 := &models.MediaItemSeries{Seasons: []models.MediaItemSeason{{SeasonNumber: 1, Episodes: []models.MediaItemEpisode{{SeasonNumber: 1, EpisodeNumber: 1}}}}}
	// Both were downloaded on day 2
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "1", Title: "Breaking Bad", RatingKey: "s1", LibraryTitle: "Series", Series: season1,
				DBSavedSets: []models.DBSavedSet{{ID: "showA", Creator: "creator", LastDownloaded: day(2), SelectedTypes: models.SelectedTypes{Poster: true, Titlecard: true}}}},
			{TMDB_ID: "2", Title: "Better Call Saul", RatingKey: "s2", LibraryTitle: "Series", Series: season1,
				DBSavedSets: []models.DBSavedSet{{ID: "showB", Creator: "creator", LastDownloaded: day(2), SelectedTypes: models.SelectedTypes{Poster: true}}}},
		},
	})
	one, two := 1, 2
	images := map[string][]models.ImageFile{
		// Only a titlecard for an episode the show doesn't have changed
		"showA": {{Type: "poster", ItemTMDB_ID: "1", Modified: day(1)}, {Type: "titlecard", ItemTMDB_ID: "1", SeasonNumber: &two, EpisodeNumber: &one, Modified: day(3)}},
		// The poster changed
		"showB": {{Type: "poster", ItemTMDB_ID: "2", Modified: day(3)}, {Type: "backdrop", ItemTMDB_ID: "2", Modified: day(1)}},
	}
	previous := getAllCreatorSets
	t.Cleanup(func() { getAllCreatorSets = previous })
	getAllCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		sets, Err := previous(ctx, username)
		for i := range sets.ShowSets {
			sets.ShowSets[i].Images = images[sets.ShowSets[i].ID]
		}
		return sets, Err
	}

	result, Err := Find(testContext(), store, Query{Username: "creator", Library: "Series", Tab: TabShowSets, InDB: "updatedSinceDownload", Refresh: true})
	if Err.Message != "" {
		t.Fatalf("Find: %s", Err.Message)
	}
	if got := setIDs(result); !slices.Equal(got, []string{"showB"}) {
		t.Errorf("updated since download = %v, want [showB]", got)
	}
}

func TestFindLoadsImagesForThePageOnly(t *testing.T) {
	store, _ := setupCreator(t)
	requested := []string{}
	loadSetImages = func(ctx context.Context, list []models.SetRef) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		items := map[string]models.IncludedItem{}
		for i := range list {
			requested = append(requested, list[i].ID)
			list[i].Images = []models.ImageFile{{ID: list[i].ID + "-poster", Type: "poster"}}
			// A collection set's movies get their info, only the ones with images stay
			if list[i].Type == "collection" {
				list[i].ItemIDs = []string{"10"}
				items["10"] = models.IncludedItem{MediuxInfo: models.BaseMediuxItemInfo{TMDB_ID: "10", Type: "movie", Title: "The Matrix"}}
			}
		}
		return list, items, logging.LogErrorInfo{}
	}

	result, Err := Find(testContext(), store, Query{Username: "creator", Library: "Series", Tab: TabShowSets, PerPage: 1})
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if !slices.Equal(requested, []string{"showB"}) || len(result.Sets[0].Images) != 1 {
		t.Errorf("requested = %v, sets = %+v, want only the page's set", requested, result.Sets)
	}

	// The images are kept with the creator's sets
	requested = nil
	if result, _ := Find(testContext(), store, Query{Username: "creator", Library: "Series", Tab: TabShowSets, PerPage: 1}); len(requested) != 0 || len(result.Sets[0].Images) != 1 {
		t.Errorf("requested again = %v", requested)
	}

	// The filters on images load the sets saved in the library
	requested = nil
	if _, Err := Find(testContext(), store, Query{Username: "creator", Library: "Series", Tab: TabShowSets, InDB: "updatedSinceDownload"}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if !slices.Equal(requested, []string{"showA"}) {
		t.Errorf("requested = %v, want the saved set", requested)
	}

	// A collection set's movies get MediUX's info with the images, also when they're kept
	for range 2 {
		requested = nil
		result, Err = Find(testContext(), store, Query{Username: "creator", Library: "Movies", Tab: TabCollectionSets})
		if Err.Message != "" {
			t.Fatal(Err.Message)
		}
		collection := result.Sets[0]
		if !slices.Equal(collection.ItemIDs, []string{"10"}) || result.IncludedItems["10"].MediuxInfo.Title != "The Matrix" || result.IncludedItems["10"].MediaItem.RatingKey != "m10" {
			t.Errorf("collection set = %+v, included items = %+v", collection, result.IncludedItems)
		}
	}
	if len(requested) != 0 {
		t.Errorf("requested again = %v, want the kept images", requested)
	}
}

func TestCanUpgradeByType(t *testing.T) {
	item := models.MediaItem{DBSavedSets: []models.DBSavedSet{
		{ID: "saved", Creator: "lower", SelectedTypes: models.SelectedTypes{Titlecard: true}},
	}}
	order := models.FavoriteOrder{Main: []string{"lower", "creator"}, ByType: map[string][]string{"titlecard": {"creator", "lower"}}}
	f := filter{query: Query{Username: "creator", Favorites: order}}
	// creator ranks below lower in the main list, but above it for titlecards
	if !f.canUpgrade(item) {
		t.Error("titlecards from a lower ranked creator for titlecards should be upgradable")
	}
	item.DBSavedSets[0].SelectedTypes.Poster = true
	if f.canUpgrade(item) {
		t.Error("the poster ranks higher in the main list, so the set isn't upgradable")
	}
}
