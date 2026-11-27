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
