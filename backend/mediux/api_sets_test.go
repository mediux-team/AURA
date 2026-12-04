package mediux

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// fakeAPI serves MediUX API paths from fixed bodies
func fakeAPI(t *testing.T, bodies map[string]string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, found := bodies[r.URL.Path]
		if !found {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"data":null,"error":{"code":"resource.notFound","message":"Not found."}}`))
			return
		}
		w.Header().Set("ETag", `"`+r.URL.Path+`"`)
		if r.Header.Get("If-None-Match") == `"`+r.URL.Path+`"` {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	// Each test starts without responses from another test's fake API
	resetResponseCache()
	useKeptResponses(t)

	previousURL := APIURL
	APIURL = server.URL
	loadedConfig.Lock()
	previousRead := loadedConfig.readAt
	loadedConfig.readAt = loadedConfig.readAt.AddDate(-1, 0, 0)
	loadedConfig.Unlock()
	t.Cleanup(func() {
		APIURL = previousURL
		loadedConfig.Lock()
		loadedConfig.readAt = previousRead
		loadedConfig.templates = defaultImageTemplates
		loadedConfig.Unlock()
	})
}

const testConfig = `{"data":{"languages":[{"code":"en","name":"English"},{"code":"xx","name":"Textless"}],"editions":[],
"images":{"templates":{"host":"https://img.mediux.io","original":"{host}/{area}/original/{id}.{extension}","size":"{host}/{area}/{size}/{id}.avif","jpg":"{host}/assets/jpg/{id}.jpg"}}}}`

func TestGetShowSetByID(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config": testConfig,
		"/show-set/61139": `{"data":{"kind":"showSet","id":61139,"title":"Set #61139","creator":{"id":"c1","username":"willtong93"},
"language":"en","downloadCount":1035,"createdAt":"2026-10-16T09:48:21.000Z","updatedAt":"2026-10-29T21:37:01.000Z",
"show":{"id":213375,"title":"VisionQuest","year":2026,
"poster":{"id":"p1","extension":"jpg","language":"en","fileSize":10,"updatedAt":"2026-10-16T09:48:24.000Z"},
"backdrop":null,
"seasons":[{"id":1,"seasonNumber":1,"poster":{"id":"s1","extension":"png","language":"xx","fileSize":20,"updatedAt":"2026-10-16T09:48:26.000Z"},
"episodes":[{"id":2,"episodeNumber":3,"title":"No Strings","titlecard":{"id":"t1","extension":"jpg","language":"en","fileSize":30,"updatedAt":"2026-10-22T01:32:37.000Z"}},
{"id":3,"episodeNumber":4,"title":"Empty","titlecard":null}]}]}}}`,
	})

	set, included, Err := GetShowSetByID(testContext(), "61139", "Series", "")
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if set.ID != "61139" || set.Title != "VisionQuest (2026) Set" || set.Creator != "willtong93" || set.Type != "show" || set.DownloadCount != 1035 {
		t.Errorf("set info = %+v", set.BaseSetInfo)
	}
	if len(set.ItemIDs) != 1 || set.ItemIDs[0] != "213375" || included["213375"].MediuxInfo.Title != "VisionQuest" {
		t.Errorf("item ids = %v, included = %+v", set.ItemIDs, included)
	}
	if len(set.Images) != 3 {
		t.Fatalf("images = %+v, want the poster, season poster and titlecard", set.Images)
	}
	poster, season, card := set.Images[0], set.Images[1], set.Images[2]
	if poster.Type != "poster" || poster.ID != "p1" || poster.Extension != "jpg" || poster.ItemTMDB_ID != "213375" || poster.Language != "English" {
		t.Errorf("poster = %+v", poster)
	}
	if season.Type != "season_poster" || *season.SeasonNumber != 1 || season.Language != "Textless" || season.FileSize != 20 {
		t.Errorf("season poster = %+v", season)
	}
	if card.Type != "titlecard" || *card.SeasonNumber != 1 || *card.EpisodeNumber != 3 || card.Title != "No Strings" {
		t.Errorf("titlecard = %+v", card)
	}

	// Read again, MediUX says it hasn't changed
	again, _, Err := GetShowSetByID(testContext(), "61139", "Series", "")
	if Err.Message != "" || len(again.Images) != 3 {
		t.Errorf("reading again = %+v, %s", again, Err.Message)
	}
}

func TestGetMovieCollectionSetByID(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config": testConfig,
		"/collection-set/36318": `{"data":{"kind":"collectionSet","id":36318,"title":"Set #36318","creator":{"id":"c2","username":"plexstreaming"},
"language":"en","downloadCount":47,"createdAt":"2025-08-16T01:56:26.000Z","updatedAt":"2025-08-16T01:56:27.000Z",
"collection":{"id":1240438,"title":"Five Nights at Freddy's Collection","year":2023,"movies":[
{"id":507089,"title":"Five Nights at Freddy's","year":2023,"poster":{"id":"m1","extension":"jpg"},"backdrop":{"id":"m2","extension":"jpg"}},
{"id":1228246,"title":"Five Nights at Freddy's 2","year":2025,"poster":{"id":"m3","extension":"jpg"},"backdrop":null}]}}}`,
	})

	set, included, Err := GetMovieCollectionSetByID(testContext(), "36318", "507089", "Movies", "", false)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if set.Title != "Five Nights at Freddy's Collection Set" || set.Type != "collection" || len(set.ItemIDs) != 2 || len(set.Images) != 3 || len(included) != 2 {
		t.Errorf("set = %+v, included = %+v", set, included)
	}

	// Only the movie being downloaded
	only, _, _ := GetMovieCollectionSetByID(testContext(), "36318", "1228246", "Movies", "", true)
	if len(only.ItemIDs) != 1 || only.ItemIDs[0] != "1228246" || len(only.Images) != 1 {
		t.Errorf("item only = %+v", only)
	}
}

func TestGetSetByIDErrors(t *testing.T) {
	fakeAPI(t, map[string]string{"/config": testConfig})

	if _, _, Err := GetMovieSetByID(testContext(), "404", "Movies", ""); Err.Message != "MediUX: Not found." {
		t.Errorf("a missing set = %q", Err.Message)
	}
	if _, _, Err := GetMovieSetByID(testContext(), "../config", "Movies", ""); Err.Message == "" {
		t.Error("a set ID that isn't a number should fail")
	}
}

func TestTooManyRequestsPauses(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() {
		APIURL = previousURL
		paused.Lock()
		paused.until = time.Time{}
		paused.Unlock()
	})

	// No Retry-After pauses every request for a while
	if _, Err := getAPI(testContext(), "/movie-set/1", nil, nil); Err.Message != "MediUX asked aura to slow down" {
		t.Errorf("first = %q", Err.Message)
	}
	if until := pausedUntil(); time.Until(until) < 9*time.Minute {
		t.Errorf("paused until %v, want about 10 minutes", until)
	}
	if _, Err := getAPI(testContext(), "/movie-set/2", nil, nil); Err.Message == "" || requests != 1 {
		t.Errorf("while paused = %q after %d requests, want no request", Err.Message, requests)
	}
}

func TestGetSetCover(t *testing.T) {
	fakeAPI(t, map[string]string{
		"/config": testConfig,
		"/show-set/1": `{"data":{"kind":"showSet","id":1,"title":"Set","creator":{"id":"c1","username":"a"},
"createdAt":"2026-10-16T09:48:21.000Z","updatedAt":"2026-10-29T21:37:01.000Z",
"show":{"id":5,"title":"Show","year":2026,"poster":null,"backdrop":null,
"seasons":[{"id":1,"seasonNumber":1,"poster":{"id":"s1","extension":"png","language":"xx","fileSize":20,"updatedAt":"2026-10-16T09:48:26.000Z"},
"episodes":[{"id":2,"episodeNumber":1,"title":"One","titlecard":{"id":"t1","extension":"jpg","language":"en","fileSize":30,"updatedAt":"2026-10-22T01:32:37.000Z"}}]}]}}}`,
		"/movie-set/2": `{"data":{"kind":"movieSet","id":2,"title":"Set","creator":{"id":"c1","username":"a"},
"createdAt":"2026-10-16T09:48:21.000Z","updatedAt":"2026-10-29T21:37:01.000Z",
"movie":{"id":6,"title":"Movie","year":2026,"poster":{"id":"p2","extension":"jpg","language":"en","fileSize":10,"updatedAt":"2026-10-16T09:48:24.000Z"},
"backdrop":{"id":"b2","extension":"jpg","language":"en","fileSize":10,"updatedAt":"2026-10-16T09:48:24.000Z"}}}}`,
	})

	// No poster or backdrop, so the season poster
	cover, Err := GetSetCover(testContext(), "show", "1")
	if Err.Message != "" || cover == nil || cover.ID != "s1" {
		t.Errorf("show cover = %+v, %s", cover, Err.Message)
	}
	cover, Err = GetSetCover(testContext(), "movie", "2")
	if Err.Message != "" || cover == nil || cover.ID != "p2" {
		t.Errorf("movie cover = %+v, %s", cover, Err.Message)
	}
	if _, Err = GetSetCover(testContext(), "collection", "3"); Err.Message == "" {
		t.Error("a collection set should have no cover")
	}
}
