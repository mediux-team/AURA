package ej

import (
	"aura/config"
	"aura/models"
	"context"
	"testing"
)

func TestItemPageURL(t *testing.T) {
	for serverType, want := range map[string]string{
		"Jellyfin": "http://media.test:8096/web/#/details?id=item1&serverId=srv",
		"Emby":     "http://media.test:8096/web/index.html#!/item?id=item1&serverId=srv",
	} {
		ej := &EJ{Config: config.Config_MediaServer{Type: serverType, URL: "http://media.test:8096/"}}
		serverIDs.Store(ej.Config.URL, "srv")
		got, Err := ej.ItemPageURL(context.Background(), models.MediaItem{RatingKey: "item1"})
		serverIDs.Delete(ej.Config.URL)
		if Err.Message != "" || got != want {
			t.Errorf("%s url = %q, %s, want %q", serverType, got, Err.Message, want)
		}
	}
}
