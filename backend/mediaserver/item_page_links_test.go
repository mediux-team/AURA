package mediaserver

import (
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func (f fakeMediaServer) ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo) {
	return f.server.ID + "/" + item.RatingKey, logging.LogErrorInfo{}
}

func TestItemPageLinks(t *testing.T) {
	calls, details := setupOtherMediaServersTest(t)
	previous := newLinkClient
	t.Cleanup(func() { newLinkClient = previous })
	newLinkClient = newOtherMediaServerClient

	links := ItemPageLinks(context.Background(), models.MediaItem{TMDB_ID: "1", Type: "movie", RatingKey: "100", LibraryTitle: "Movies"})
	want := []ItemPageLink{
		{ServerName: "Plex", ServerType: "Plex", URL: "main/100", Main: true},
		{ServerName: "Silo", ServerType: "Silo", URL: "silo/movie-tmdb-1"},
		{ServerName: "Plex 2", ServerType: "Plex", URL: "plex2/998"},
	}
	if len(links) != len(want) {
		t.Fatalf("links = %+v, want %+v", links, want)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("link %d = %+v, want %+v", i, links[i], want[i])
		}
	}
	// Only the cached item is needed for a link
	if len(*calls) != 0 || *details != 0 {
		t.Errorf("calls = %v, details = %d", *calls, *details)
	}
}
