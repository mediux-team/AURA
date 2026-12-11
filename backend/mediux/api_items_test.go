package mediux

import (
	"aura/cache"
	"aura/models"
	"encoding/json"
	"testing"
)

func TestGetShowItemSets(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config": testConfig,
		"/shows/100/sets": `{"data":[
{"id":2,"title":"Set #2","creator":{"id":"a","username":"second"},"downloadCount":5},
{"id":1,"title":"Mine","creator":{"id":"b","username":"first"},"downloadCount":9},
{"id":3,"title":"Gone","creator":{"id":"c","username":"third"},"downloadCount":1}]}`,
		"/show-set/1": `{"data":{"kind":"showSet","id":1,"title":"Mine","creator":{"id":"b","username":"first"},"downloadCount":9,
"show":{"id":100,"title":"Show","year":2020,"poster":{"id":"p1","extension":"jpg"},"seasons":[]}}}`,
		"/show-set/2": `{"data":{"kind":"showSet","id":2,"title":"Set #2","creator":{"id":"a","username":"second"},"downloadCount":5,
"show":{"id":100,"title":"Show","year":2020,"backdrop":{"id":"b2","extension":"png"},"seasons":[]}}}`,
		"/shows/100": `{"data":{"kind":"show","id":100,"title":"Show","year":2020,"status":"returningSeries","firstAirDate":"2020-01-02",
"externalIds":{"imdb":"tt1","tvdb":"55","trakt":"123"},"metadataImages":{"poster":{"id":"m1","extension":"avif"},"backdrop":null}}}`,
	})

	sets, included, Err := GetShowItemSets(testContext(), "100", "Series", "")
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// In MediUX's order, the set that's gone is left out
	if len(sets) != 2 || sets[0].ID != "2" || sets[1].ID != "1" || sets[0].Title != "Show (2020) Set" || sets[1].Title != "Mine" {
		t.Fatalf("sets = %+v", sets)
	}
	if sets[0].DownloadCount != 5 || sets[0].Images[0].Type != "backdrop" || sets[0].Images[0].Extension != "png" {
		t.Errorf("first set = %+v", sets[0])
	}
	info := included["100"].MediuxInfo
	if info.Status != "Returning Series" || info.ReleaseDate != "2020-01-02" || info.TvdbID != "55" || info.ImdbID != "tt1" ||
		info.PosterURL != "https://img.mediux.io/metadata/original/m1.avif" || info.BackdropURL != "" {
		t.Errorf("show info = %+v", info)
	}
}

func TestGetItemSetsForATitleMediuxDoesntHave(t *testing.T) {
	fakeAPI(t, map[string]string{"/config": testConfig})

	sets, _, Err := GetShowItemSets(testContext(), "404", "Series", "")
	if Err.Message != "" || len(sets) != 0 {
		t.Errorf("show sets = %+v, %q, want none without an error", sets, Err.Message)
	}
	setItems := map[string]models.IncludedItem{}
	if sets, Err := GetMovieItemSets(testContext(), "404", "Movies", "", &setItems); Err.Message != "" || len(sets) != 0 {
		t.Errorf("movie sets = %+v, %q, want none without an error", sets, Err.Message)
	}
}

const testCollectionMovie = `{"data":{"kind":"movie","id":10,"title":"First","year":2001,"status":"released","releaseDate":"2001-05-06",
"externalIds":{},"metadataImages":{},
"collection":{"id":500,"title":"The Collection","movies":[{"id":10,"title":"First","year":2001,"releaseDate":"2001-05-06"},{"id":11,"title":"Second","year":2003,"releaseDate":"2003-07-08"}]}}}`

func TestGetMovieItemCollectionSets(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config":               testConfig,
		"/movies/10":            testCollectionMovie,
		"/collections/500/sets": `{"data":[{"id":7,"title":"Set #7","creator":{"id":"a","username":"maker"}},{"id":8,"title":"Other","creator":{"id":"b","username":"other"}}]}`,
		"/collection-set/7": `{"data":{"kind":"collectionSet","id":7,"title":"Set #7","creator":{"id":"a","username":"maker"},
"collection":{"id":500,"title":"The Collection","poster":{"id":"cp","extension":"jpg"},
"movies":[{"id":10,"title":"First","year":2001,"poster":{"id":"p10","extension":"jpg"}},{"id":11,"title":"Second","year":2003,"poster":{"id":"p11","extension":"jpg"}}]}}}`,
		"/collection-set/8": `{"data":{"kind":"collectionSet","id":8,"title":"Other","creator":{"id":"b","username":"other"},
"collection":{"id":500,"title":"The Collection","movies":[{"id":11,"title":"Second","year":2003,"poster":{"id":"o11","extension":"jpg"}}]}}}`,
	})

	setItems := map[string]models.IncludedItem{}
	sets, Err := GetMovieItemCollectionSets(testContext(), "10", "Movies", "", &setItems)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// Only the set with images for the movie, with the collection's own poster
	if len(sets) != 1 || sets[0].ID != "7" || sets[0].Title != "The Collection Set" || len(sets[0].ItemIDs) != 2 || len(sets[0].Images) != 3 {
		t.Fatalf("sets = %+v", sets)
	}
	own := sets[0].Images[2]
	if own.Type != "collection_poster" || own.ItemTMDB_ID != "" {
		t.Errorf("collection poster = %+v, want no item", own)
	}
	if setItems["11"].MediuxInfo.ReleaseDate != "2003-07-08" || setItems["10"].MediuxInfo.Status != "Released" {
		t.Errorf("set items = %+v", setItems)
	}
	if sets[0].NewCollection != nil {
		t.Errorf("new collection = %+v, want none without the movies in the library", sets[0].NewCollection)
	}
}

func TestGetMovieItemCollectionSetsNewCollection(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config":               testConfig,
		"/movies/10":            testCollectionMovie,
		"/collections/500/sets": `{"data":[{"id":7,"title":"Set #7","creator":{"id":"a","username":"maker"}}]}`,
		"/collection-set/7": `{"data":{"kind":"collectionSet","id":7,"title":"Set #7","creator":{"id":"a","username":"maker"},
"collection":{"id":500,"title":"The Collection","poster":{"id":"cp","extension":"jpg"},
"movies":[{"id":10,"title":"First","year":2001,"poster":{"id":"p10","extension":"jpg"}}]}}}`,
		"/collections/500": `{"data":{"kind":"collection","id":500,"title":"The Collection","overview":" Both movies. ","movies":[{"id":10,"title":"First"},{"id":11,"title":"Second"}]}}`,
	})
	section := &models.LibrarySection{MediaItems: []models.MediaItem{
		{TMDB_ID: "10", Title: "First", Year: 2001, LibraryTitle: "Movies", RatingKey: "r10"},
		{TMDB_ID: "11", Title: "Second", Year: 2003, LibraryTitle: "Movies", RatingKey: "r11"},
	}}
	section.Title = "Movies"
	cache.LibraryStore.UpdateSection(section)
	t.Cleanup(cache.LibraryStore.ClearAllSections)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)

	// Without a media server collection, the set offers to create one with the library's movies
	setItems := map[string]models.IncludedItem{}
	sets, Err := GetMovieItemCollectionSets(testContext(), "10", "Movies", "", &setItems)
	if Err.Message != "" || len(sets) != 1 {
		t.Fatalf("sets = %+v, %q", sets, Err.Message)
	}
	created := sets[0].NewCollection
	if created == nil || created.TMDB_ID != "500" || created.Title != "The Collection" || created.LibraryTitle != "Movies" ||
		len(created.Movies) != 2 || created.Movies[1].RatingKey != "r11" || sets[0].Collection != nil {
		t.Fatalf("new collection = %+v", created)
	}

	if id, movies, Err := MovieCollection(testContext(), "10"); Err.Message != "" || id != "500" || len(movies) != 2 || movies[1] != "11" {
		t.Errorf("movie collection = %q %v %q", id, movies, Err.Message)
	}

	if movies, Err := CollectionMovieIDs(testContext(), "500"); Err.Message != "" || len(movies) != 2 || movies[0] != "10" {
		t.Errorf("collection movies = %v %q", movies, Err.Message)
	}
	if title, movies, Err := CollectionInfo(testContext(), "500"); Err.Message != "" || title != "The Collection" || len(movies) != 2 {
		t.Errorf("collection info = %q %v %q", title, movies, Err.Message)
	}
	if overview, Err := CollectionOverview(testContext(), "500"); Err.Message != "" || overview != "Both movies." {
		t.Errorf("collection overview = %q %q", overview, Err.Message)
	}

	// With one, the set uses it and offers none
	cache.CollectionsStore.SetAllCollections([]models.CollectionItem{{RatingKey: "c1", Title: "Mine", LibraryTitle: "Movies",
		MediaItems: []models.MediaItem{{TMDB_ID: "10"}}}})
	sets, _ = GetMovieItemCollectionSets(testContext(), "10", "Movies", "", &setItems)
	if len(sets) != 1 || sets[0].NewCollection != nil || sets[0].Collection == nil || sets[0].Collection.RatingKey != "c1" {
		t.Errorf("with a collection = %+v %+v", sets[0].Collection, sets[0].NewCollection)
	}
}

func TestGetCollectionImagesByMovieTMDBIDs(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config":               testConfig,
		"/movies/10":            testCollectionMovie,
		"/collections/500/sets": `{"data":[{"id":7,"title":"Set #7","creator":{"id":"a","username":"maker"}}]}`,
		"/collection-set/7": `{"data":{"kind":"collectionSet","id":7,"title":"Set #7","creator":{"id":"a","username":"maker"},
"collection":{"id":500,"title":"The Collection","poster":{"id":"cp","extension":"jpg"},"backdrop":{"id":"cb","extension":"jpg"},"movies":[]}}}`,
	})

	// A movie MediUX doesn't have is skipped
	sets, collectionID, Err := GetCollectionImagesByMovieTMDBIDs(testContext(), []string{"99", "10"})
	if Err.Message != "" || collectionID != "500" || len(sets) != 1 || len(sets[0].Images) != 2 || sets[0].Images[0].ItemTMDB_ID != "500" || sets[0].ItemIDs[0] != "10" {
		t.Fatalf("sets = %+v, %q", sets, Err.Message)
	}
	byID, Err := GetCollectionImagesByTMDBID(testContext(), "500")
	if Err.Message != "" || len(byID) != 1 || byID[0].Images[1].Type != "collection_backdrop" {
		t.Errorf("by collection ID = %+v, %q", byID, Err.Message)
	}
	if none, Err := GetCollectionImagesByTMDBID(testContext(), "404"); Err.Message != "" || len(none) != 0 {
		t.Errorf("a collection MediUX doesn't have = %+v, %q, want no sets and no error", none, Err.Message)
	}
}

func TestAccentColor(t *testing.T) {
	for raw, want := range map[string]string{
		`{"id":"b","extension":"jpg","accent":{"color":"#E05A3B"}}`: "#e05a3b",
		`{"id":"b","extension":"jpg","accent":null}`:                "",
		`{"id":"b","extension":"jpg"}`:                              "",
		`{"id":"b","extension":"jpg","accent":{"color":"red;x"}}`:   "",
		`null`: "",
	} {
		var image *apiImage
		if err := json.Unmarshal([]byte(raw), &image); err != nil {
			t.Fatal(err)
		}
		if got := accentColor(image); got != want {
			t.Errorf("accentColor(%s) = %q, want %q", raw, got, want)
		}
	}
}

func TestStatusName(t *testing.T) {
	for status, want := range map[string]string{"returningSeries": "Returning Series", "ended": "Ended", "postProduction": "Post Production", "": ""} {
		if got := statusName(status); got != want {
			t.Errorf("statusName(%q) = %q, want %q", status, got, want)
		}
	}
}

func TestGetMovieAndCollectionSets(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config":               testConfig,
		"/movies/10":            testCollectionMovie,
		"/movies/10/sets":       `{"data":[{"id":3,"title":"Movie Set","creator":{"id":"c","username":"third"}}]}`,
		"/movie-set/3":          `{"data":{"kind":"movieSet","id":3,"title":"Movie Set","creator":{"id":"c","username":"third"},"movie":{"id":10,"title":"First","year":2001,"poster":{"id":"m10","extension":"jpg"}}}}`,
		"/collections/500/sets": `{"data":[{"id":7,"title":"Set #7","creator":{"id":"a","username":"maker"}}]}`,
		"/collection-set/7": `{"data":{"kind":"collectionSet","id":7,"title":"Set #7","creator":{"id":"a","username":"maker"},
"collection":{"id":500,"title":"The Collection","movies":[{"id":10,"title":"First","year":2001,"poster":{"id":"p10","extension":"jpg"}},{"id":11,"title":"Second","year":2003,"poster":{"id":"p11","extension":"jpg"}}]}}}`,
	})

	movieSets, movieErr, collectionSets, collectionErr, items := GetMovieAndCollectionSets(testContext(), "10", "Movies", "")
	if movieErr.Message != "" || collectionErr.Message != "" {
		t.Fatal(movieErr.Message, collectionErr.Message)
	}
	if len(movieSets) != 1 || movieSets[0].ID != "3" || len(collectionSets) != 1 || collectionSets[0].ID != "7" {
		t.Fatalf("movie sets = %+v, collection sets = %+v", movieSets, collectionSets)
	}
	// Both fill in the movie, the collection adds its other movie
	if items["10"].MediuxInfo.Status != "Released" || items["11"].MediuxInfo.ReleaseDate != "2003-07-08" {
		t.Errorf("items = %+v", items)
	}
}
