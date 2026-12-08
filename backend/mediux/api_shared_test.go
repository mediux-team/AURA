package mediux

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSameRequestsAtOnceAreSent(t *testing.T) {
	var requests atomic.Int32
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		<-release
		_, _ = w.Write([]byte(`{"data":"set"}`))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })
	useKeptResponses(t)
	resetResponseCache()

	var wg sync.WaitGroup
	results := make([]string, 20)
	for i := range results {
		wg.Go(func() {
			var data string
			if _, Err := getAPI(testContext(), "/movie-set/7851", &data, nil); Err.Message != "" {
				t.Errorf("request %d: %s", i, Err.Message)
			}
			results[i] = data
		})
	}
	// Every caller is waiting before MediUX answers
	time.Sleep(100 * time.Millisecond)
	close(release)
	wg.Wait()

	if requests.Load() != 1 {
		t.Errorf("requests = %d, want 1 shared by every caller", requests.Load())
	}
	for i, data := range results {
		if data != "set" {
			t.Errorf("result %d = %q", i, data)
		}
	}
}

func TestARunAsksForEachPathOnce(t *testing.T) {
	useKeptResponses(t)
	requests, _ := etagServer(t, func(string) string { return "set" })

	run := OncePerRun(testContext())
	for range 3 {
		if _, Err := getAPI(run, "/boxsets/215", nil, nil); Err.Message != "" {
			t.Fatal(Err.Message)
		}
	}
	// Work the run starts with its own context is in the same run
	if _, Err := getAPI(SameRun(run, testContext()), "/boxsets/215", nil, nil); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if *requests != 1 {
		t.Errorf("requests in the run = %d, want 1", *requests)
	}

	// Outside the run, MediUX is asked if it changed
	if _, Err := getAPI(testContext(), "/boxsets/215", nil, nil); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if _, Err := getAPI(OncePerRun(testContext()), "/boxsets/215", nil, nil); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if *requests != 3 {
		t.Errorf("requests = %d, want 3", *requests)
	}
}

func TestMissesAreNotAskedForAgain(t *testing.T) {
	t.Cleanup(forgetMisses)
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/users/look.shinji":
			w.WriteHeader(http.StatusBadRequest)
		case "/movie-set/1":
			w.WriteHeader(http.StatusNotFound)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })

	for _, path := range []string{"/users/look.shinji", "/movie-set/1", "/broken"} {
		for range 3 {
			_, _ = getAPI(testContext(), path, nil, nil)
		}
	}
	// One request for each miss, a server error is asked for every time
	if requests.Load() != 5 {
		t.Errorf("requests = %d, want 5", requests.Load())
	}
	if status, Err := getAPI(testContext(), "/movie-set/1", nil, nil); status != http.StatusNotFound || Err.Message == "" {
		t.Errorf("remembered miss = %d, %q", status, Err.Message)
	}
	// An old username MediUX doesn't know isn't asked for
	if avatar, Err := CreatorAvatarID(testContext(), "gone.creator"); avatar != "" || Err.Message != "" {
		t.Errorf("avatar for an old username = %q, %q", avatar, Err.Message)
	}
	if requests.Load() != 5 {
		t.Errorf("requests = %d, want an old username not asked for", requests.Load())
	}

	// Once it's old, it's asked for again
	previous := missDuration
	missDuration = -time.Second
	t.Cleanup(func() { missDuration = previous })
	forgetMisses()
	_, _ = getAPI(testContext(), "/movie-set/1", nil, nil)
	_, _ = getAPI(testContext(), "/movie-set/1", nil, nil)
	if requests.Load() != 7 {
		t.Errorf("requests = %d, want the old miss asked for again", requests.Load())
	}
}
