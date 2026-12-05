package mediux

import (
	"slices"
	"testing"
)

func TestGetCollectionSetMovies(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config": testConfig,
		"/collection-set/1": `{"data":{"kind":"collectionSet","id":1,"title":"Set","creator":{"id":"c1","username":"a"},
"createdAt":"2026-10-16T09:48:21.000Z","updatedAt":"2026-10-29T21:37:01.000Z",
"collection":{"id":10,"title":"Collection","poster":null,"backdrop":{"id":"cb","extension":"jpg"},"movies":[
{"id":11,"title":"One","poster":null,"backdrop":null},
{"id":12,"title":"Two","poster":{"id":"p12","extension":"jpg"},"backdrop":null}]}}}`,
		"/collection-set/2": `{"data":{"kind":"collectionSet","id":2,"title":"Set","creator":{"id":"c1","username":"a"},
"createdAt":"2026-10-16T09:48:21.000Z","updatedAt":"2026-10-29T21:37:01.000Z",
"collection":{"id":10,"title":"Collection","poster":{"id":"cp","extension":"jpg"},"backdrop":null,"movies":[]}}}`,
	})

	// Only the movies with images, and a movie's poster before the collection's backdrop
	movieIDs, cover, Err := GetCollectionSetMovies(testContext(), "1")
	if Err.Message != "" || !slices.Equal(movieIDs, []string{"12"}) || cover == nil || cover.ID != "p12" {
		t.Errorf("movies = %v, cover = %+v, %s", movieIDs, cover, Err.Message)
	}
	// Only the collection's own images
	movieIDs, cover, Err = GetCollectionSetMovies(testContext(), "2")
	if Err.Message != "" || len(movieIDs) != 0 || cover == nil || cover.ID != "cp" {
		t.Errorf("movies = %v, cover = %+v, %s", movieIDs, cover, Err.Message)
	}
	if _, _, Err = GetCollectionSetMovies(testContext(), "3"); Err.Message == "" {
		t.Error("a missing set should be an error")
	}
}
