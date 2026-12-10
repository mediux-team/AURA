package ej

import (
	"aura/cache"
	"aura/config"
	"aura/models"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEJCreateAndAddToMovieCollection(t *testing.T) {
	var createdIDs, addedIDs, contentType string
	var updated map[string]any
	mux := http.NewServeMux()
	mux.HandleFunc("POST /Collections", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("Name") != "The Lord of the Rings Collection" {
			t.Errorf("name = %q", r.URL.Query().Get("Name"))
		}
		createdIDs = r.URL.Query().Get("Ids")
		_, _ = w.Write([]byte(`{"Id":"box1"}`))
	})
	mux.HandleFunc("GET /Users/user/Items/box1", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Id":"box1","Name":"The Lord of the Rings Collection","Type":"BoxSet","LockData":false,"ProviderIds":{"Imdb":"x"}}`))
	})
	mux.HandleFunc("POST /Items/box1", func(w http.ResponseWriter, r *http.Request) {
		contentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &updated)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /Collections/box1/Items", func(w http.ResponseWriter, r *http.Request) {
		addedIDs = r.URL.Query().Get("Ids")
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)
	e := &EJ{Config: config.Config_MediaServer{Type: "Jellyfin", URL: server.URL, ApiToken: "token", UserID: "user"}}

	library := models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{ID: "lib", Title: "Movies"}}
	items := []models.MediaItem{{RatingKey: "m1"}, {RatingKey: "m2"}}
	collection, Err := e.CreateMovieCollection(testContext(), library, "The Lord of the Rings Collection", "119", "The trilogy.", items)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if createdIDs != "m1,m2" {
		t.Errorf("created with %q, want m1,m2", createdIDs)
	}
	// The TMDB ID and overview are set and the rest of the item is sent back as it was
	ids, _ := updated["ProviderIds"].(map[string]any)
	if contentType != "application/json" || ids["Tmdb"] != "119" || ids["Imdb"] != "x" || updated["Overview"] != "The trilogy." ||
		updated["Name"] != "The Lord of the Rings Collection" || updated["LockData"] != false {
		t.Errorf("update = %s %v", contentType, updated)
	}
	if collection.RatingKey != "box1" || collection.TMDB_ID != "119" || collection.LibraryTitle != "Movies" || collection.Summary != "The trilogy." {
		t.Errorf("collection = %+v", collection)
	}

	if Err := e.AddToMovieCollection(testContext(), collection, []models.MediaItem{{RatingKey: "m3"}}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if addedIDs != "m3" {
		t.Errorf("added %q, want m3", addedIDs)
	}
}
