package plex

import (
	"aura/cache"
	"aura/config"
	"aura/models"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPlexCreateAndAddToMovieCollection(t *testing.T) {
	var created, added, edited map[string]string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"MediaContainer":{"machineIdentifier":"abc123"}}`))
	})
	mux.HandleFunc("POST /library/collections", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		created = map[string]string{"type": q.Get("type"), "title": q.Get("title"), "smart": q.Get("smart"), "sectionId": q.Get("sectionId"), "uri": q.Get("uri")}
		_, _ = w.Write([]byte(`{"MediaContainer":{"Metadata":[{"ratingKey":"900","index":7,"title":"The Lord of the Rings Collection","type":"collection"}]}}`))
	})
	mux.HandleFunc("PUT /library/sections/2/all", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		edited = map[string]string{"type": q.Get("type"), "id": q.Get("id"), "summary.value": q.Get("summary.value")}
	})
	mux.HandleFunc("PUT /library/collections/900/items", func(w http.ResponseWriter, r *http.Request) {
		added = map[string]string{"uri": r.URL.Query().Get("uri")}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)
	p := &Plex{Config: config.Config_MediaServer{Type: "Plex", URL: server.URL, ApiToken: "token"}}

	library := models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{ID: "2", Title: "Movies"}}
	items := []models.MediaItem{{RatingKey: "11", TMDB_ID: "120"}, {RatingKey: "12", TMDB_ID: "121"}}
	collection, Err := p.CreateMovieCollection(testContext(), library, "The Lord of the Rings Collection", "119", "The trilogy.", items)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	want := map[string]string{"type": "1", "title": "The Lord of the Rings Collection", "smart": "0", "sectionId": "2",
		"uri": "server://abc123/com.plexapp.plugins.library/library/metadata/11,12"}
	for key, value := range want {
		if created[key] != value {
			t.Errorf("create %s = %q, want %q", key, created[key], value)
		}
	}
	// The overview is set as its summary
	if edited["type"] != "18" || edited["id"] != "900" || edited["summary.value"] != "The trilogy." {
		t.Errorf("summary edit = %+v", edited)
	}
	if collection.RatingKey != "900" || collection.Index != "7" || collection.TMDB_ID != "119" || collection.LibraryTitle != "Movies" || collection.Summary != "The trilogy." {
		t.Errorf("collection = %+v", collection)
	}
	if _, found := cache.CollectionsStore.GetCollectionByRatingKey("900"); !found {
		t.Error("the new collection should be in aura's collections")
	}

	if Err := p.AddToMovieCollection(testContext(), collection, []models.MediaItem{{RatingKey: "13"}}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if added["uri"] != "server://abc123/com.plexapp.plugins.library/library/metadata/13" {
		t.Errorf("add uri = %q", added["uri"])
	}
}
