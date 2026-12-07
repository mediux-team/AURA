package mediux

import (
	"aura/cache"
	"aura/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// titleIndexServer serves the movies, shows and collections indexes, with movie 1 and show 2 having sets.
// The chunks named in missing answer 404, and every other request is counted.
func titleIndexServer(t *testing.T, missing ...string) *atomic.Int32 {
	t.Helper()
	useKeptResponses(t)
	var other atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		family, chunk, isChunk := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/chunks/")
		switch {
		case !isChunk && family == "movies":
			_, _ = w.Write([]byte(`{"data":[{"path":"/movies/chunks/0","updatedAt":"1"},{"path":"/movies/chunks/1","updatedAt":"1"}]}`))
		case !isChunk && (family == "shows" || family == "collections"):
			_, _ = w.Write([]byte(`{"data":[{"path":"/` + family + `/chunks/0","updatedAt":"1"}]}`))
		case isChunk && strings.Contains(strings.Join(missing, ","), family+"/"+chunk):
			w.WriteHeader(http.StatusNotFound)
		case isChunk && family == "movies" && chunk == "1":
			_, _ = w.Write([]byte(`{"data":[{"id":5,"hasSets":true}]}`))
		case isChunk && family == "movies":
			_, _ = w.Write([]byte(`{"data":[{"id":1,"hasSets":true},{"id":3,"hasSets":false}]}`))
		case isChunk && family == "shows":
			_, _ = w.Write([]byte(`{"data":[{"id":2,"hasSets":true}]}`))
		case isChunk:
			_, _ = w.Write([]byte(`{"data":[]}`))
		default:
			other.Add(1)
			_, _ = w.Write([]byte(`{"data":[]}`))
		}
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() {
		APIURL = previousURL
		cache.MediuxItems.StoreMediuxItems(nil, false)
		titleIndex.Lock()
		titleIndex.nextRead = time.Time{}
		titleIndex.Unlock()
	})
	return &other
}

func TestTitlesWithoutSetsAreNotAsked(t *testing.T) {
	requests := titleIndexServer(t)
	if _, Err := loadTitleIndex(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if !cache.MediuxItems.CheckItemExists("movie", "1") || !cache.MediuxItems.CheckItemExists("show", "2") {
		t.Fatal("the titles with sets weren't kept")
	}

	// Movie 3 and collection 4 have no sets, so MediUX isn't asked
	for _, title := range []struct{ family, id string }{{"movies", "3"}, {"collections", "4"}} {
		if sets, Err := getTitleSets(testContext(), title.family, title.id); Err.Message != "" || len(sets) != 0 {
			t.Errorf("%s %s = %v, %q", title.family, title.id, sets, Err.Message)
		}
	}
	if requests.Load() != 0 {
		t.Errorf("%d requests for titles without sets", requests.Load())
	}
	if _, Err := getTitleSets(testContext(), "movies", "1"); Err.Message != "" || requests.Load() != 1 {
		t.Errorf("movie with sets = %q after %d requests, want 1", Err.Message, requests.Load())
	}
}

func TestSkippedChunkAsksForEveryTitle(t *testing.T) {
	requests := titleIndexServer(t, "movies/1")
	if _, Err := loadTitleIndex(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// Movie 3 may be in the missing chunk, so MediUX is asked
	if _, Err := getTitleSets(testContext(), "movies", "3"); Err.Message != "" || requests.Load() != 1 {
		t.Errorf("= %q after %d requests, want MediUX asked", Err.Message, requests.Load())
	}
}

func TestHasNoSetsOnlyWithTheWholeIndex(t *testing.T) {
	t.Cleanup(func() { cache.MediuxItems.StoreMediuxItems(nil, false) })
	withSets := map[string][]models.MediuxContentID{"movie": {{ID: "1"}}}

	cache.MediuxItems.StoreMediuxItems(withSets, false)
	if cache.MediuxItems.HasNoSets("movie", "2") {
		t.Error("a title missing from part of the index has no sets")
	}
	cache.MediuxItems.StoreMediuxItems(withSets, true)
	if !cache.MediuxItems.HasNoSets("movie", "2") || cache.MediuxItems.HasNoSets("movie", "1") || cache.MediuxItems.HasNoSets("show", "2") {
		t.Error("with the whole index, only movie 2 has no sets")
	}
}

func TestOldTitleIndexIsReadAgain(t *testing.T) {
	titleIndexServer(t)
	// Not before aura reads it at startup
	refreshTitleIndexWhenOld()
	if cache.MediuxItems.CheckItemExists("movie", "1") {
		t.Fatal("read before startup")
	}

	titleIndex.Lock()
	titleIndex.nextRead = time.Now().Add(-time.Second)
	titleIndex.Unlock()
	refreshTitleIndexWhenOld()
	deadline := time.Now().Add(5 * time.Second)
	for !cache.MediuxItems.CheckItemExists("movie", "1") && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	titleIndex.Lock()
	next, reading := titleIndex.nextRead, titleIndex.reading
	titleIndex.Unlock()
	if !cache.MediuxItems.CheckItemExists("movie", "1") || time.Until(next) < titleIndexMaxAge-10*time.Second {
		t.Errorf("not read again, next read %v", next)
	}
	for reading && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		titleIndex.Lock()
		reading = titleIndex.reading
		titleIndex.Unlock()
	}
}
