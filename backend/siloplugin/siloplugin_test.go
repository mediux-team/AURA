package siloplugin

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

func number(n int) *int { return &n }

func testSet(id, creator string, images ...models.ImageFile) models.SetRef {
	return models.SetRef{PosterSet: models.PosterSet{
		BaseSetInfo: models.BaseSetInfo{ID: id, Title: id, Type: "movie", Creator: creator},
		Images:      images,
	}}
}

// useTestSecret signs tokens with a fixed secret
func useTestSecret(t *testing.T, secret string) {
	previous := getAuthSecret
	t.Cleanup(func() { getAuthSecret = previous })
	getAuthSecret = func(ctx context.Context) (string, error) { return secret, nil }
}

// useFavorites sets the favorite creators
func useFavorites(t *testing.T, usernames ...string) {
	previous := getFavorites
	t.Cleanup(func() { getFavorites = previous })
	getFavorites = func(context.Context) models.FavoriteOrder { return models.FavoriteOrder{Main: usernames} }
}

// useDownloadDefaults sets the Download Defaults
func useDownloadDefaults(t *testing.T, types ...string) {
	previous := config.Current.UserPreferences
	t.Cleanup(func() { config.Current.UserPreferences = previous })
	config.Current.UserPreferences = config.Config_UserPreferences{DownloadDefaults: types}
}

// useMovieSets serves the sets for every movie, in the order given
func useMovieSets(t *testing.T, movieSets, collectionSets []models.SetRef) {
	previous := struct {
		movie, collection        func(context.Context, string, string, string, *map[string]models.IncludedItem) ([]models.SetRef, logging.LogErrorInfo)
		rank                     func(context.Context, models.MediaItem, []models.SetRef) []models.SetRef
		preview, large, original func(context.Context, models.ImageFile) (string, logging.LogErrorInfo)
		check                    func(context.Context) (int, logging.LogErrorInfo)
	}{getMovieSets, getCollectionSets, rankSets, previewURL, largeURL, originalURL, checkNewItems}
	t.Cleanup(func() {
		getMovieSets, getCollectionSets, rankSets, previewURL, largeURL, originalURL, checkNewItems = previous.movie, previous.collection, previous.rank, previous.preview, previous.large, previous.original, previous.check
	})
	largeURL = func(_ context.Context, image models.ImageFile) (string, logging.LogErrorInfo) {
		return "https://large/" + image.ID, logging.LogErrorInfo{}
	}
	originalURL = func(_ context.Context, image models.ImageFile) (string, logging.LogErrorInfo) {
		return "https://original/" + image.ID, logging.LogErrorInfo{}
	}
	checkNewItems = func(context.Context) (int, logging.LogErrorInfo) { return 0, logging.LogErrorInfo{} }
	clone := func(sets []models.SetRef) []models.SetRef {
		out := slices.Clone(sets)
		for i := range out {
			out[i].Images = slices.Clone(out[i].Images)
		}
		return out
	}
	getMovieSets = func(context.Context, string, string, string, *map[string]models.IncludedItem) ([]models.SetRef, logging.LogErrorInfo) {
		return clone(movieSets), logging.LogErrorInfo{}
	}
	getCollectionSets = func(context.Context, string, string, string, *map[string]models.IncludedItem) ([]models.SetRef, logging.LogErrorInfo) {
		return clone(collectionSets), logging.LogErrorInfo{}
	}
	rankSets = func(_ context.Context, _ models.MediaItem, sets []models.SetRef) []models.SetRef { return sets }
	previewURL = func(_ context.Context, image models.ImageFile) (string, logging.LogErrorInfo) {
		return "https://preview/" + image.ID, logging.LogErrorInfo{}
	}
}

func useLibrary(t *testing.T, sections ...models.LibrarySection) {
	cache.LibraryStore.ClearAllSections()
	t.Cleanup(cache.LibraryStore.ClearAllSections)
	for i := range sections {
		cache.LibraryStore.UpdateSection(&sections[i])
	}
}

func TestDownloadToken(t *testing.T) {
	useTestSecret(t, "secret")
	ctx := testContext()
	token := DownloadToken{TMDB_ID: "1", ItemType: "show", SetID: "set", ImageID: "image", ImageType: "titlecard",
		Modified: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), SeasonNumber: number(1), EpisodeNumber: number(2)}

	signed, err := SignDownloadToken(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyDownloadToken(ctx, signed)
	if err != nil {
		t.Fatal(err)
	}
	if got.SetID != "set" || got.ImageType != "titlecard" || *got.EpisodeNumber != 2 || !got.Modified.Equal(token.Modified) {
		t.Errorf("VerifyDownloadToken = %+v, want %+v", got, token)
	}

	// A changed payload or signature is refused
	payload, signature, _ := strings.Cut(signed, ".")
	other, _ := SignDownloadToken(ctx, DownloadToken{TMDB_ID: "2"})
	otherPayload, _, _ := strings.Cut(other, ".")
	for name, bad := range map[string]string{
		"other payload":   otherPayload + "." + signature,
		"other signature": payload + "." + signature[:len(signature)-2] + "AA",
		"no signature":    payload,
	} {
		if _, err := VerifyDownloadToken(ctx, bad); err == nil {
			t.Errorf("%s: VerifyDownloadToken should fail", name)
		}
	}

	// A token from another aura is refused
	useTestSecret(t, "another secret")
	if _, err := VerifyDownloadToken(ctx, signed); err == nil {
		t.Error("a token signed with another secret should fail")
	}
}

func TestItemImages(t *testing.T) {
	useTestSecret(t, "secret")
	useLibrary(t,
		models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
			MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "movie", LibraryTitle: "Movies",
				DBSavedSets: []models.DBSavedSet{{ID: "saved", SelectedTypes: models.SelectedTypes{Poster: true}}}}}},
		models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "4K Movies", Type: "movie"},
			MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "movie", LibraryTitle: "4K Movies",
				DBSavedSets: []models.DBSavedSet{{ID: "saved", SelectedTypes: models.SelectedTypes{Backdrop: true}}}}}},
	)
	useMovieSets(t,
		[]models.SetRef{
			testSet("saved", "first",
				models.ImageFile{ID: "saved-poster", Type: "poster", ItemTMDB_ID: "1", Width: 2000, Height: 3000},
				models.ImageFile{ID: "saved-backdrop", Type: "backdrop", ItemTMDB_ID: "1", Language: "English"}),
			testSet("other", "second", models.ImageFile{ID: "other-poster", Type: "poster", ItemTMDB_ID: "1"}),
		},
		[]models.SetRef{testSet("collection", "third",
			models.ImageFile{ID: "collection-poster", Type: "poster", ItemTMDB_ID: "1"},
			models.ImageFile{ID: "other-movie-poster", Type: "poster", ItemTMDB_ID: "2"},
			models.ImageFile{ID: "collection-only", Type: "collection_poster", ItemTMDB_ID: "1"})},
	)

	images, Err := ItemImages(testContext(), "1", "movie", PurposeGallery)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got := []string{}
	for _, image := range images {
		got = append(got, image.ID)
	}
	want := []string{"saved-poster", "saved-backdrop", "other-poster", "collection-poster"}
	if !slices.Equal(got, want) {
		t.Fatalf("ItemImages = %v, want %v (only this movie's images of known types)", got, want)
	}

	// Saved combines the selected types of every library
	if !images[0].Saved || !images[1].Saved || images[2].Saved {
		t.Errorf("saved = %v %v %v, want true true false", images[0].Saved, images[1].Saved, images[2].Saved)
	}
	if images[0].SetRank != 1 || images[2].SetRank != 2 || images[3].SetRank != 3 {
		t.Errorf("set ranks = %d %d %d, want 1 2 3", images[0].SetRank, images[2].SetRank, images[3].SetRank)
	}
	if images[1].Language != "English" || images[0].PreviewURL != "https://preview/saved-poster" || images[0].OriginalURL != "https://original/saved-poster" {
		t.Errorf("image fields = %+v", images[1])
	}
	if images[0].LargeURL != "https://large/saved-poster" || images[0].Width != 2000 || images[0].Height != 3000 {
		t.Errorf("large URL and size = %q %dx%d, want https://large/saved-poster 2000x3000", images[0].LargeURL, images[0].Width, images[0].Height)
	}

	// The download path is a token for the image
	token, err := VerifyDownloadToken(testContext(), strings.TrimPrefix(images[2].DownloadPath, "/api/plugin/silo/download/"))
	if err != nil {
		t.Fatal(err)
	}
	if token.ImageID != "other-poster" || token.SetID != "other" || token.TMDB_ID != "1" || token.ItemType != "movie" || token.Creator != "second" || token.Refresh {
		t.Errorf("token = %+v", token)
	}

	// An item aura doesn't have has no images
	if images, Err := ItemImages(testContext(), "9", "movie", PurposeGallery); Err.Message != "" || len(images) != 0 {
		t.Errorf("unknown item = %v %s, want none", images, Err.Message)
	}
}

func TestItemImagesForRefresh(t *testing.T) {
	useTestSecret(t, "secret")
	useFavorites(t, "Favorite")
	useDownloadDefaults(t, "poster", "backdrop")
	useLibrary(t, models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
		MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "movie", LibraryTitle: "Movies",
			DBSavedSets: []models.DBSavedSet{{ID: "saved", SelectedTypes: models.SelectedTypes{Poster: true}}}}}})
	useMovieSets(t, []models.SetRef{
		testSet("saved", "someone",
			models.ImageFile{ID: "saved-poster", Type: "poster"},
			models.ImageFile{ID: "saved-backdrop", Type: "backdrop"}),
		testSet("favorite", "favorite",
			models.ImageFile{ID: "favorite-poster", Type: "poster"},
			models.ImageFile{ID: "favorite-backdrop", Type: "backdrop"}),
		testSet("other", "other",
			models.ImageFile{ID: "other-backdrop", Type: "backdrop"}),
	}, nil)

	images, Err := ItemImages(testContext(), "1", "movie", PurposeRefresh)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got := []string{}
	for _, image := range images {
		got = append(got, image.ID)
	}
	// The saved poster, and for backdrops, which the saved set doesn't cover, only the favorite's
	if want := []string{"saved-poster", "favorite-backdrop"}; !slices.Equal(got, want) {
		t.Fatalf("refresh images = %v, want %v", got, want)
	}
	token, err := VerifyDownloadToken(testContext(), strings.TrimPrefix(images[1].DownloadPath, "/api/plugin/silo/download/"))
	if err != nil || !token.Refresh || token.Creator != "favorite" {
		t.Errorf("refresh token = %+v %v, want a refresh token for favorite", token, err)
	}

	// Without a favorite creator's set, a refresh is offered nothing
	useFavorites(t)
	cache.LibraryStore.ClearAllSections()
	useLibrary(t, models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
		MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "movie", LibraryTitle: "Movies"}}})
	if images, _ := ItemImages(testContext(), "1", "movie", PurposeRefresh); len(images) != 0 {
		t.Errorf("refresh without favorites = %d images, want none", len(images))
	}
}

func TestQueueSetForDownload(t *testing.T) {
	useLibrary(t, models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{
			{TMDB_ID: "1", Type: "show", LibraryTitle: "Series"},
			{TMDB_ID: "2", Type: "show", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "older", SelectedTypes: models.SelectedTypes{Poster: true, Titlecard: true}}}},
			{TMDB_ID: "3", Type: "show", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "set", SelectedTypes: models.SelectedTypes{Titlecard: true}}}},
			{TMDB_ID: "4", Type: "show", LibraryTitle: "Series"},
			{TMDB_ID: "5", Type: "show", LibraryTitle: "Series", IgnoredInDB: true},
			{TMDB_ID: "6", Type: "show", LibraryTitle: "Series", DBSavedSets: []models.DBSavedSet{{ID: "set", SelectedTypes: models.SelectedTypes{Poster: true}}}},
		}})
	showSet := models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set", Type: "show", Creator: "creator"},
		Images: []models.ImageFile{{ID: "card", Type: "titlecard", SeasonNumber: number(1), EpisodeNumber: number(1)}}}}

	queued := []models.DBSavedItem{}
	jobs := []database.DownloadQueueJob{}
	previous := struct {
		show  func(context.Context, string, string, string) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo)
		jobs  func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo)
		add   func(context.Context, models.DBSavedItem) logging.LogErrorInfo
		prefs config.Config_UserPreferences
	}{getShowSets, getQueueJobs, addToQueue, config.Current.UserPreferences}
	t.Cleanup(func() {
		getShowSets, getQueueJobs, addToQueue = previous.show, previous.jobs, previous.add
		config.Current.UserPreferences = previous.prefs
	})
	getShowSets = func(context.Context, string, string, string) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		return []models.SetRef{showSet}, nil, logging.LogErrorInfo{}
	}
	getQueueJobs = func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return jobs, logging.LogErrorInfo{}
	}
	addToQueue = func(_ context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}
	config.Current.UserPreferences = config.Config_UserPreferences{DownloadDefaults: []string{"poster", "season_poster", "titlecard"}}
	queuedTypes := func(tmdbID string) (models.SelectedTypes, bool) {
		for _, item := range queued {
			if item.MediaItem.TMDB_ID == tmdbID {
				return item.PosterSets[0].SelectedTypes, true
			}
		}
		return models.SelectedTypes{}, false
	}

	token := func(tmdbID, imageType string) DownloadToken {
		return DownloadToken{TMDB_ID: tmdbID, ItemType: "series", SetID: "set", ImageType: imageType, SeasonNumber: number(1), EpisodeNumber: number(1), Creator: "creator", Refresh: true}
	}
	useFavorites(t, "Creator")
	// Item 4 already has the set's title cards waiting in the Download Queue
	jobs = []database.DownloadQueueJob{{TMDB_ID: "4", LibraryTitle: "Series", Status: "processing", Payload: models.DBSavedItem{
		PosterSets: []models.DBPosterSetDetail{{PosterSet: showSet.PosterSet, SelectedTypes: models.SelectedTypes{Titlecard: true}}}}}}
	for _, id := range []string{"1", "2", "3", "4", "5", "6"} {
		QueueSetForDownload(testContext(), token(id, "titlecard"), QueueOptions{})
	}

	if len(queued) != 3 {
		t.Fatalf("queued %d items, want 3 (the new item, the item with another saved set, and the item with the set's posters)", len(queued))
	}
	first := queued[0]
	if first.PosterSets[0].AutoDownload {
		t.Error("without the Auto Download setting, Auto Download should stay off")
	}
	if first.MediaItem.TMDB_ID != "1" || first.Source != models.SourceSiloPlugin || first.PosterSets[0].ID != "set" {
		t.Errorf("first queued = %+v", first)
	}
	// The image Silo used, for the notification
	if pick := first.PosterSets[0].SiloPick; pick == nil || pick.Image.Type != "titlecard" || pick.Refresh != token("1", "titlecard").Refresh || pick.WholeSet {
		t.Errorf("silo pick = %+v, want the titlecard", pick)
	}
	// Without Whole Set only the used image's type is saved, with or without another saved set
	if got, _ := queuedTypes("1"); got != (models.SelectedTypes{Titlecard: true}) {
		t.Errorf("new item types = %+v, want only title cards", got)
	}
	if got, _ := queuedTypes("2"); got != (models.SelectedTypes{Titlecard: true}) {
		t.Errorf("item with another saved set types = %+v, want only title cards", got)
	}
	// A set saved with other types keeps them
	if got, _ := queuedTypes("6"); got != (models.SelectedTypes{Poster: true, Titlecard: true}) {
		t.Errorf("item with the set's posters types = %+v, want posters and title cards", got)
	}

	// A type waiting in the Download Queue is kept when another type is used
	queued = nil
	QueueSetForDownload(testContext(), token("4", "season_poster"), QueueOptions{})
	if got, _ := queuedTypes("4"); got != (models.SelectedTypes{SeasonPoster: true, Titlecard: true}) {
		t.Errorf("item with title cards queued types = %+v, want season posters and title cards", got)
	}
	jobs = nil

	// With Whole Set the Download Defaults are saved with the used image's type
	queued = nil
	picked := token("1", "backdrop")
	picked.Refresh = false
	QueueSetForDownload(testContext(), picked, QueueOptions{WholeSet: true})
	if got, _ := queuedTypes("1"); got != (models.SelectedTypes{Poster: true, Backdrop: true, SeasonPoster: true, Titlecard: true}) {
		t.Errorf("whole set types = %+v, want the Download Defaults and the backdrop", got)
	}
	// Season 0 is the special season poster
	queued = nil
	special := token("1", "season_poster")
	special.SeasonNumber = number(0)
	QueueSetForDownload(testContext(), special, QueueOptions{})
	if got, _ := queuedTypes("1"); got != (models.SelectedTypes{SpecialSeasonPoster: true}) {
		t.Errorf("specials types = %+v, want only the special season poster", got)
	}

	// From a refresh, a set by a creator who isn't a favorite isn't queued
	queued = nil
	refresh := token("1", "poster")
	refresh.Creator, refresh.Refresh = "Someone Else", true
	if QueueSetForDownload(testContext(), refresh, QueueOptions{}) != 0 || len(queued) != 0 {
		t.Errorf("queued %d items from a refresh by someone who isn't a favorite, want 0", len(queued))
	}
	// From the image picker it's queued, as it was picked by hand
	refresh.Refresh = false
	if QueueSetForDownload(testContext(), refresh, QueueOptions{AutoDownload: true}) != 1 {
		t.Error("a set picked in the image picker should be queued")
	}
	// The plugin's Auto Download setting turns Auto Download on for the set
	if !queued[len(queued)-1].PosterSets[0].AutoDownload {
		t.Error("the set should be saved with Auto Download on")
	}
}

// Two favorite creators with sets for a new show, like willtong93 and Pejamas for Widow's Bay
func TestRefreshUsesOneSetPerType(t *testing.T) {
	useTestSecret(t, "secret")
	useFavorites(t, "first", "second")
	useLibrary(t, models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Series", Type: "show"},
		MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "show", LibraryTitle: "Series"}}})
	useMovieSets(t, nil, nil)
	show := func(id, creator string, images ...models.ImageFile) models.SetRef {
		set := testSet(id, creator, images...)
		set.Type = "show"
		return set
	}
	sets := []models.SetRef{
		show("first", "first",
			models.ImageFile{ID: "first-poster", Type: "poster"},
			models.ImageFile{ID: "first-season", Type: "season_poster", SeasonNumber: number(1)},
			models.ImageFile{ID: "first-card", Type: "titlecard", SeasonNumber: number(1), EpisodeNumber: number(1)}),
		show("second", "second",
			models.ImageFile{ID: "second-poster", Type: "poster"},
			models.ImageFile{ID: "second-season", Type: "season_poster", SeasonNumber: number(1)},
			models.ImageFile{ID: "second-backdrop", Type: "backdrop"},
			models.ImageFile{ID: "second-special", Type: "season_poster", SeasonNumber: number(0)}),
		show("manual", "someone",
			models.ImageFile{ID: "manual-poster", Type: "poster"}),
	}

	queued := []models.DBSavedItem{}
	jobs := []database.DownloadQueueJob{}
	previous := struct {
		show  func(context.Context, string, string, string) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo)
		jobs  func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo)
		add   func(context.Context, models.DBSavedItem) logging.LogErrorInfo
		prefs config.Config_UserPreferences
	}{getShowSets, getQueueJobs, addToQueue, config.Current.UserPreferences}
	t.Cleanup(func() {
		getShowSets, getQueueJobs, addToQueue = previous.show, previous.jobs, previous.add
		config.Current.UserPreferences = previous.prefs
	})
	getShowSets = func(context.Context, string, string, string) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		out := slices.Clone(sets)
		for i := range out {
			out[i].Images = slices.Clone(out[i].Images)
		}
		return out, nil, logging.LogErrorInfo{}
	}
	getQueueJobs = func(context.Context) ([]database.DownloadQueueJob, logging.LogErrorInfo) {
		return jobs, logging.LogErrorInfo{}
	}
	addToQueue = func(_ context.Context, item models.DBSavedItem) logging.LogErrorInfo {
		queued = append(queued, item)
		return logging.LogErrorInfo{}
	}
	config.Current.UserPreferences = config.Config_UserPreferences{DownloadDefaults: []string{"poster", "backdrop", "season_poster", "titlecard"}}

	offered := func() []string {
		images, Err := ItemImages(testContext(), "1", "show", PurposeRefresh)
		if Err.Message != "" {
			t.Fatal(Err.Message)
		}
		ids := []string{}
		for _, image := range images {
			ids = append(ids, image.ID)
		}
		return ids
	}
	// Each type only from the best ranked set that has it, and the special season poster isn't in the Download Defaults
	if got, want := offered(), []string{"first-poster", "first-season", "first-card", "second-backdrop"}; !slices.Equal(got, want) {
		t.Errorf("refresh images = %v, want %v", got, want)
	}

	token := func(setID, creator, imageType string, season *int) DownloadToken {
		return DownloadToken{TMDB_ID: "1", ItemType: "series", SetID: setID, ImageType: imageType, SeasonNumber: season, Creator: creator, Refresh: true}
	}
	queue := func(token DownloadToken) (models.SelectedTypes, bool) {
		queued = nil
		if QueueSetForDownload(testContext(), token, QueueOptions{WholeSet: true}) == 0 {
			return models.SelectedTypes{}, false
		}
		return queued[0].PosterSets[0].SelectedTypes, true
	}

	// The second set's season poster isn't queued, the first set has season posters
	if _, ok := queue(token("second", "second", "season_poster", number(1))); ok {
		t.Error("the second set was queued for a type the first set has")
	}
	// The whole set is only the types no better set has
	if got, _ := queue(token("first", "first", "poster", nil)); got != (models.SelectedTypes{Poster: true, SeasonPoster: true, Titlecard: true}) {
		t.Errorf("first set types = %+v, want posters, season posters and title cards", got)
	}
	if got, _ := queue(token("second", "second", "backdrop", nil)); got != (models.SelectedTypes{Backdrop: true}) {
		t.Errorf("second set types = %+v, want only backdrops", got)
	}

	// A set waiting in the Download Queue keeps its types
	jobs = []database.DownloadQueueJob{{TMDB_ID: "1", LibraryTitle: "Series", Status: "pending", Payload: models.DBSavedItem{
		PosterSets: []models.DBPosterSetDetail{{PosterSet: sets[2].PosterSet, SelectedTypes: models.SelectedTypes{Poster: true}}}}}}
	if got, want := offered(), []string{"first-season", "first-card", "second-backdrop", "manual-poster"}; !slices.Equal(got, want) {
		t.Errorf("refresh images with a queued poster = %v, want %v", got, want)
	}
	if _, ok := queue(token("first", "first", "poster", nil)); ok {
		t.Error("the first set's poster was queued over the queued set's poster")
	}
	if got, _ := queue(token("first", "first", "titlecard", number(1))); got != (models.SelectedTypes{SeasonPoster: true, Titlecard: true}) {
		t.Errorf("first set types with a queued poster = %+v, want season posters and title cards", got)
	}
}

func TestOnlyType(t *testing.T) {
	if got := onlyType("season_poster", number(0)); got != (models.SelectedTypes{SpecialSeasonPoster: true}) {
		t.Errorf("specials = %+v", got)
	}
	if got := onlyType("season_poster", number(2)); got != (models.SelectedTypes{SeasonPoster: true}) {
		t.Errorf("season 2 = %+v", got)
	}
	if !typeSelected(models.SelectedTypes{SpecialSeasonPoster: true}, "season_poster", number(0)) || typeSelected(models.SelectedTypes{SpecialSeasonPoster: true}, "season_poster", number(1)) {
		t.Error("typeSelected should tell specials from other seasons")
	}
}

func TestItemImagesForNewItem(t *testing.T) {
	useTestSecret(t, "secret")
	useFavorites(t, "first")
	useDownloadDefaults(t, "poster")
	useLibrary(t)
	useMovieSets(t, []models.SetRef{testSet("set", "first", models.ImageFile{ID: "poster", Type: "poster"})}, nil)
	previousCheck := lastNewItemsCheck
	t.Cleanup(func() { lastNewItemsCheck = previousCheck })
	lastNewItemsCheck = time.Time{}

	// The media server has the new item, the check adds it to aura's libraries
	checks := 0
	checkNewItems = func(context.Context) (int, logging.LogErrorInfo) {
		checks++
		cache.LibraryStore.UpdateSection(&models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{Title: "Movies", Type: "movie"},
			MediaItems: []models.MediaItem{{TMDB_ID: "1", Type: "movie", LibraryTitle: "Movies"}}})
		return 1, logging.LogErrorInfo{}
	}

	images, Err := ItemImages(testContext(), "1", "movie", PurposeRefresh)
	if Err.Message != "" || len(images) != 1 || checks != 1 {
		t.Fatalf("new item = %d images, %d checks, %s; want 1 image after 1 check", len(images), checks, Err.Message)
	}
	// Another unknown item within 30 seconds doesn't ask the media server again
	if images, _ := ItemImages(testContext(), "2", "movie", PurposeRefresh); len(images) != 0 || checks != 1 {
		t.Errorf("second unknown item = %d images, %d checks; want none and still 1 check", len(images), checks)
	}
}
