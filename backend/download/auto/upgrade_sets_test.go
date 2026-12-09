package autodownload

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// withImages gives a test set images of the types, for the item
func withImages(set models.SetRef, tmdbID string, imageTypes ...string) models.SetRef {
	for _, imageType := range imageTypes {
		image := models.ImageFile{ID: set.ID + "-" + imageType, Type: imageType, ItemTMDB_ID: tmdbID}
		if imageType == "season_poster" || imageType == "titlecard" {
			image.SeasonNumber = new(int)
			*image.SeasonNumber = 1
		}
		set.Images = append(set.Images, image)
	}
	return set
}

func setupUpgradeTest(t *testing.T, creatorSets map[string]models.CreatorSetsResponse, saved *[]models.DBSavedItem) *[]models.DBSavedItem {
	t.Helper()
	queued := []models.DBSavedItem{}
	previous := struct {
		sets   func(context.Context, string) (models.CreatorSetsResponse, logging.LogErrorInfo)
		follow func(context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo)
		jobs   func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo)
		add    func(context.Context, models.DBSavedItem) logging.LogErrorInfo
		saved  func(context.Context, models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo)
		items  func(context.Context, models.MediaItem) ([]models.SetRef, logging.LogErrorInfo)
		images func(context.Context, string, []models.SetRef) ([]models.SetRef, logging.LogErrorInfo)
		prefs  config.Config_UserPreferences
	}{getCreatorSets, getFollowing, getQueueJobs, addToQueue, getSavedSets, getItemSets, getSetImages, config.Current.UserPreferences}
	t.Cleanup(func() {
		getCreatorSets, getFollowing, getQueueJobs, addToQueue, getSavedSets, getItemSets, getSetImages = previous.sets, previous.follow, previous.jobs, previous.add, previous.saved, previous.items, previous.images
		config.Current.UserPreferences = previous.prefs
	})
	// The test sets have their images
	getSetImages = func(ctx context.Context, username string, sets []models.SetRef) ([]models.SetRef, logging.LogErrorInfo) {
		return sets, logging.LogErrorInfo{}
	}
	// An item's own sets are every creator's sets that have it
	getItemSets = func(ctx context.Context, item models.MediaItem) ([]models.SetRef, logging.LogErrorInfo) {
		sets := []models.SetRef{}
		for _, creatorSets := range creatorSets {
			for _, set := range slices.Concat(creatorSets.MovieSets, creatorSets.ShowSets, creatorSets.CollectionSets) {
				if slices.Contains(set.ItemIDs, item.TMDB_ID) {
					sets = append(sets, set)
				}
			}
		}
		return sets, logging.LogErrorInfo{}
	}
	getCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		return creatorSets[username], logging.LogErrorInfo{}
	}
	getFollowing = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return nil, logging.LogErrorInfo{}
	}
	refreshIndex = func(ctx context.Context) logging.LogErrorInfo { return logging.LogErrorInfo{} }
	getQueueJobs = func(ctx context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return []database.DownloadQueueJob{{TMDB_ID: "5", LibraryTitle: "Movies", Status: "pending"}}, logging.LogErrorInfo{}
	}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}
	getSavedSets = func(ctx context.Context, _ models.DBFilter) (database.PagedSavedItems, logging.LogErrorInfo) {
		return database.PagedSavedItems{Items: *saved}, logging.LogErrorInfo{}
	}
	plexRefreshBatchTimers = false
	t.Cleanup(func() { plexRefreshBatchTimers = true })
	config.Current.UserPreferences = config.Config_UserPreferences{
		AutoUpgradeSets:  true,
		FavoriteCreators: []string{"first", "second"},
		DownloadDefaults: []string{"poster", "backdrop", "titlecard"},
	}
	return &queued
}

func savedSet(id, creator, setType string, keep bool, types models.SelectedTypes) models.DBPosterSetDetail {
	return models.DBPosterSetDetail{
		PosterSet:     models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Creator: creator, Type: setType}},
		SelectedTypes: types,
		NoAutoUpgrade: keep,
	}
}

func savedItem(tmdbID, itemType string, sets ...models.DBPosterSetDetail) models.DBSavedItem {
	library := "Movies"
	if itemType == "show" {
		library = "TV Shows"
	}
	return models.DBSavedItem{MediaItem: models.MediaItem{TMDB_ID: tmdbID, Type: itemType, Title: "Item " + tmdbID, LibraryTitle: library}, PosterSets: sets}
}

func queuedByID(queued []models.DBSavedItem) map[string]models.DBSavedItem {
	got := map[string]models.DBSavedItem{}
	for _, item := range queued {
		got[item.MediaItem.TMDB_ID] = item
	}
	return got
}

func TestUpgradeSavedSets(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	posterAndBackdrop := models.SelectedTypes{Poster: true, Backdrop: true}
	creatorSets := map[string]models.CreatorSetsResponse{
		"first": {MovieSets: []models.SetRef{
			withImages(testSet("first-1", "first", "movie", 0, day, "1"), "1", "poster", "backdrop"),
			withImages(testSet("first-3", "first", "movie", 0, day, "3"), "3", "poster", "backdrop"),
			withImages(testSet("first-4", "first", "movie", 0, day, "4"), "4", "poster"),
		}},
		"second": {MovieSets: []models.SetRef{
			withImages(withImages(withImages(testSet("second-2", "second", "movie", 0, day, "2", "5", "6"), "2", "poster", "backdrop"), "5", "poster"), "6", "poster"),
		}},
	}
	saved := []models.DBSavedItem{
		savedItem("1", "movie", savedSet("old-1", "second", "movie", false, posterAndBackdrop)), // A higher ranked favorite has a set
		savedItem("2", "movie", // A favorite beats creators who aren't favorites, for each type
			savedSet("old-2", "someone", "movie", false, models.SelectedTypes{Poster: true}),
			savedSet("old-2b", "else", "movie", false, models.SelectedTypes{Backdrop: true})),
		savedItem("3", "movie", savedSet("first-3", "first", "movie", false, posterAndBackdrop)), // Already the best ranked creator
		savedItem("4", "movie", savedSet("old-4", "someone", "movie", true, posterAndBackdrop)),  // Auto Upgrade off
		savedItem("5", "movie", savedSet("old-5", "someone", "movie", false, posterAndBackdrop)), // Already in the Download Queue
		savedItem("6", "movie", savedSet("old-6", "first", "movie", false, posterAndBackdrop)),   // Saved from a higher ranked creator than the best available
	}
	queued := setupUpgradeTest(t, creatorSets, &saved)

	result, Err := UpgradeSavedSets(testContext())
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if result != (UpgradeSavedSetsResult{Checked: 5, Upgraded: 2}) {
		t.Errorf("result = %+v", result)
	}
	got := queuedByID(*queued)
	if len(got) != 2 || len(got["1"].PosterSets) != 1 || got["1"].PosterSets[0].ID != "first-1" || len(got["2"].PosterSets) != 1 || got["2"].PosterSets[0].ID != "second-2" {
		t.Fatalf("queued = %+v", *queued)
	}
	// The types the new set has, with Auto Download on. Saving it clears them on the old sets.
	if set := got["1"].PosterSets[0]; !set.AutoDownload || set.SelectedTypes != posterAndBackdrop || got["1"].Source != models.SourceAutoUpgrade || len(got["1"].ReplaceSetIDs) != 0 {
		t.Errorf("upgraded item = %+v", got["1"])
	}
	if got["2"].PosterSets[0].SelectedTypes != posterAndBackdrop {
		t.Errorf("both types move to the favorite, got %+v", got["2"].PosterSets[0].SelectedTypes)
	}
	// Why each type moved, and the saved sets left with no types, for the notification
	if set := got["1"].PosterSets[0]; !slices.Equal(set.Upgrades, []models.TypeUpgrade{{Type: "poster", FromCreator: "second", FromFavorite: true}, {Type: "backdrop", FromCreator: "second", FromFavorite: true}}) ||
		!slices.Equal(set.RemovedSets, []string{"second"}) {
		t.Errorf("item 1 upgrades = %+v, removed %v", set.Upgrades, set.RemovedSets)
	}
	if set := got["2"].PosterSets[0]; !slices.Equal(set.Upgrades, []models.TypeUpgrade{{Type: "poster", FromCreator: "someone"}, {Type: "backdrop", FromCreator: "else"}}) ||
		!slices.Equal(set.RemovedSets, []string{"someone", "else"}) {
		t.Errorf("item 2 upgrades = %+v, removed %v", set.Upgrades, set.RemovedSets)
	}

	// Nothing happens while Automatically Upgrade Sets is off
	config.Current.UserPreferences.AutoUpgradeSets = false
	*queued = nil
	if result, _ := UpgradeSavedSets(testContext()); result.Checked != 0 || len(*queued) != 0 {
		t.Errorf("with upgrades off: %+v, queued %d", result, len(*queued))
	}

	// Chosen items are upgraded even with the switch off, and only those
	result, Err = UpgradeSets(testContext(), []UpgradeItem{{TMDB_ID: "2", LibraryTitle: "Movies"}, {TMDB_ID: "4", LibraryTitle: "Movies"}}, models.SourceManualUpgrade)
	if Err.Message != "" || result != (UpgradeSavedSetsResult{Checked: 2, Upgraded: 1}) || len(*queued) != 1 || (*queued)[0].MediaItem.TMDB_ID != "2" || (*queued)[0].Source != models.SourceManualUpgrade {
		t.Errorf("chosen items: %+v %s, queued %+v", result, Err.Message, *queued)
	}
}

func TestUpgradeSavedSetsKeepsTypesTheFavoriteDoesntHave(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	firstShow := withImages(testSet("first-10", "first", "show", 0, day, "10"), "10", "poster")
	creatorSets := map[string]models.CreatorSetsResponse{"first": {ShowSets: []models.SetRef{firstShow}}}
	// Titlecards saved from a creator who isn't a favorite
	saved := []models.DBSavedItem{savedItem("10", "show", savedSet("old-10", "someone", "show", false, models.SelectedTypes{Titlecard: true}))}
	queued := setupUpgradeTest(t, creatorSets, &saved)

	// The favorite only has a poster, so only the poster is added and the titlecards stay with the saved set
	if _, Err := UpgradeSavedSets(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got := queuedByID(*queued)
	if len(got["10"].PosterSets) != 1 || got["10"].PosterSets[0].ID != "first-10" || got["10"].PosterSets[0].SelectedTypes != (models.SelectedTypes{Poster: true}) {
		t.Fatalf("queued = %+v", *queued)
	}

	// Once the poster is saved nothing changes
	saved = []models.DBSavedItem{savedItem("10", "show",
		savedSet("old-10", "someone", "show", false, models.SelectedTypes{Titlecard: true}),
		savedSet("first-10", "first", "show", false, models.SelectedTypes{Poster: true}))}
	*queued = nil
	if result, _ := UpgradeSavedSets(testContext()); result.Upgraded != 0 {
		t.Errorf("nothing should change, queued %+v", *queued)
	}

	// When the favorite adds titlecards later, they move to the favorite's set, which keeps its poster
	creatorSets["first"] = models.CreatorSetsResponse{ShowSets: []models.SetRef{withImages(firstShow, "10", "titlecard")}}
	if _, Err := UpgradeSavedSets(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got = queuedByID(*queued)
	if len(got["10"].PosterSets) != 1 || got["10"].PosterSets[0].SelectedTypes != (models.SelectedTypes{Poster: true, Titlecard: true}) {
		t.Fatalf("queued = %+v", *queued)
	}
}

func TestUpgradeSavedSetsToCollectionSet(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// The best ranked creator only has the movie in a collection set
	collection := withImages(withImages(testSet("first-collection", "first", "collection", 0, day, "1", "2"), "1", "poster"), "2", "poster")
	creatorSets := map[string]models.CreatorSetsResponse{
		"first":  {CollectionSets: []models.SetRef{collection}},
		"second": {MovieSets: []models.SetRef{withImages(testSet("second-1", "second", "movie", 0, day, "1"), "1", "poster")}},
	}
	saved := []models.DBSavedItem{savedItem("1", "movie", savedSet("old-1", "second", "collection", false, models.SelectedTypes{Poster: true}))}
	queued := setupUpgradeTest(t, creatorSets, &saved)
	config.Current.UserPreferences.DownloadDefaults = []string{"poster"}

	if _, Err := UpgradeSavedSets(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got := queuedByID(*queued)
	if len(got["1"].PosterSets) != 1 || got["1"].PosterSets[0].ID != "first-collection" {
		t.Fatalf("queued = %+v, want the collection set", *queued)
	}
	// Only the movie's own images
	if images := got["1"].PosterSets[0].Images; len(images) != 1 || images[0].ItemTMDB_ID != "1" {
		t.Errorf("images = %+v, want only movie 1's poster", images)
	}
}

func TestBestSetMovieSetsBeforeCollectionSets(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	byItem := map[string][]models.SetRef{"1": {
		testSet("collection", "a", "collection", 1, day, "1", "2"),
		testSet("movie", "a", "movie", 0, day, "1"),
	}}
	set, _, found := bestSet(models.MediaItem{TMDB_ID: "1", Type: "movie"}, []map[string][]models.SetRef{byItem}, nil, nil)
	if !found || set.ID != "movie" {
		t.Errorf("best set = %q, %v, want the creator's movie set", set.ID, found)
	}
	// A show never gets a collection set
	if _, _, found := bestSet(models.MediaItem{TMDB_ID: "1", Type: "show"}, []map[string][]models.SetRef{byItem}, nil, nil); found {
		t.Error("a show got a collection set")
	}
}

// reApplyNow handles a Plex refresh and queues its batch right away
func reApplyNow(item PlexRefreshedItem) {
	reApplySavedImages(item)
	flushPlexRefreshBatches()
}

func TestPlexRefreshesOfAnItemGoInOneJob(t *testing.T) {
	season, first, second := 1, 1, 2
	saved := []models.DBSavedItem{savedItem("7", "show", savedSet("cards", "someone", "show", false, models.SelectedTypes{Titlecard: true}))}
	saved[0].MediaItem.RatingKey = "show-7"
	saved[0].MediaItem.Series = &models.MediaItemSeries{Seasons: []models.MediaItemSeason{{
		RatingKey: "season-1", SeasonNumber: 1, Episodes: []models.MediaItemEpisode{
			{RatingKey: "ep-1", SeasonNumber: 1, EpisodeNumber: 1},
			{RatingKey: "ep-2", SeasonNumber: 1, EpisodeNumber: 2},
		},
	}}}
	saved[0].PosterSets[0].AutoDownload = true
	saved[0].PosterSets[0].Images = []models.ImageFile{
		{ID: "card-1", Type: "titlecard", SeasonNumber: &season, EpisodeNumber: &first},
		{ID: "card-2", Type: "titlecard", SeasonNumber: &season, EpisodeNumber: &second},
	}
	queued := setupUpgradeTest(t, nil, &saved)

	// Plex refreshes both episodes, and the first one twice
	for _, key := range []string{"ep-1", "ep-2", "ep-1"} {
		reApplySavedImages(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "episode", ItemRatingKey: key})
	}
	if len(*queued) != 0 {
		t.Fatalf("queued = %+v, want nothing before the batch is queued", *queued)
	}
	flushPlexRefreshBatches()
	if len(*queued) != 1 || len((*queued)[0].PosterSets) != 1 {
		t.Fatalf("queued = %+v, want one job with one set", *queued)
	}
	ids := []string{}
	for _, image := range (*queued)[0].PosterSets[0].OnlyImages {
		ids = append(ids, image.ID)
	}
	if !slices.Equal(ids, []string{"card-1", "card-2"}) {
		t.Errorf("images = %v, want each titlecard once", ids)
	}
}

func TestPlexRefreshBatchIsQueuedAfterTheLastRefresh(t *testing.T) {
	saved := []models.DBSavedItem{savedItem("1", "movie", savedSet("set-1", "someone", "movie", false, models.SelectedTypes{Poster: true}))}
	saved[0].MediaItem.RatingKey = "key-1"
	saved[0].PosterSets[0].AutoDownload = true
	saved[0].PosterSets[0].Images = []models.ImageFile{{ID: "poster-1", Type: "poster", ItemTMDB_ID: "1"}}
	var mu sync.Mutex
	queued := setupUpgradeTest(t, nil, &saved)
	addToQueue = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		mu.Lock()
		defer mu.Unlock()
		*queued = append(*queued, item)
		return logging.LogErrorInfo{}
	}
	previous := plexRefreshBatchDelay
	plexRefreshBatchTimers, plexRefreshBatchDelay = true, 20*time.Millisecond
	t.Cleanup(func() { plexRefreshBatchDelay = previous })

	reApplySavedImages(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	reApplySavedImages(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	time.Sleep(100 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(*queued) != 1 || len((*queued)[0].PosterSets[0].OnlyImages) != 1 {
		t.Errorf("queued = %+v, want one job with the poster once", *queued)
	}
}

func TestReApplySavedImagesSkipsOnlyWhatTheQueueApplies(t *testing.T) {
	types := models.SelectedTypes{Poster: true, Backdrop: true}
	saved := []models.DBSavedItem{savedItem("5", "movie", savedSet("old-5", "someone", "movie", false, types))}
	saved[0].MediaItem.RatingKey = "key-5"
	saved[0].PosterSets[0].AutoDownload = true
	saved[0].PosterSets[0].Images = []models.ImageFile{
		{ID: "old-poster", Type: "poster", ItemTMDB_ID: "5"},
		{ID: "old-backdrop", Type: "backdrop", ItemTMDB_ID: "5"},
	}
	queued := setupUpgradeTest(t, nil, &saved)

	// A waiting job applies a new poster, its own upload makes Plex refresh the item
	waiting := savedItem("5", "movie", savedSet("new-5", "other", "movie", false, models.SelectedTypes{Poster: true}))
	waiting.PosterSets[0].Images = []models.ImageFile{{ID: "new-poster", Type: "poster", ItemTMDB_ID: "5"}}
	jobs := []database.DownloadQueueJob{{TMDB_ID: "5", LibraryTitle: "Movies", Status: "pending", Payload: waiting}}
	getQueueJobs = func(ctx context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return jobs, logging.LogErrorInfo{}
	}

	// The saved backdrop is applied again, the old poster isn't put back over the new one
	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	if len(*queued) != 1 {
		t.Fatalf("queued = %+v, want one job", *queued)
	}
	if images := (*queued)[0].PosterSets[0].OnlyImages; len(images) != 1 || images[0].ID != "old-backdrop" {
		t.Errorf("images = %+v, want only the backdrop", images)
	}

	// A finished job doesn't count
	jobs[0].Status = "success"
	*queued = nil
	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	if len(*queued) != 1 || len((*queued)[0].PosterSets[0].OnlyImages) != 2 {
		t.Errorf("queued = %+v, want both saved images", *queued)
	}
}

func TestReApplySavedImagesSkipsOnlyTheQueuedEpisodes(t *testing.T) {
	season, first, second := 1, 1, 2
	saved := []models.DBSavedItem{savedItem("7", "show", savedSet("cards", "someone", "show", false, models.SelectedTypes{Titlecard: true}))}
	saved[0].MediaItem.RatingKey = "show-7"
	saved[0].MediaItem.Series = &models.MediaItemSeries{Seasons: []models.MediaItemSeason{{
		RatingKey: "season-1", SeasonNumber: 1, Episodes: []models.MediaItemEpisode{
			{RatingKey: "ep-1", SeasonNumber: 1, EpisodeNumber: 1},
			{RatingKey: "ep-2", SeasonNumber: 1, EpisodeNumber: 2},
		},
	}}}
	saved[0].PosterSets[0].AutoDownload = true
	saved[0].PosterSets[0].Images = []models.ImageFile{
		{ID: "card-1", Type: "titlecard", SeasonNumber: &season, EpisodeNumber: &first},
		{ID: "card-2", Type: "titlecard", SeasonNumber: &season, EpisodeNumber: &second},
	}
	queued := setupUpgradeTest(t, nil, &saved)

	// A job waits to apply episode 1's titlecard
	waiting := saved[0]
	waiting.PosterSets = []models.DBPosterSetDetail{saved[0].PosterSets[0]}
	waiting.PosterSets[0].OnlyImages = []models.QueuedImage{{ID: "card-1", Type: "titlecard"}}
	getQueueJobs = func(ctx context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return []database.DownloadQueueJob{{TMDB_ID: "7", LibraryTitle: "TV Shows", Status: "processing", Payload: waiting}}, logging.LogErrorInfo{}
	}

	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "episode", ItemRatingKey: "ep-1"})
	if len(*queued) != 0 {
		t.Fatalf("queued = %+v, want nothing for the queued episode", *queued)
	}
	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "episode", ItemRatingKey: "ep-2"})
	if len(*queued) != 1 || (*queued)[0].PosterSets[0].OnlyImages[0].ID != "card-2" {
		t.Errorf("queued = %+v, want episode 2's titlecard", *queued)
	}
}

func TestReApplySavedImagesSkipsImagesAppliedInTheLastHour(t *testing.T) {
	saved := []models.DBSavedItem{savedItem("1", "movie", savedSet("set-1", "someone", "movie", false, models.SelectedTypes{Poster: true, Backdrop: true}))}
	saved[0].MediaItem.RatingKey = "key-1"
	saved[0].PosterSets[0].AutoDownload = true
	saved[0].PosterSets[0].Images = []models.ImageFile{
		{ID: "poster-1", Type: "poster", ItemTMDB_ID: "1"},
		{ID: "backdrop-1", Type: "backdrop", ItemTMDB_ID: "1"},
	}
	queued := setupUpgradeTest(t, nil, &saved)
	previous := appliedRecently
	t.Cleanup(func() { appliedRecently = previous })

	// aura just applied the poster, so Plex's refresh only brings back the backdrop
	appliedRecently = func(item models.MediaItem, imageID string, now time.Time) bool { return imageID == "poster-1" }
	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	if len(*queued) != 1 {
		t.Fatalf("queued = %+v, want one job", *queued)
	}
	if images := (*queued)[0].PosterSets[0].OnlyImages; len(images) != 1 || images[0].ID != "backdrop-1" {
		t.Errorf("images = %+v, want only the backdrop", images)
	}

	// Both were applied, so nothing is queued
	appliedRecently = func(item models.MediaItem, imageID string, now time.Time) bool { return true }
	reApplyNow(PlexRefreshedItem{MediaItem: saved[0].MediaItem, ItemType: "movie"})
	if len(*queued) != 1 {
		t.Errorf("queued = %+v, want nothing more", *queued)
	}
}

func TestUpgradeChosenItemsLooksUpOnlyTheItems(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	creatorSets := map[string]models.CreatorSetsResponse{
		"first":  {MovieSets: []models.SetRef{withImages(testSet("first-1", "first", "movie", 0, day, "1"), "1", "poster")}},
		"second": {MovieSets: []models.SetRef{withImages(testSet("second-1", "second", "movie", 0, day, "1"), "1", "poster")}},
	}
	saved := []models.DBSavedItem{savedItem("1", "movie", savedSet("old-1", "second", "movie", false, models.SelectedTypes{Poster: true}))}
	queued := setupUpgradeTest(t, creatorSets, &saved)
	config.Current.UserPreferences.DownloadDefaults = []string{"poster"}
	var creatorLookups atomic.Int32
	getCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		creatorLookups.Add(1)
		return creatorSets[username], logging.LogErrorInfo{}
	}

	// One item is looked up on its own, without getting every favorite creator's sets
	result, Err := UpgradeSets(testContext(), []UpgradeItem{{TMDB_ID: "1", LibraryTitle: "Movies"}}, models.SourceManualUpgrade)
	if Err.Message != "" || result.Upgraded != 1 || len(*queued) != 1 || (*queued)[0].PosterSets[0].ID != "first-1" {
		t.Fatalf("result %+v %s, queued %+v", result, Err.Message, *queued)
	}
	if n := creatorLookups.Load(); n != 0 {
		t.Errorf("got %d creators' sets, want none", n)
	}

	// Many items get each favorite creator's sets instead
	many := []UpgradeItem{}
	saved = nil
	for i := range itemLookupLimit + 1 {
		id := fmt.Sprint(100 + i)
		saved = append(saved, savedItem(id, "movie", savedSet("old-"+id, "second", "movie", false, models.SelectedTypes{Poster: true})))
		many = append(many, UpgradeItem{TMDB_ID: id, LibraryTitle: "Movies"})
	}
	if _, Err := UpgradeSets(testContext(), many, models.SourceManualUpgrade); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if n := creatorLookups.Load(); n != 2 {
		t.Errorf("got %d creators' sets, want 2", n)
	}
}

func TestFavoriteSetsByRankKeepsTheRankOrder(t *testing.T) {
	previous := getCreatorSets
	t.Cleanup(func() { getCreatorSets = previous })
	// The first creators answer last
	favorites := []string{"a", "b", "c", "d", "e", "f"}
	getCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		time.Sleep(time.Duration(len(favorites)-slices.Index(favorites, username)) * 5 * time.Millisecond)
		return models.CreatorSetsResponse{MovieSets: []models.SetRef{testSet(username+"-1", username, "movie", 0, time.Time{}, "1")}}, logging.LogErrorInfo{}
	}
	_, logAction := logging.AddSubActionToContext(testContext(), "test", logging.LevelInfo)
	setsByRank := favoriteSetsByRank(testContext(), logAction, favorites)
	for rank, username := range favorites {
		if sets := setsByRank[rank]["1"]; len(sets) != 1 || sets[0].Creator != username {
			t.Errorf("rank %d = %+v, want %s's set", rank, sets, username)
		}
	}
}

func TestUpgradeSavedSetsLoadsTheImagesOfCreatorSets(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	// The creator's sets don't have their images yet
	creatorSets := map[string]models.CreatorSetsResponse{"first": {ShowSets: []models.SetRef{
		testSet("first-10", "first", "show", 0, day, "10"),
		testSet("first-99", "first", "show", 0, day, "99"),
	}}}
	saved := []models.DBSavedItem{savedItem("10", "show", savedSet("old-10", "someone", "show", false, models.SelectedTypes{Poster: true}))}
	queued := setupUpgradeTest(t, creatorSets, &saved)
	requested := []string{}
	getSetImages = func(ctx context.Context, username string, sets []models.SetRef) ([]models.SetRef, logging.LogErrorInfo) {
		loaded := []models.SetRef{}
		for _, set := range sets {
			requested = append(requested, set.ID)
			loaded = append(loaded, withImages(set, set.ItemIDs[0], "poster"))
		}
		return loaded, logging.LogErrorInfo{}
	}

	if _, Err := UpgradeSavedSets(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// Only the sets of the saved items
	if !slices.Equal(requested, []string{"first-10"}) {
		t.Errorf("requested = %v", requested)
	}
	if got := queuedByID(*queued); len(got["10"].PosterSets) != 1 || got["10"].PosterSets[0].ID != "first-10" || len(got["10"].PosterSets[0].Images) != 1 {
		t.Errorf("queued = %+v", *queued)
	}
}
