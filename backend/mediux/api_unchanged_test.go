package mediux

import (
	"aura/cache"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// unchangedServer serves movie 1's details, sets and set 7, counting the requests. Each answers 304 to its ETag.
func unchangedServer(t *testing.T) *atomic.Int32 {
	t.Helper()
	useKeptResponses(t)
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	var requests atomic.Int32
	bodies := map[string]string{
		"/movies/1":      `{"data":{"id":1,"title":"Movie"}}`,
		"/movies/1/sets": `{"data":[{"id":7}]}`,
		"/movie-set/7":   `{"data":{"kind":"movieSet","id":7,"movie":{"id":1}}}`,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		body, found := bodies[r.URL.Path]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		etag := `"` + r.URL.Path + `"`
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() {
		APIURL = previousURL
		cache.MediuxItems.StoreMediuxItems(nil, false)
		titleIndex.Lock()
		titleIndex.lastRead = time.Time{}
		titleIndex.Unlock()
	})
	return &requests
}

// indexSays sets movie 1's dates in the title index, read just now
func indexSays(updatedAt, artworkUpdatedAt string) {
	cache.MediuxItems.StoreMediuxItems(map[string]map[string]cache.MediuxTitle{
		"movie": {"1": {UpdatedAt: updatedAt, ArtworkUpdatedAt: artworkUpdatedAt}},
	}, true)
	titleIndex.Lock()
	titleIndex.lastRead = time.Now()
	titleIndex.Unlock()
}

func TestUnchangedTitlesAreReused(t *testing.T) {
	requests := unchangedServer(t)
	indexSays("d1", "a1")
	paths := []string{"/movies/1", "/movies/1/sets", "/movie-set/7"}
	for _, path := range paths {
		if _, Err := getAPI(testContext(), path, nil, nil); Err.Message != "" {
			t.Fatalf("%s: %s", path, Err.Message)
		}
	}

	// A background job uses the kept copies
	reuse := ReuseUnchanged(testContext())
	for _, path := range paths {
		_, _ = getAPI(reuse, path, nil, nil)
	}
	if requests.Load() != 3 {
		t.Errorf("%d requests, want the 3 first ones only", requests.Load())
	}

	// Pages still ask MediUX
	_, _ = getAPI(testContext(), "/movies/1/sets", nil, nil)
	if requests.Load() != 4 {
		t.Errorf("%d requests, want a page to ask again", requests.Load())
	}

	// New artwork asks again for the sets and the set, not the details
	indexSays("d1", "a2")
	for _, path := range paths {
		_, _ = getAPI(reuse, path, nil, nil)
	}
	if requests.Load() != 6 {
		t.Errorf("%d requests after new artwork, want 6", requests.Load())
	}
	// Then they're reused again
	for _, path := range paths {
		_, _ = getAPI(reuse, path, nil, nil)
	}
	if requests.Load() != 6 {
		t.Errorf("%d requests, want the 304s restamped and reused", requests.Load())
	}
}

func TestOldTitleIndexIsNotTrusted(t *testing.T) {
	requests := unchangedServer(t)
	indexSays("d1", "a1")
	_, _ = getAPI(testContext(), "/movies/1/sets", nil, nil)

	titleIndex.Lock()
	titleIndex.lastRead = time.Now().Add(-3 * time.Hour)
	titleIndex.Unlock()
	_, _ = getAPI(ReuseUnchanged(testContext()), "/movies/1/sets", nil, nil)
	if requests.Load() != 2 {
		t.Errorf("%d requests, want MediUX asked with an old index", requests.Load())
	}
}

func TestTitleVersion(t *testing.T) {
	t.Cleanup(func() { cache.MediuxItems.StoreMediuxItems(nil, false) })
	cache.MediuxItems.StoreMediuxItems(map[string]map[string]cache.MediuxTitle{
		"movie":      {"1": {UpdatedAt: "d", ArtworkUpdatedAt: "a"}},
		"show":       {"2": {ArtworkUpdatedAt: "s"}},
		"collection": {"3": {ArtworkUpdatedAt: "c"}},
	}, true)
	for _, test := range []struct{ path, body, want string }{
		{"/movies/1", "", "details d"},
		{"/movies/1/sets", "", "artwork a"},
		{"/movies/9/sets", "", ""},
		{"/shows/2", "", ""}, // No details date
		{"/show-set/5", `{"data":{"show":{"id":2}}}`, "artwork s"},
		{"/collection-set/6", `{"data":{"collection":{"id":3}}}`, "artwork c"},
		{"/movie-set/7", `{"data":{"show":{"id":2}}}`, ""},
		{"/movies/chunks/0", "", ""},
	} {
		if got := titleVersion(test.path, []byte(test.body)); got != test.want {
			t.Errorf("%s = %q, want %q", test.path, got, test.want)
		}
	}
}

func TestChunkWithNewItemCountIsReadAgain(t *testing.T) {
	useKeptResponses(t)
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	var chunkReads atomic.Int32
	count := "2"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"`+r.URL.Path+count+`"`)
		if r.URL.Path == "/users" {
			_, _ = w.Write([]byte(`{"data":[{"path":"/users/chunks/a","updatedAt":"1","itemCount":` + count + `}]}`))
			return
		}
		chunkReads.Add(1)
		_, _ = w.Write([]byte(`{"data":["a"]}`))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })

	read := func() { _, _ = readIndex(testContext(), "/users", func([]string) {}) }
	read()
	read()
	count = "3"
	read()
	if chunkReads.Load() != 2 {
		t.Errorf("chunk read %d times, want again only when itemCount changed", chunkReads.Load())
	}
}

func TestChunkKeptBeforeTheIndexFixIsReadAgainOnce(t *testing.T) {
	useKeptResponses(t)
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	var chunkReads, notModified atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users" {
			_, _ = w.Write([]byte(`{"data":[{"path":"/users/chunks/a","updatedAt":"1","itemCount":2}]}`))
			return
		}
		chunkReads.Add(1)
		w.Header().Set("ETag", `"a"`)
		if r.Header.Get("If-None-Match") == `"a"` {
			notModified.Add(1)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte(`{"data":["a"]}`))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })

	// Kept with the same updatedAt and itemCount, before MediUX fixed the index
	cacheResponse("/users/chunks/a", cachedResponse{etag: `"a"`, body: []byte(`{"data":["a"]}`), version: "1|2"})

	read := func() { _, _ = readIndex(testContext(), "/users", func([]string) {}) }
	read()
	read()
	if chunkReads.Load() != 1 || notModified.Load() != 1 {
		t.Errorf("chunk read %d times (%d not modified), want once with its ETag", chunkReads.Load(), notModified.Load())
	}
}
