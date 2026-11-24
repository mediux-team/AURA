package downloadqueue

import (
	"aura/models"
	"sync"
	"time"
)

// How long after the Download Queue applies an image a Plex refresh doesn't apply it again
const RecentlyAppliedWindow = time.Hour

var recentlyApplied = struct {
	sync.Mutex
	at map[string]time.Time // Key: item TMDB ID|library|edition|image ID
}{at: map[string]time.Time{}}

func appliedKey(item models.MediaItem, imageID string) string {
	return item.TMDB_ID + "|" + item.LibraryTitle + "|" + item.Edition + "|" + imageID
}

// recordApplied keeps when the images were applied to the item
func recordApplied(item models.MediaItem, images []models.ImageFile, now time.Time) {
	recentlyApplied.Lock()
	defer recentlyApplied.Unlock()
	for key, at := range recentlyApplied.at {
		if now.Sub(at) >= RecentlyAppliedWindow {
			delete(recentlyApplied.at, key)
		}
	}
	for _, image := range images {
		recentlyApplied.at[appliedKey(item, image.ID)] = now
	}
}

// AppliedRecently is whether the Download Queue applied the image to the item in the last hour
func AppliedRecently(item models.MediaItem, imageID string, now time.Time) bool {
	recentlyApplied.Lock()
	defer recentlyApplied.Unlock()
	at, ok := recentlyApplied.at[appliedKey(item, imageID)]
	return ok && now.Sub(at) < RecentlyAppliedWindow
}
