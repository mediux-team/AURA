package mediux

import (
	"aura/database"
	"aura/logging"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// useKeptResponses keeps responses in a map instead of the database
func useKeptResponses(t *testing.T) map[string]database.MediuxResponse {
	t.Helper()
	var mu sync.Mutex
	kept := map[string]database.MediuxResponse{}
	previous := struct {
		get  func(context.Context, string) (database.MediuxResponse, bool, logging.LogErrorInfo)
		save func(context.Context, []database.MediuxResponse, []string) logging.LogErrorInfo
		trim func(context.Context, int64) (int, logging.LogErrorInfo)
	}{getKeptResponse, saveKeptResponses, trimKeptResponses}
	t.Cleanup(func() {
		getKeptResponse, saveKeptResponses, trimKeptResponses = previous.get, previous.save, previous.trim
		keepQueue.Lock()
		if keepQueue.timer != nil {
			keepQueue.timer.Stop()
			keepQueue.timer = nil
		}
		keepQueue.saves, keepQueue.used = map[string]cachedResponse{}, map[string]bool{}
		keepQueue.Unlock()
	})
	getKeptResponse = func(_ context.Context, url string) (database.MediuxResponse, bool, logging.LogErrorInfo) {
		mu.Lock()
		defer mu.Unlock()
		response, found := kept[url]
		return response, found, logging.LogErrorInfo{}
	}
	saveKeptResponses = func(_ context.Context, responses []database.MediuxResponse, _ []string) logging.LogErrorInfo {
		mu.Lock()
		defer mu.Unlock()
		for _, response := range responses {
			kept[response.URL] = response
		}
		return logging.LogErrorInfo{}
	}
	trimKeptResponses = func(context.Context, int64) (int, logging.LogErrorInfo) { return 0, logging.LogErrorInfo{} }
	return kept
}

// etagServer answers with the path's ETag, and 304 when it's sent back. It counts the requests and the 304s.
func etagServer(t *testing.T, body func(path string) string) (requests, notModified *int) {
	t.Helper()
	requests, notModified = new(int), new(int)
	var mu sync.Mutex
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		*requests++
		etag := `"` + r.URL.Path + `-` + body(r.URL.Path) + `"`
		w.Header().Set("ETag", etag)
		if r.Header.Get("If-None-Match") == etag {
			*notModified++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte(`{"data":"` + body(r.URL.Path) + `"}`))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	return requests, notModified
}

func TestKeptResponsesAfterARestart(t *testing.T) {
	kept := useKeptResponses(t)
	requests, notModified := etagServer(t, func(string) string { return "first" })

	var data string
	if _, Err := getAPI(testContext(), "/shows/1", &data, nil); Err.Message != "" || data != "first" {
		t.Fatalf("data = %q, %s", data, Err.Message)
	}
	flushKeptResponses(testContext())
	saved, found := kept[APIURL+"/shows/1"]
	if !found || !strings.Contains(saved.ETag, "first") {
		t.Fatalf("kept = %+v, want the response and its ETag", saved)
	}
	if body, err := gunzip(saved.Body); err != nil || !strings.Contains(string(body), "first") {
		t.Errorf("kept body = %q %v, want it gzipped", body, err)
	}

	// After a restart, MediUX answers 304 for the kept copy
	resetResponseCache()
	data = ""
	if _, Err := getAPI(testContext(), "/shows/1", &data, nil); Err.Message != "" || data != "first" {
		t.Fatalf("data after a restart = %q, %s", data, Err.Message)
	}
	if *requests != 2 || *notModified != 1 {
		t.Errorf("requests = %d, 304s = %d, want 2 and 1", *requests, *notModified)
	}
}

func TestIndexChunksWithTheSameUpdatedAtAreNotAskedFor(t *testing.T) {
	useKeptResponses(t)
	content := "first"
	requests, notModified := etagServer(t, func(string) string { return content })

	var data string
	if _, Err := getAPIVersion(testContext(), "/movies/chunks/0", "v1", &data, nil); Err.Message != "" || data != "first" {
		t.Fatalf("data = %q, %s", data, Err.Message)
	}
	flushKeptResponses(testContext())
	resetResponseCache()

	// The same updatedAt uses the kept chunk without asking MediUX
	data = ""
	if _, Err := getAPIVersion(testContext(), "/movies/chunks/0", "v1", &data, nil); Err.Message != "" || data != "first" || *requests != 1 {
		t.Fatalf("data = %q, requests = %d, %s; want the kept chunk and 1 request", data, *requests, Err.Message)
	}
	// A new updatedAt asks again, and keeps the new updatedAt when MediUX says it's the same
	if _, Err := getAPIVersion(testContext(), "/movies/chunks/0", "v2", &data, nil); Err.Message != "" || *requests != 2 || *notModified != 1 {
		t.Fatalf("requests = %d, 304s = %d, %s; want 2 and 1", *requests, *notModified, Err.Message)
	}
	if _, Err := getAPIVersion(testContext(), "/movies/chunks/0", "v2", &data, nil); Err.Message != "" || *requests != 2 {
		t.Errorf("requests = %d, want still 2", *requests)
	}
	// Changed content with a new updatedAt is read again
	content = "second"
	if _, Err := getAPIVersion(testContext(), "/movies/chunks/0", "v3", &data, nil); Err.Message != "" || data != "second" {
		t.Errorf("data = %q, want the new chunk", data)
	}
}

func TestMemoryDropsTheLeastRecentlyUsedResponses(t *testing.T) {
	useKeptResponses(t)
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	previous := maxMemoryResponseBytes
	maxMemoryResponseBytes = 10
	t.Cleanup(func() { maxMemoryResponseBytes = previous })

	remember("/a", cachedResponse{body: []byte("aaaa")})
	remember("/b", cachedResponse{body: []byte("bbbb")})
	// Using /a makes /b the least recently used
	if _, found := cachedFor(testContext(), "/a"); !found {
		t.Fatal("want /a")
	}
	remember("/c", cachedResponse{body: []byte("cccc")})

	responseCache.Lock()
	_, hasA := responseCache.entries["/a"]
	_, hasB := responseCache.entries["/b"]
	_, hasC := responseCache.entries["/c"]
	size := responseCache.bytes
	responseCache.Unlock()
	if !hasA || hasB || !hasC || size != 8 {
		t.Errorf("a = %v, b = %v, c = %v, bytes = %d; want a and c in 8 bytes", hasA, hasB, hasC, size)
	}
}
