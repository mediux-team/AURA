package autodownload

import (
	"aura/config"
	"aura/database"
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

func testSet(id, creator, setType string, downloads int, updated time.Time, items ...string) models.SetRef {
	return models.SetRef{
		PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Title: id, Type: setType, Creator: creator, DownloadCount: downloads, DateUpdated: updated}},
		ItemIDs:   items,
	}
}

func TestDownloadFromFavoriteCreators(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	creatorSets := map[string]models.CreatorSetsResponse{
		"first": {MovieSets: []models.SetRef{
			testSet("first-new", "first", "movie", 0, day(9), "1"),
			testSet("first-50-downloads", "first", "movie", 50, day(1), "1"),
			testSet("first-10-downloads", "first", "movie", 10, day(2), "1"),
		}},
		"second": {
			MovieSets: []models.SetRef{testSet("second-movie", "second", "movie", 1, day(1), "1", "2")},
			ShowSets:  []models.SetRef{testSet("second-show", "second", "show", 0, day(1), "3")},
		},
		"followed": {MovieSets: []models.SetRef{testSet("followed-movie", "followed", "movie", 0, day(1), "4")}},
		"hidden":   {MovieSets: []models.SetRef{testSet("hidden-movie", "hidden", "movie", 0, day(1), "5")}},
	}

	queued := []models.DBSavedItem{}
	previous := struct {
		sets   func(context.Context, string) (models.CreatorSetsResponse, logging.LogErrorInfo)
		follow func(context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo)
		jobs   func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo)
		add    func(context.Context, models.DBSavedItem) logging.LogErrorInfo
		images func(context.Context, string, []models.SetRef) ([]models.SetRef, logging.LogErrorInfo)
		prefs  config.Config_UserPreferences
	}{getCreatorSets, getFollowing, getQueueJobs, addToQueue, getSetImages, config.Current.UserPreferences}
	t.Cleanup(func() {
		getCreatorSets, getFollowing, getQueueJobs, addToQueue, getSetImages = previous.sets, previous.follow, previous.jobs, previous.add, previous.images
		config.Current.UserPreferences = previous.prefs
	})
	getCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		return creatorSets[username], logging.LogErrorInfo{}
	}
	// The creators' sets get their images when one is chosen
	getSetImages = func(ctx context.Context, username string, sets []models.SetRef) ([]models.SetRef, logging.LogErrorInfo) {
		loaded := []models.SetRef{}
		for _, set := range sets {
			for _, id := range set.ItemIDs {
				set = withImages(set, id, "poster")
			}
			loaded = append(loaded, set)
		}
		return loaded, logging.LogErrorInfo{}
	}
	getFollowing = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return []models.MediuxCreatorInfo{{Username: "followed", Follow: true}, {Username: "hidden", Hide: true}}, logging.LogErrorInfo{}
	}
	getQueueJobs = func(ctx context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return []database.DownloadQueueJob{{TMDB_ID: "6", LibraryTitle: "Movies", Status: "pending"}}, logging.LogErrorInfo{}
	}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}
	config.Current.UserPreferences = config.Config_UserPreferences{
		AutoDownloadNewItems: true,
		FavoriteCreators:     []string{"first", "second", "hidden"},
		DownloadDefaults:     []string{"poster", "backdrop"},
		// Series has its own Download Defaults
		LibraryDownloadDefaults: map[string][]string{"Series": {"poster", "titlecard"}},
	}

	items := []models.MediaItem{
		{TMDB_ID: "1", Type: "movie", Title: "Both creators", LibraryTitle: "Movies"},
		{TMDB_ID: "2", Type: "movie", Title: "Second only", LibraryTitle: "Movies"},
		{TMDB_ID: "3", Type: "show", Title: "Show", LibraryTitle: "Series"},
		{TMDB_ID: "4", Type: "movie", Title: "Followed only", LibraryTitle: "Movies"},
		{TMDB_ID: "5", Type: "movie", Title: "Hidden only", LibraryTitle: "Movies"},
		{TMDB_ID: "6", Type: "movie", Title: "Already queued", LibraryTitle: "Movies"},
		{TMDB_ID: "7", Type: "movie", Title: "Saved", LibraryTitle: "Movies", DBSavedSets: []models.DBSavedSet{{ID: "set"}}},
		{TMDB_ID: "8", Type: "movie", Title: "Nobody", LibraryTitle: "Movies"},
	}
	result, Err := DownloadFromFavoriteCreators(testContext(), items, models.SourceFavoriteCreatorsNewItem)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}

	got := []string{}
	for _, item := range queued {
		got = append(got, item.MediaItem.Title+": "+item.PosterSets[0].ID)
	}
	want := []string{
		"Both creators: first-50-downloads", // the best ranked creator, then their most downloaded set
		"Second only: second-movie",
		"Show: second-show",
		"Followed only: followed-movie", // followed creators are favorites too
	}
	if !slices.Equal(got, want) {
		t.Errorf("queued = %q, want %q", got, want)
	}
	// Hidden and nobody have no set from a favorite, already queued and saved aren't checked
	if result != (FavoriteCreatorsResult{Checked: 6, Queued: 4, NoSet: 2}) {
		t.Errorf("result = %+v", result)
	}
	if len(queued[0].PosterSets[0].Images) != 1 {
		t.Errorf("images = %+v, want the set's images", queued[0].PosterSets[0].Images)
	}
	if queued[0].Source != models.SourceFavoriteCreatorsNewItem {
		t.Errorf("source = %q, want a new item from a favorite creator", queued[0].Source)
	}
	if selected := queued[0].PosterSets[0].SelectedTypes; !selected.Poster || !selected.Backdrop || selected.Titlecard {
		t.Errorf("selected types = %+v, want the Download Defaults", selected)
	}
	if selected := queued[2].PosterSets[0].SelectedTypes; !selected.Poster || selected.Backdrop || !selected.Titlecard {
		t.Errorf("show selected types = %+v, want the Series library's Download Defaults", selected)
	}

	// Nothing happens while it's off
	queued = nil
	config.Current.UserPreferences.AutoDownloadNewItems = false
	if result, _ := DownloadFromFavoriteCreators(testContext(), items, models.SourceFavoriteCreatorsNewItem); result.Queued != 0 || len(queued) != 0 {
		t.Errorf("with the setting off %d were queued", len(queued))
	}
}

func TestBestSetSameDownloadsNewestFirst(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 1, d, 0, 0, 0, 0, time.UTC) }
	byItem := map[string][]models.SetRef{"1": {
		testSet("old", "a", "movie", 0, day(1), "1"),
		testSet("new", "a", "movie", 0, day(5), "1"),
	}}
	set, _, found := bestSet(models.MediaItem{TMDB_ID: "1", Type: "movie"}, []map[string][]models.SetRef{nil, byItem}, nil, nil)
	if !found || set.ID != "new" {
		t.Errorf("best set = %q, %v, want the newest of the sets with the same downloads", set.ID, found)
	}
}

// The best set gets the Download Defaults it has, the next set only the ones it's missing
func TestDownloadFromFavoriteCreatorsFillsMissingTypes(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	special := models.ImageFile{ID: "second-special", Type: "season_poster", SeasonNumber: new(int), ItemTMDB_ID: "1"}
	first := withImages(testSet("first", "first", "show", 0, day, "1"), "1", "poster", "season_poster", "titlecard")
	second := withImages(testSet("second", "second", "show", 0, day, "1"), "1", "poster", "season_poster", "backdrop")
	second.Images = append(second.Images, special)
	creatorSets := map[string]models.CreatorSetsResponse{"first": {ShowSets: []models.SetRef{first}}, "second": {ShowSets: []models.SetRef{second}}}

	queued := []models.DBSavedItem{}
	previous := struct {
		sets   func(context.Context, string) (models.CreatorSetsResponse, logging.LogErrorInfo)
		follow func(context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo)
		jobs   func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo)
		add    func(context.Context, models.DBSavedItem) logging.LogErrorInfo
		prefs  config.Config_UserPreferences
	}{getCreatorSets, getFollowing, getQueueJobs, addToQueue, config.Current.UserPreferences}
	t.Cleanup(func() {
		getCreatorSets, getFollowing, getQueueJobs, addToQueue = previous.sets, previous.follow, previous.jobs, previous.add
		config.Current.UserPreferences = previous.prefs
	})
	getCreatorSets = func(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
		return creatorSets[username], logging.LogErrorInfo{}
	}
	getFollowing = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return nil, logging.LogErrorInfo{}
	}
	getQueueJobs = func(ctx context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return nil, logging.LogErrorInfo{}
	}
	addToQueue = func(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}

	run := func(defaults ...string) map[string]models.SelectedTypes {
		queued = nil
		config.Current.UserPreferences = config.Config_UserPreferences{AutoDownloadNewItems: true, FavoriteCreators: []string{"first", "second"}, DownloadDefaults: defaults}
		DownloadFromFavoriteCreators(testContext(), []models.MediaItem{{TMDB_ID: "1", Type: "show", Title: "Show", LibraryTitle: "Series"}}, models.SourceFavoriteCreatorsNewItem)
		if len(queued) != 1 {
			t.Fatalf("queued %d items, want 1", len(queued))
		}
		types := map[string]models.SelectedTypes{}
		for _, set := range queued[0].PosterSets {
			types[set.ID] = set.SelectedTypes
		}
		return types
	}

	// The second set is only for the backdrop, and its special season poster isn't in the Download Defaults
	got := run("poster", "backdrop", "season_poster", "titlecard")
	want := map[string]models.SelectedTypes{
		"first":  {Poster: true, SeasonPoster: true, Titlecard: true},
		"second": {Backdrop: true},
	}
	if len(got) != 2 || got["first"] != want["first"] || got["second"] != want["second"] {
		t.Errorf("sets = %+v, want %+v", got, want)
	}
	// Why each set was picked, for the notification
	for _, set := range queued[0].PosterSets {
		want := models.FavoritePick{}
		if set.ID == "second" {
			want.FillsFor = "first"
		}
		if set.FavoritePick == nil || *set.FavoritePick != want {
			t.Errorf("set %s pick = %+v, want %+v", set.ID, set.FavoritePick, want)
		}
	}

	// A type no set has stays with the best set, the second set is only for the special season poster
	second.Images = slices.DeleteFunc(second.Images, func(image models.ImageFile) bool { return image.Type == "backdrop" })
	creatorSets["second"] = models.CreatorSetsResponse{ShowSets: []models.SetRef{second}}
	got = run("poster", "backdrop", "season_poster", "special_season_poster", "titlecard")
	want = map[string]models.SelectedTypes{
		"first":  {Poster: true, Backdrop: true, SeasonPoster: true, Titlecard: true},
		"second": {SpecialSeasonPoster: true},
	}
	if len(got) != 2 || got["first"] != want["first"] || got["second"] != want["second"] {
		t.Errorf("sets without a backdrop = %+v, want %+v", got, want)
	}

	// With everything in the best set, only it is queued
	got = run("poster", "season_poster")
	if len(got) != 1 || got["first"] != (models.SelectedTypes{Poster: true, SeasonPoster: true}) {
		t.Errorf("sets = %+v, want only the first set", got)
	}
}
