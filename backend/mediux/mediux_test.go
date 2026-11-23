package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

// useFakeMediux points the MediUX client at a fake server for the test
func useFakeMediux(t *testing.T, handler http.Handler) {
	t.Helper()
	server := httptest.NewServer(handler)
	previousURL, previousConfig := MediuxApiURL, config.Current
	t.Cleanup(func() {
		server.Close()
		MediuxApiURL, config.Current = previousURL, previousConfig
	})
	MediuxApiURL = server.URL
	config.Current.Mediux.ApiToken = "token"
}

// skipAPIConfig uses the default image templates, without asking MediUX
func skipAPIConfig(t *testing.T) {
	loadedConfig.Lock()
	previous := loadedConfig.readAt
	loadedConfig.readAt = time.Now()
	loadedConfig.templates = defaultImageTemplates
	loadedConfig.Unlock()
	t.Cleanup(func() {
		loadedConfig.Lock()
		loadedConfig.readAt = previous
		loadedConfig.Unlock()
	})
}

func TestImageURL(t *testing.T) {
	previous := config.Current
	t.Cleanup(func() { config.Current = previous })
	skipAPIConfig(t)
	config.Current.Mediux.DownloadQuality = "original"
	image := models.ImageFile{ID: "asset", Extension: "png", Modified: time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)}

	if url, Err := ImageURL(testContext(), image, ImageQualityOriginal); Err.Message != "" || url != ImagesURL+"/assets/original/asset.png" {
		t.Errorf("original = %q, %s", url, Err.Message)
	}
	if url, _ := ImageURL(testContext(), image, ImageQualityThumb); url != ImagesURL+"/assets/w300/asset.avif" {
		t.Errorf("thumb = %q", url)
	}
	if url, _ := ImageURL(testContext(), image, ImageQualityOptimized); url != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("optimized = %q", url)
	}
	// Optimized downloads are set in the config
	config.Current.Mediux.DownloadQuality = "optimized"
	if url, _ := ImageURL(testContext(), image, ImageQualityOriginal); url != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("original when optimized = %q", url)
	}
	if _, Err := ImageURL(testContext(), models.ImageFile{}, ImageQualityOriginal); Err.Message == "" {
		t.Error("an empty asset ID should fail")
	}
	if _, Err := ImageURL(testContext(), image, "huge"); Err.Message == "" {
		t.Error("an unknown quality should fail")
	}

	if got := NotificationImageURL(testContext(), image); got != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("NotificationImageURL = %q", got)
	}
	if NotificationImageURL(testContext(), models.ImageFile{}) != "" {
		t.Error("an image without an ID should have no URL")
	}
}

func TestAddMediuxAuthHeader(t *testing.T) {
	headers := AddMediuxAuthHeader(MediuxApiURL+"/graphql", "token", false, map[string]string{})
	if headers["Authorization"] != "Bearer token" || headers["Accept"] != "application/json" {
		t.Errorf("headers = %v", headers)
	}
	// The token is only sent to MediUX
	headers = AddMediuxAuthHeader("https://example.com/image", "token", true, map[string]string{})
	if headers["Authorization"] != "" || headers["Accept"] != "image/*" {
		t.Errorf("headers for another site = %v", headers)
	}
}

func TestValidateToken(t *testing.T) {
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users/me" || r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`{"id":"1"}`))
	}))

	if valid, Err := ValidateToken(testContext(), "good"); !valid || Err.Message != "" {
		t.Errorf("a good token = %v, %s", valid, Err.Message)
	}
	if valid, _ := ValidateToken(testContext(), "bad"); valid {
		t.Error("a bad token should not be valid")
	}
	if _, Err := ValidateToken(testContext(), ""); Err.Message == "" {
		t.Error("an empty token should fail")
	}
}

func TestSearchTMDBIDByTVDBID(t *testing.T) {
	useFakeMediux(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body MediuxGraphQLQueryBody
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/graphql" || r.Header.Get("Authorization") != "Bearer token" || body.Variables["tvdb_id"] != "81189" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"shows":[{"id":"1396","tvdb_id":"81189"}]}}`))
	}))

	tmdbID, found, Err := SearchTMDBIDByTVDBID(testContext(), "81189", "show")
	if Err.Message != "" || !found || tmdbID != "1396" {
		t.Errorf("SearchTMDBIDByTVDBID = %q, %v, %s", tmdbID, found, Err.Message)
	}
	if _, found, _ := SearchTMDBIDByTVDBID(testContext(), "81189", "episode"); found {
		t.Error("an unknown item type should not be found")
	}
}
