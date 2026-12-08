package collectionsuggest

import (
	"aura/cache"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/models"
	"aura/tasks"
	"context"
	"errors"
	"sync"
	"testing"
)

func fakeMediux(t *testing.T) (lookups *int) {
	previous := struct {
		movie   func(context.Context, string) (string, []string, logging.LogErrorInfo)
		info    func(context.Context, string) (string, []string, logging.LogErrorInfo)
		sets    func(context.Context, string) (int, logging.LogErrorInfo)
		refresh func(context.Context) logging.LogErrorInfo
		create  func(context.Context, string, string, string) (models.CollectionItem, bool, logging.LogErrorInfo)
		images  func(context.Context, string, string) ([]autodownload.CollectionImagesPick, logging.LogErrorInfo)
	}{movieCollection, collectionInfo, collectionSetCount, refreshTitleIndex, createCollection, favoriteImages}
	t.Cleanup(func() {
		movieCollection, collectionInfo, collectionSetCount, refreshTitleIndex, createCollection, favoriteImages =
			previous.movie, previous.info, previous.sets, previous.refresh, previous.create, previous.images
		cache.LibraryStore.ClearAllSections()
		cache.CollectionsStore.ClearAllCollections()
		keep(nil, 0)
	})

	collections := map[string]struct {
		title  string
		movies []string
		sets   int
	}{
		"422834": {"Ant-Man Collection", []string{"102899", "363088", "640146"}, 3},
		"131292": {"Iron Man Collection", []string{"1726", "10138", "68721"}, 2},
		"87096":  {"Avatar Collection", []string{"19995", "76600"}, 0},
	}
	var mu sync.Mutex
	n := 0
	movieCollection = func(_ context.Context, movieID string) (string, []string, logging.LogErrorInfo) {
		mu.Lock()
		n++
		mu.Unlock()
		for id, c := range collections {
			for _, m := range c.movies {
				if m == movieID {
					return id, c.movies, logging.LogErrorInfo{}
				}
			}
		}
		return "", nil, logging.LogErrorInfo{}
	}
	collectionInfo = func(_ context.Context, id string) (string, []string, logging.LogErrorInfo) {
		return collections[id].title, collections[id].movies, logging.LogErrorInfo{}
	}
	collectionSetCount = func(_ context.Context, id string) (int, logging.LogErrorInfo) {
		return collections[id].sets, logging.LogErrorInfo{}
	}
	refreshTitleIndex = func(context.Context) logging.LogErrorInfo { return logging.LogErrorInfo{} }
	// willtong93 has Ant-Man's poster
	favoriteImages = func(_ context.Context, id, _ string) ([]autodownload.CollectionImagesPick, logging.LogErrorInfo) {
		if id != "422834" {
			return nil, logging.LogErrorInfo{}
		}
		return []autodownload.CollectionImagesPick{{Set: models.BaseSetInfo{ID: "9", Title: "Ant-Man", Creator: "willtong93"},
			Images: []models.ImageFile{{ID: "p", Type: "collection_poster"}}}}, logging.LogErrorInfo{}
	}

	// Ant-Man and Avatar are all there, Iron Man has one movie, and a movie in no collection
	section := &models.LibrarySection{MediaItems: []models.MediaItem{}}
	for _, id := range []string{"102899", "363088", "640146", "1726", "19995", "76600", "550"} {
		section.MediaItems = append(section.MediaItems, models.MediaItem{TMDB_ID: id, RatingKey: "r" + id, Title: "Movie " + id, LibraryTitle: "Movies", Type: "movie"})
	}
	section.ID, section.Title, section.Type = "1", "Movies", "movie"
	cache.LibraryStore.UpdateSection(section)
	return &n
}

func TestScan(t *testing.T) {
	lookups := fakeMediux(t)
	// A box set with Ant-Man and many others isn't the Ant-Man Collection
	members := []models.MediaItem{}
	for _, id := range []string{"102899", "363088", "1726", "1724", "10195", "24428", "99861"} {
		members = append(members, models.MediaItem{TMDB_ID: id, LibraryTitle: "Movies"})
	}
	cache.CollectionsStore.UpsertCollection(&models.CollectionItem{RatingKey: "mcu", Title: "MCU", LibraryTitle: "Movies", MediaItems: members})

	result, err := scan(context.Background(), &tasks.Handle{})
	if err != nil {
		t.Fatal(err)
	}
	if result.MoviesChecked != 7 || result.Suggestions != 1 {
		t.Errorf("result = %+v, want 7 movies and only Ant-Man", result)
	}
	if *lookups > 7 {
		t.Errorf("%d lookups, want at most one each", *lookups)
	}
	got := Get()
	if got.ScannedAt == nil || len(got.Suggestions) != 1 {
		t.Fatalf("suggestions = %+v", got)
	}
	s := got.Suggestions[0]
	if s.Title != "Ant-Man Collection" || s.LibraryTitle != "Movies" || len(s.Movies) != 3 || s.MovieCount != 3 || s.SetCount != 3 ||
		len(s.Images) != 1 || s.Images[0].Creator != "willtong93" || s.Images[0].Types[0] != "collection_poster" || s.Poster == nil || s.Poster.ID != "p" {
		t.Errorf("suggestion = %+v", s)
	}

	// A cancelled scan keeps the last suggestions
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := scan(cancelled, &tasks.Handle{}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled scan err = %v", err)
	}
	if got := Get(); len(got.Suggestions) != 1 {
		t.Errorf("suggestions = %+v, want the last scan's kept", got.Suggestions)
	}

	// Once the library has a collection with the movies, it isn't suggested
	cache.CollectionsStore.UpsertCollection(&models.CollectionItem{RatingKey: "ant", Title: "Ant-Man", LibraryTitle: "Movies",
		MediaItems: []models.MediaItem{{TMDB_ID: "363088"}, {TMDB_ID: "640146"}}})
	if got := Get(); len(got.Suggestions) != 0 {
		t.Errorf("suggestions = %+v, want none once the collection is there", got.Suggestions)
	}
}

func TestCreate(t *testing.T) {
	fakeMediux(t)
	if _, err := scan(context.Background(), &tasks.Handle{}); err != nil {
		t.Fatal(err)
	}
	created := []string{}
	createCollection = func(_ context.Context, movieTMDBID, libraryTitle, title string) (models.CollectionItem, bool, logging.LogErrorInfo) {
		created = append(created, movieTMDBID+"|"+libraryTitle+"|"+title)
		return models.CollectionItem{RatingKey: "new", Title: title, LibraryTitle: libraryTitle}, true, logging.LogErrorInfo{}
	}
	previousQueue := queueImages
	t.Cleanup(func() { queueImages = previousQueue })
	queued := []string{}
	queueImages = func(_ context.Context, collection models.CollectionItem, collectionID string, picks []autodownload.CollectionImagesPick, source string) (int, logging.LogErrorInfo) {
		queued = append(queued, collection.RatingKey+"|"+collectionID+"|"+picks[0].Set.ID+"|"+source)
		return len(picks), logging.LogErrorInfo{}
	}

	result := create(context.Background(), []Pick{{TMDB_ID: "422834", LibraryTitle: "Movies"}, {TMDB_ID: "87096", LibraryTitle: "Movies"}}, true, &tasks.Handle{})
	if result.Created != 1 || len(created) != 1 || created[0] != "102899|Movies|Ant-Man Collection" {
		t.Errorf("result = %+v, created %v, want only Ant-Man", result, created)
	}
	if result.Images != 1 || len(queued) != 1 || queued[0] != "new|422834|9|"+models.SourceFavoriteCreatorsNewCollection {
		t.Errorf("result = %+v, queued %v, want Ant-Man's poster for the new collection", result, queued)
	}
	if _, found := find("422834", "Movies"); found {
		t.Error("a created collection should stop being suggested")
	}
	if _, err := StartCreate(nil, false); err == nil {
		t.Error("nothing picked should fail")
	}
}
