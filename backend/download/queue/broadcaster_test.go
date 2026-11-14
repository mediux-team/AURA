package downloadqueue

import (
	"aura/database"
	"aura/models"
	"encoding/json"
	"strings"
	"testing"
)

func TestQueueEventsAreSentWithoutTheItem(t *testing.T) {
	ch := QueueBroadcaster.Subscribe()
	defer QueueBroadcaster.Unsubscribe(ch)

	job := database.DownloadQueueJob{ID: 7, MediaItemTitle: "Show", Status: "pending", Payload: models.DBSavedItem{
		Source:    models.SourcePlexRefresh,
		MediaItem: models.MediaItem{Title: "Show", Series: &models.MediaItemSeries{Location: "/shows/Show"}},
	}}
	QueueBroadcaster.Publish(QueueEvent{Type: "job_added", Job: &job})

	sent, err := json.Marshal(<-ch)
	if err != nil {
		t.Fatal(err)
	}
	// The job's source is sent, its item isn't
	if strings.Contains(string(sent), "/shows/Show") || strings.Contains(string(sent), `"item"`) {
		t.Errorf("event = %s, want the job without its item", sent)
	}
	if !strings.Contains(string(sent), `"source":"plex_refresh"`) || !strings.Contains(string(sent), `"id":7`) {
		t.Errorf("event = %s, want the job's ID and source", sent)
	}
}
