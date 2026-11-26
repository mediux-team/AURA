package creator

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"sync/atomic"
	"testing"
	"time"
)

// collectionSet is a set for movies 10 and 11 of TMDB collection 500, with the collection's poster
func collectionSet(id string, items ...string) models.SetRef {
	s := set(id, "Matrix Collection Set", time.Time{}, items...)
	s.Type, s.CollectionID = "collection", "500"
	s.Images = []models.ImageFile{{ID: id + "-movie", Type: "poster", ItemTMDB_ID: items[0]}, {ID: id + "-own", Type: "collection_poster"}}
	return s
}

func TestWithCollections(t *testing.T) {
	previous := collectionInfo
	t.Cleanup(func() {
		collectionInfo = previous
		cache.CollectionsStore.ClearAllCollections()
	})
	var lookups atomic.Int32
	collectionInfo = func(ctx context.Context, id string) (string, []string, logging.LogErrorInfo) {
		lookups.Add(1)
		if id != "500" {
			return "", nil, logging.LogErrorInfo{Message: "not found"}
		}
		return "The Matrix Collection", []string{"10", "11", "12"}, logging.LogErrorInfo{}
	}
	lib := library{title: "Movies", kind: "movie", movies: map[string]models.MediaItem{
		"10": {TMDB_ID: "10", Title: "The Matrix", Year: 1999, RatingKey: "m10", LibraryTitle: "Movies"},
		"11": {TMDB_ID: "11", Title: "The Matrix Reloaded", Year: 2003, RatingKey: "m11", LibraryTitle: "Movies"},
	}}

	// Without the collection, the one to create has the library's movies from the TMDB collection
	noOwnImages := collectionSet("plain", "10")
	noOwnImages.Images = noOwnImages.Images[:1]
	gone := collectionSet("gone", "10")
	gone.CollectionID = "501"
	sets := []models.SetRef{collectionSet("c", "10"), noOwnImages, collectionSet("elsewhere", "99"), gone}
	withCollections(testContext(), sets, lib)
	created := sets[0].NewCollection
	if created == nil || created.TMDB_ID != "500" || created.Title != "The Matrix Collection" || created.LibraryTitle != "Movies" ||
		len(created.Movies) != 2 || created.Movies[1].RatingKey != "m11" || created.Movies[1].Year != 2003 || sets[0].Collection != nil {
		t.Errorf("new collection = %+v", created)
	}
	for _, s := range sets[1:] {
		if s.NewCollection != nil || s.Collection != nil {
			t.Errorf("set %s = %+v, want no collection", s.ID, s)
		}
	}

	// With it, the set uses it without asking MediUX
	cache.CollectionsStore.SetAllCollections([]models.CollectionItem{{RatingKey: "k1", Title: "Matrix", LibraryTitle: "Movies", TMDB_ID: "500",
		MediaItems: []models.MediaItem{{TMDB_ID: "10"}}}})
	lookups.Store(0)
	sets = []models.SetRef{collectionSet("c", "10")}
	withCollections(testContext(), sets, lib)
	if sets[0].Collection == nil || sets[0].Collection.RatingKey != "k1" || sets[0].NewCollection != nil || lookups.Load() != 0 {
		t.Errorf("set = %+v, lookups = %d", sets[0], lookups.Load())
	}
}

func TestFindGivesCollectionSetsTheirCollection(t *testing.T) {
	store, _ := setupCreator(t)
	previous := collectionInfo
	t.Cleanup(func() { collectionInfo = previous })
	collectionInfo = func(ctx context.Context, id string) (string, []string, logging.LogErrorInfo) {
		return "The Matrix Collection", []string{"10", "11"}, logging.LogErrorInfo{}
	}
	loadSetImages = func(ctx context.Context, list []models.SetRef) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
		for i := range list {
			list[i].Images = []models.ImageFile{{Type: "poster", ItemTMDB_ID: "10"}, {Type: "collection_poster"}}
			list[i].CollectionID = "500"
		}
		return list, nil, logging.LogErrorInfo{}
	}

	result, Err := Find(testContext(), store, Query{Username: "creator", Library: "Movies", Tab: TabCollectionSets})
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(result.Sets) != 1 || result.Sets[0].NewCollection == nil || len(result.Sets[0].NewCollection.Movies) != 2 {
		t.Errorf("sets = %+v", result.Sets)
	}
}
