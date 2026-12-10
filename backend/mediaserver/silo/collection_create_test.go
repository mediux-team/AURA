package silo

import (
	"aura/cache"
	"aura/config"
	"aura/models"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

func TestSiloCreateAndAddToMovieCollection(t *testing.T) {
	var mu sync.Mutex
	var created map[string]string
	added := []string{}
	positions := []int{}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v2/admin/collections", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &created)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"c1","title":"The Lord of the Rings Collection","library_id":"1","collection_type":"manual"}`))
	})
	mux.HandleFunc("PUT /api/v2/admin/collections/c1/items/{item}", func(w http.ResponseWriter, r *http.Request) {
		// Silo needs the position, as JSON
		var body struct {
			Position *int `json:"position"`
		}
		raw, _ := io.ReadAll(r.Body)
		if r.Header.Get("Content-Type") != "application/json" || json.Unmarshal(raw, &body) != nil || body.Position == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		added = append(added, r.PathValue("item"))
		positions = append(positions, *body.Position)
		mu.Unlock()
		if r.PathValue("item") == "missing" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)
	s := &Silo{Config: config.Config_MediaServer{Type: "Silo", URL: server.URL, ApiToken: "token", UserID: "profile"}}

	library := models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{ID: "1", Title: "Movies"}}
	items := []models.MediaItem{{RatingKey: "movie-tmdb-120"}, {RatingKey: "movie-tmdb-121"}}
	collection, Err := s.CreateMovieCollection(testContext(), library, "The Lord of the Rings Collection", "119", "The trilogy.", items)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if created["title"] != "The Lord of the Rings Collection" || created["library_id"] != "1" || created["collection_type"] != "manual" ||
		created["description"] != "The trilogy." {
		t.Errorf("created with %v", created)
	}
	if !slices.Equal(added, []string{"movie-tmdb-120", "movie-tmdb-121"}) || !slices.Equal(positions, []int{0, 1}) {
		t.Errorf("added %v at %v", added, positions)
	}
	if collection.RatingKey != "c1" || collection.TMDB_ID != "119" || collection.ChildCount != 2 || collection.Summary != "The trilogy." {
		t.Errorf("collection = %+v", collection)
	}

	// A movie Silo doesn't have is an error, the others are still added, after the movies there
	added, positions = nil, nil
	Err = s.AddToMovieCollection(testContext(), collection, []models.MediaItem{{RatingKey: "missing"}, {RatingKey: "movie-tmdb-122"}})
	if Err.Message == "" || !slices.Equal(added, []string{"missing", "movie-tmdb-122"}) || !slices.Equal(positions, []int{2, 2}) {
		t.Errorf("error %q, added %v at %v", Err.Message, added, positions)
	}
}

func TestSiloSetCollectionSummary(t *testing.T) {
	var sent map[string]string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v2/admin/collections/c1", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", `"v7"`)
		_, _ = w.Write([]byte(`{"id":"c1"}`))
	})
	mux.HandleFunc("PATCH /api/v2/admin/collections/c1", func(w http.ResponseWriter, r *http.Request) {
		// Silo needs the current ETag
		if r.Header.Get("If-Match") != `"v7"` {
			w.WriteHeader(http.StatusPreconditionRequired)
			return
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &sent)
		_, _ = w.Write([]byte(`{"id":"c1"}`))
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	s := &Silo{Config: config.Config_MediaServer{Type: "Silo", URL: server.URL, ApiToken: "token"}}

	if Err := s.SetCollectionSummary(testContext(), models.CollectionItem{RatingKey: "c1"}, "The trilogy."); Err.Message != "" || len(sent) != 1 || sent["description"] != "The trilogy." {
		t.Errorf("error %q, sent %v", Err.Message, sent)
	}
}
