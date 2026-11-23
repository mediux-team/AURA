package tmdb

import (
	"aura/config"
	"aura/logging"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

func useFakeTMDB(t *testing.T, token string) *int {
	t.Helper()
	calls := new(int)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		authorized := r.Header.Get("Authorization") == "Bearer a.b.c" || r.URL.Query().Get("api_key") == "key"
		switch {
		case !authorized:
			w.WriteHeader(http.StatusUnauthorized)
		case r.URL.Path == "/authentication":
			_, _ = w.Write([]byte(`{"success":true}`))
		case r.URL.Path == "/find/81189" && r.URL.Query().Get("external_source") == "tvdb_id":
			_, _ = w.Write([]byte(`{"movie_results":[],"tv_results":[{"id":1396}]}`))
		default:
			_, _ = w.Write([]byte(`{"movie_results":[],"tv_results":[]}`))
		}
	}))
	previousURL, previousConfig := APIURL, config.Current
	t.Cleanup(func() {
		server.Close()
		APIURL, config.Current = previousURL, previousConfig
		found.Lock()
		found.ids = map[string]foundID{}
		found.Unlock()
	})
	APIURL = server.URL
	config.Current.TMDB.ApiToken = token
	return calls
}

func TestTMDBIDFromTVDBID(t *testing.T) {
	for _, token := range []string{"a.b.c", "key"} {
		t.Run(token, func(t *testing.T) { checkFind(t, token) })
	}
}

func checkFind(t *testing.T, token string) {
	{
		calls := useFakeTMDB(t, token)
		for range 2 {
			tmdbID, isFound, Err := TMDBIDFromTVDBID(testContext(), "81189", "show")
			if Err.Message != "" || !isFound || tmdbID != "1396" {
				t.Fatalf("token %q: %q, %v, %s", token, tmdbID, isFound, Err.Message)
			}
		}
		// The answer is kept
		if *calls != 1 {
			t.Errorf("token %q: TMDB was asked %d times, want once", token, *calls)
		}
		// A show's TVDB ID isn't a movie's
		if _, isFound, _ := TMDBIDFromTVDBID(testContext(), "81189", "movie"); isFound {
			t.Errorf("token %q: found a movie", token)
		}
	}
}

func TestTMDBIDFromTVDBIDWithoutAToken(t *testing.T) {
	calls := useFakeTMDB(t, "")
	if _, isFound, Err := TMDBIDFromTVDBID(testContext(), "81189", "show"); isFound || Err.Message != "" || *calls != 0 {
		t.Errorf("found = %v, %q, calls = %d, want nothing without asking TMDB", isFound, Err.Message, *calls)
	}
}

func TestCheckToken(t *testing.T) {
	useFakeTMDB(t, "")
	if Err := CheckToken(testContext(), "a.b.c"); Err.Message != "" {
		t.Errorf("good token: %s", Err.Message)
	}
	if Err := CheckToken(testContext(), "wrong"); Err.Message == "" {
		t.Error("a wrong token should fail")
	}
}
