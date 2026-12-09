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

func TestFavoriteOrderAddsFollowedToEachList(t *testing.T) {
	previous := getFollowing
	t.Cleanup(func() { getFollowing = previous })
	getFollowing = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return []models.MediuxCreatorInfo{{Username: "followed", Follow: true}, {Username: "hidden", Hide: true}}, logging.LogErrorInfo{}
	}
	order := favoriteOrder(testContext(), config.Config_UserPreferences{
		FavoriteCreators:       []string{"first", "hidden"},
		FavoriteCreatorsByType: map[string][]string{"titlecard": {"second", "first"}, "backdrop": {}},
	})
	if want := []string{"first", "followed"}; !slices.Equal(order.Main, want) {
		t.Errorf("main = %v, want %v", order.Main, want)
	}
	if want := []string{"second", "first", "followed"}; !slices.Equal(order.For("titlecard"), want) {
		t.Errorf("titlecard = %v, want %v", order.For("titlecard"), want)
	}
	// An empty list uses the main list
	if !slices.Equal(order.For("backdrop"), order.Main) {
		t.Errorf("backdrop = %v, want the main list", order.For("backdrop"))
	}
	if want := []string{"first", "followed", "second"}; !slices.Equal(order.All(), want) {
		t.Errorf("all = %v, want %v", order.All(), want)
	}
}

func TestDownloadFromFavoriteCreatorsByType(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	first := withImages(testSet("first", "first", "show", 0, day, "1"), "1", "poster", "season_poster", "titlecard")
	second := withImages(testSet("second", "second", "show", 0, day, "1"), "1", "poster", "titlecard")
	third := withImages(testSet("third", "third", "show", 0, day, "1"), "1", "titlecard")
	creatorSets := map[string]models.CreatorSetsResponse{
		"first": {ShowSets: []models.SetRef{first}}, "second": {ShowSets: []models.SetRef{second}}, "third": {ShowSets: []models.SetRef{third}},
	}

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

	run := func(titlecards []string) []models.DBPosterSetDetail {
		queued = nil
		config.Current.UserPreferences = config.Config_UserPreferences{
			AutoDownloadNewItems:   true,
			FavoriteCreators:       []string{"first", "second"},
			FavoriteCreatorsByType: map[string][]string{"titlecard": titlecards},
			DownloadDefaults:       []string{"poster", "season_poster", "titlecard"},
		}
		DownloadFromFavoriteCreators(testContext(), []models.MediaItem{{TMDB_ID: "1", Type: "show", Title: "Show", LibraryTitle: "Series"}}, models.SourceFavoriteCreatorsNewItem)
		if len(queued) != 1 {
			t.Fatalf("queued %d items, want 1", len(queued))
		}
		return queued[0].PosterSets
	}

	// The titlecards come from the titlecard list, everything else from the main list
	sets := run([]string{"second", "first"})
	if len(sets) != 2 || sets[0].ID != "first" || sets[0].SelectedTypes != (models.SelectedTypes{Poster: true, SeasonPoster: true}) ||
		sets[1].ID != "second" || sets[1].SelectedTypes != (models.SelectedTypes{Titlecard: true}) {
		t.Errorf("sets = %+v", sets)
	}
	if sets[1].FavoritePick == nil || sets[1].FavoritePick.Followed || sets[1].FavoritePick.FillsFor != "first" {
		t.Errorf("second pick = %+v", sets[1].FavoritePick)
	}

	// A creator only in the titlecard list is a favorite for titlecards
	sets = run([]string{"third"})
	if len(sets) != 2 || sets[1].ID != "third" || sets[1].SelectedTypes != (models.SelectedTypes{Titlecard: true}) {
		t.Errorf("sets with third = %+v", sets)
	}
	if sets[1].FavoritePick == nil || sets[1].FavoritePick.Followed {
		t.Errorf("third pick = %+v, it's in a list so it isn't followed", sets[1].FavoritePick)
	}

	// The titlecard list doesn't fall back to the main list, so the first set doesn't get them
	creatorSets["third"] = models.CreatorSetsResponse{}
	sets = run([]string{"third"})
	if len(sets) != 1 || sets[0].ID != "first" || sets[0].SelectedTypes != (models.SelectedTypes{Poster: true, SeasonPoster: true}) {
		t.Errorf("sets without third = %+v", sets)
	}
}

func TestUpgradeSavedSetsByType(t *testing.T) {
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	creatorSets := map[string]models.CreatorSetsResponse{
		"first":  {ShowSets: []models.SetRef{withImages(testSet("first-10", "first", "show", 0, day, "10"), "10", "poster", "titlecard")}},
		"second": {ShowSets: []models.SetRef{withImages(testSet("second-10", "second", "show", 0, day, "10"), "10", "poster", "titlecard")}},
	}
	saved := []models.DBSavedItem{savedItem("10", "show", savedSet("first-10", "first", "show", false, models.SelectedTypes{Poster: true, Titlecard: true}))}
	queued := setupUpgradeTest(t, creatorSets, &saved)
	config.Current.UserPreferences.DownloadDefaults = []string{"poster", "titlecard"}
	config.Current.UserPreferences.FavoriteCreatorsByType = map[string][]string{"titlecard": {"second", "first"}}

	// Only the titlecards move, as second ranks above first for them
	if _, Err := UpgradeSavedSets(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got := queuedByID(*queued)["10"]
	if len(got.PosterSets) != 1 || got.PosterSets[0].ID != "second-10" || got.PosterSets[0].SelectedTypes != (models.SelectedTypes{Titlecard: true}) {
		t.Fatalf("queued = %+v", got.PosterSets)
	}
	if upgrades := got.PosterSets[0].Upgrades; len(upgrades) != 1 || upgrades[0].Type != "titlecard" || upgrades[0].FromCreator != "first" || !upgrades[0].FromFavorite || !upgrades[0].TypeList {
		t.Errorf("upgrades = %+v", upgrades)
	}

	// Once saved like that nothing changes
	saved = []models.DBSavedItem{savedItem("10", "show",
		savedSet("first-10", "first", "show", false, models.SelectedTypes{Poster: true}),
		savedSet("second-10", "second", "show", false, models.SelectedTypes{Titlecard: true}))}
	*queued = nil
	if result, _ := UpgradeSavedSets(testContext()); result.Upgraded != 0 {
		t.Errorf("nothing should change, queued %+v", *queued)
	}
}

func TestPickCollectionImagesByType(t *testing.T) {
	collectionSet := func(id, creator string, imageTypes ...string) models.SetRef {
		set := models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Creator: creator, Type: "collection"}}}
		for _, imageType := range imageTypes {
			set.Images = append(set.Images, models.ImageFile{ID: id + "-" + imageType, Type: imageType})
		}
		return set
	}
	sets := []models.SetRef{
		collectionSet("second-set", "second", "collection_poster"),
		collectionSet("first-set", "first", "collection_poster", "collection_backdrop"),
	}
	order := models.FavoriteOrder{Main: []string{"first", "second"}, ByType: map[string][]string{"poster": {"second"}}}
	picks := pickCollectionImages(sets, order, []string{"collection_poster", "collection_backdrop"})
	if len(picks) != 2 {
		t.Fatalf("picks = %+v", picks)
	}
	// In the Favorite Creators' order, the poster from the poster list
	if picks[0].Set.ID != "first-set" || len(picks[0].Images) != 1 || picks[0].Images[0].Type != "collection_backdrop" {
		t.Errorf("first pick = %+v", picks[0])
	}
	if picks[1].Set.ID != "second-set" || len(picks[1].Images) != 1 || picks[1].Images[0].Type != "collection_poster" {
		t.Errorf("second pick = %+v", picks[1])
	}
}
