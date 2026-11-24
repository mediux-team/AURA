package downloadqueue

import (
	"aura/models"
	"testing"
	"time"
)

func TestAppliedRecently(t *testing.T) {
	item := models.MediaItem{TMDB_ID: "1", LibraryTitle: "TV Shows"}
	other := models.MediaItem{TMDB_ID: "1", LibraryTitle: "Anime"}
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	recordApplied(item, []models.ImageFile{{ID: "a"}}, now)

	if !AppliedRecently(item, "a", now.Add(59*time.Minute)) {
		t.Error("an image applied 59 minutes ago should count")
	}
	if AppliedRecently(item, "a", now.Add(time.Hour)) {
		t.Error("an image applied an hour ago shouldn't count")
	}
	if AppliedRecently(item, "b", now) || AppliedRecently(other, "a", now) {
		t.Error("only the applied image of the same item should count")
	}

	// Recording again drops the ones older than an hour
	recordApplied(item, []models.ImageFile{{ID: "b"}}, now.Add(2*time.Hour))
	recentlyApplied.Lock()
	_, kept := recentlyApplied.at[appliedKey(item, "a")]
	recentlyApplied.Unlock()
	if kept {
		t.Error("the old image should be dropped")
	}
}
