package mediux

import (
	"testing"
	"time"
)

func TestGetChangedSets(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/feeds/media-sets": `{"data":[
{"kind":"showSet","id":3,"title":"Set #3","creator":{"id":"c1","username":"willtong93"},"updatedAt":"2026-11-20T10:00:00.000Z","entity":{"kind":"show","id":1}},
{"kind":"gameSet","id":4,"title":"Set #4","creator":{"id":"c1","username":"willtong93"},"updatedAt":"2026-11-20T09:00:00.000Z","entity":{"kind":"game","id":1}}],
"meta":{"date":"2026-11-20","totalItems":2,"truncated":false,"previous":"/feeds/media-sets/2026-11-19","next":null}}`,
		"/feeds/media-sets/2026-11-19": `{"data":[
{"kind":"movieSet","id":2,"title":"Set #2","creator":{"id":"c2","username":"sim_cubed"},"updatedAt":"2026-11-19T20:00:00.000Z","entity":{"kind":"movie","id":2}},
{"kind":"collectionSet","id":1,"title":"Set #1","creator":{"id":"c2","username":"sim_cubed"},"updatedAt":"2026-11-19T08:00:00.000Z","entity":{"kind":"collection","id":3}}],
"meta":{"date":"2026-11-19","totalItems":2,"truncated":true,"previous":"/feeds/media-sets/2026-11-18","next":"/feeds/media-sets/2026-11-20"}}`,
	})

	sets, truncated, Err := GetChangedSets(testContext(), time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC))
	if Err.Message != "" {
		t.Fatalf("GetChangedSets() error = %s", Err.Message)
	}
	if !truncated {
		t.Error("truncated = false, want true")
	}
	// The day before since isn't read, and the game set and the set from before since are left out
	if len(sets) != 2 || sets[0].ID != "3" || sets[0].Type != "show" || sets[1].ID != "2" || sets[1].Type != "movie" {
		t.Fatalf("sets = %+v, want sets 3 and 2", sets)
	}
	if sets[0].Creator != "willtong93" || !sets[0].UpdatedAt.Equal(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("sets[0] = %+v", sets[0])
	}
	// The item the set is for
	if sets[0].ItemTMDB_ID != "1" || sets[1].ItemTMDB_ID != "2" {
		t.Errorf("item TMDB IDs = %q and %q, want 1 and 2", sets[0].ItemTMDB_ID, sets[1].ItemTMDB_ID)
	}
}

func TestGetChangedSetsStopsAtTheOldestDay(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/feeds/media-sets": `{"data":[],"meta":{"date":"2026-11-20","totalItems":0,"truncated":false,"previous":null,"next":null}}`,
	})

	sets, _, Err := GetChangedSets(testContext(), time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC))
	if Err.Message != "" || len(sets) != 0 {
		t.Fatalf("GetChangedSets() = %+v, %s", sets, Err.Message)
	}
}
