package home

import (
	"aura/models"
	"fmt"
	"testing"
	"time"
)

func TestGroupActivity(t *testing.T) {
	now := time.Date(2026, 12, 8, 21, 0, 0, 0, time.UTC)
	event := func(ago time.Duration, title, setID, source string, images int) models.DownloadEvent {
		return models.DownloadEvent{MediaItemTitle: title, MediaItemType: "collection", LibraryTitle: "Movies", TMDB_ID: title,
			SetID: setID, Source: source, Kind: "download", ImagesSucceeded: images, CreatedAt: now.Add(-ago)}
	}
	events := []models.DownloadEvent{
		// The Download Window's poster and backdrop of one set, one second apart
		event(0, "Twilight Collection", "1", models.SourceDownloadWindow, 1),
		event(time.Second, "Twilight Collection", "1", models.SourceDownloadWindow, 1),
		event(time.Minute, "Naruto Collection", "2", models.SourceDownloadWindow, 1),
	}
	// A burst from Collections to Create
	for i := range 30 {
		events = append(events, event(10*time.Minute+time.Duration(i)*time.Second, fmt.Sprintf("Collection %d", i), "s", models.SourceFavoriteCreatorsNewCollection, 2))
	}
	// Two Auto Download updates aren't a burst
	events = append(events, event(time.Hour, "Dune Collection", "3", models.SourceAutoDownload, 1), event(time.Hour+time.Minute, "Alien Collection", "4", models.SourceAutoDownload, 1))

	rows := groupActivity(events, 12)
	if len(rows) != 5 {
		t.Fatalf("%d rows, want Twilight, Naruto, the burst, Dune and Alien", len(rows))
	}
	if rows[0].Title != "Twilight Collection" || rows[0].Images != 2 || rows[0].Group != nil {
		t.Errorf("Twilight = %+v, want one row with both images", rows[0].Activity)
	}
	if rows[1].Title != "Naruto Collection" || rows[1].Group != nil {
		t.Errorf("Naruto = %+v", rows[1].Activity)
	}
	group := rows[2]
	if group.Group == nil || group.Group.Count != 30 || len(group.Group.Entries) != 30 || group.Images != 60 ||
		group.Source != models.SourceFavoriteCreatorsNewCollection || group.Type != "collection" || group.LibraryTitle != "Movies" {
		t.Errorf("burst = %+v, group %+v", group.Activity, group.Group)
	}
	if rows[3].Group != nil || rows[4].Group != nil {
		t.Error("two downloads from one source aren't a burst")
	}

	// Three from the Download Window are a burst too
	window := append(events[:3:3], event(2*time.Minute, "Dune Collection", "5", models.SourceDownloadWindow, 1))
	if rows := groupActivity(window, 12); len(rows) != 1 || rows[0].Group == nil || rows[0].Group.Count != 3 || rows[0].Images != 4 {
		t.Errorf("Download Window rows = %d, want one burst of 3", len(rows))
	}

	// The limit counts a burst as one row
	if rows := groupActivity(events, 3); len(rows) != 3 || rows[2].Group == nil {
		t.Errorf("limited rows = %d", len(rows))
	}
}
