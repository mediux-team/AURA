package plex

import (
	"aura/config"
	"aura/models"
	"context"
	"testing"
)

func TestItemPageURL(t *testing.T) {
	p := &Plex{Config: config.Config_MediaServer{URL: "http://plex.test:32400"}}
	machineIDs.Store(p.Config.URL, "abc123")
	t.Cleanup(func() { machineIDs.Delete(p.Config.URL) })

	got, Err := p.ItemPageURL(context.Background(), models.MediaItem{RatingKey: "42"})
	want := "https://app.plex.tv/desktop/#!/server/abc123/details?key=%2Flibrary%2Fmetadata%2F42"
	if Err.Message != "" || got != want {
		t.Errorf("url = %q, %s, want %q", got, Err.Message, want)
	}
}

func TestItemPageURLAtTheExternalURL(t *testing.T) {
	p := &Plex{Config: config.Config_MediaServer{URL: "http://plex:32400", ExternalURL: "https://plex.example.com/"}}
	machineIDs.Store(p.Config.URL, "abc123")
	t.Cleanup(func() { machineIDs.Delete(p.Config.URL) })

	got, _ := p.ItemPageURL(context.Background(), models.MediaItem{RatingKey: "42"})
	if want := "https://plex.example.com/web/index.html#!/server/abc123/details?key=%2Flibrary%2Fmetadata%2F42"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
}

func TestCollectionPageURL(t *testing.T) {
	p := &Plex{Config: config.Config_MediaServer{URL: "http://plex:32400", ExternalURL: "https://plex.example.com"}}
	machineIDs.Store(p.Config.URL, "abc123")
	t.Cleanup(func() { machineIDs.Delete(p.Config.URL) })

	got, _ := p.CollectionPageURL(context.Background(), models.CollectionItem{RatingKey: "53726"})
	if want := "https://plex.example.com/web/index.html#!/server/abc123/details?key=%2Flibrary%2Fcollections%2F53726"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
}
