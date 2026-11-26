package mediux

import (
	"aura/models"
	"testing"
)

func TestGetAllCreatorSets(t *testing.T) {
	creator := `"creator":{"id":"u1","username":"Maker"}`
	fakeAPI(t, map[string]string{
		"/config":      testConfig,
		"/users/maker": `{"data":{"username":"Maker","content":{"sets":{"totalItems":4},"boxsets":{"totalItems":1,"totalPages":1}}}}`,
		"/users/maker/sets": `{"data":[{"kind":"showSet","path":"/users/maker/sets/show-sets/pages/1","totalItems":1,"totalPages":1},
{"kind":"movieSet","path":"/users/maker/sets/movie-sets/pages/1","totalItems":1,"totalPages":1},
{"kind":"collectionSet","path":"/users/maker/sets/collection-sets/pages/1","totalItems":2,"totalPages":1},
{"kind":"gameSet","path":"/users/maker/sets/game-sets/pages/1","totalItems":0,"totalPages":0}]}`,
		"/users/maker/sets/show-sets/pages/1": `{"data":[
{"kind":"showSet","id":1,"title":"Set #1",` + creator + `,"downloadCount":4,"updatedAt":"2026-01-02T00:00:00Z","entity":{"kind":"show","id":100,"title":"Show","year":2020},"seasonNumbers":[1]}]}`,
		"/users/maker/sets/movie-sets/pages/1": `{"data":[
{"kind":"movieSet","id":2,"title":"Movie Set",` + creator + `,"downloadCount":3,"entity":{"kind":"movie","id":200,"title":"Movie","year":2021}}]}`,
		"/users/maker/sets/collection-sets/pages/1": `{"data":[
{"kind":"collectionSet","id":3,"title":"Collection Set",` + creator + `,"entity":{"kind":"collection","id":500,"title":"Collection"},"movieIds":[10,11]},
{"kind":"collectionSet","id":4,"title":"Gone Collection",` + creator + `,"entity":{"kind":"collection","id":501,"title":"Other"}}]}`,
		"/users/maker/boxsets/pages/1": `{"data":[{"kind":"boxset","id":9,"title":"Box",` + creator + `,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}]}`,
		"/boxsets/9": `{"data":{"kind":"boxset","id":9,"title":"Box",` + creator + `,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z","sets":[
{"kind":"showSet","id":1,"title":"Set #1","updatedAt":"2026-03-04T00:00:00Z","show":{"id":100,"title":"Show","year":2020,"poster":{"id":"p1","extension":"jpg"},"seasons":[]}}]}}`,
		"/collection-set/3": `{"data":{"kind":"collectionSet","id":3,"title":"Collection Set",` + creator + `,"collection":{"id":500,"title":"Collection","poster":{"id":"cp","extension":"jpg"},"movies":[
{"id":10,"title":"First","year":2001,"poster":{"id":"c1","extension":"png"}},{"id":11,"title":"Second","year":2003}]}}}`,
		"/movie-set/2": `{"data":{"kind":"movieSet","id":2,"title":"Movie Set",` + creator + `,"movie":{"id":200,"title":"Movie","year":2021,"backdrop":{"id":"b2","extension":"jpg"}}}}`,
	})

	sets, Err := GetAllCreatorSets(testContext(), "Maker")
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(sets.ShowSets) != 1 || len(sets.MovieSets) != 1 || len(sets.CollectionSets) != 1 || len(sets.Boxsets) != 1 {
		t.Fatalf("sets = %+v", sets)
	}
	// The set in the boxset has its images, the movie set gets them later
	show := sets.ShowSets[0]
	if show.Title != "Show (2020) Set" || show.DownloadCount != 4 || len(show.Images) != 1 || show.ItemIDs[0] != "100" {
		t.Errorf("show set = %+v", show)
	}
	movie := sets.MovieSets[0]
	if movie.Images != nil || movie.ItemIDs[0] != "200" {
		t.Errorf("movie set = %+v, want no images yet", movie)
	}
	// The collection set has its movies' IDs and no images yet, the one without movies is left out
	collection := sets.CollectionSets[0]
	if collection.Images != nil || len(collection.ItemIDs) != 2 || collection.CollectionID != "500" || sets.IncludedItems["11"].MediuxInfo.TMDB_ID != "11" {
		t.Errorf("collection set = %+v, want its movies and no images yet", collection)
	}
	boxset := sets.Boxsets[0]
	if boxset.Creator != "Maker" || len(boxset.SetIDs["show"]) != 1 || boxset.DateUpdated.Month() != 3 {
		t.Errorf("boxset = %+v, want its newest set's date", boxset)
	}
	for _, id := range []string{"100", "200", "10"} {
		if _, found := sets.IncludedItems[id]; !found {
			t.Errorf("included item %s missing", id)
		}
	}

	// With its images, only the movies with images, and their info, then the collection's own images
	loadedCollection, items, Err := LoadSetImagesWithItems(testContext(), []models.SetRef{collection})
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if got := loadedCollection[0]; len(got.ItemIDs) != 1 || got.ItemIDs[0] != "10" || len(got.Images) != 2 || items["10"].MediuxInfo.Title != "First" {
		t.Errorf("loaded collection set = %+v, items = %+v", got, items)
	} else if own := got.Images[1]; own.Type != "collection_poster" || own.ItemTMDB_ID != "" || got.CollectionID != "500" {
		t.Errorf("collection image = %+v, collection = %q", own, got.CollectionID)
	}

	loaded, Err := LoadSetImages(testContext(), []models.SetRef{movie, show,
		{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "404", Type: "movie"}}}})
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(loaded[0].Images) != 1 || loaded[0].Images[0].Type != "backdrop" || len(loaded[1].Images) != 1 {
		t.Errorf("loaded = %+v", loaded)
	}
	// A set that's gone has no images
	if loaded[2].Images == nil || len(loaded[2].Images) != 0 {
		t.Errorf("gone set images = %+v, want none", loaded[2].Images)
	}
}

func TestGetAllCreatorSetsForACreatorMediuxDoesntHave(t *testing.T) {
	fakeAPI(t, map[string]string{"/config": testConfig})
	if _, Err := GetAllCreatorSets(testContext(), "nobody"); Err.Message == "" || Err.Help == "" {
		t.Errorf("error = %+v, want not found", Err)
	}
}
