package home

import (
	"aura/cache"
	"aura/library"
	"aura/models"
	"sort"
)

const (
	recentlyAddedLimit = 20        // How many items Recently Added shows
	newEpisodeAfter    = 24 * 3600 // How long after a show is added an episode counts as new, in seconds
)

// RecentItem is a movie or show added to the main media server lately, or a show with a new episode, that has MediUX sets but none saved
type RecentItem struct {
	Item       library.Item `json:"item"`
	AddedAt    int64        `json:"added_at"`    // When it was added, or its newest episode was
	NewEpisode bool         `json:"new_episode"` // A show already there that has a new episode
}

// recentlyAdded is the newest movies and shows on the main media server with MediUX sets and no saved set, newest first.
// An item in more than one library is shown once.
func recentlyAdded() []RecentItem {
	newest := map[string]RecentItem{}
	saved := map[string]bool{} // Items with a saved set in any library
	cache.LibraryStore.ForEachMediaItem(func(_ models.LibrarySectionBase, item *models.MediaItem) {
		if item.Type != "movie" && item.Type != "show" {
			return
		}
		key := item.Type + "|" + item.TMDB_ID
		if item.TMDB_ID == "" {
			key = item.LibraryTitle + "|" + item.RatingKey
		}
		if len(item.DBSavedSets) > 0 {
			saved[key] = true
		}
		// Only items with sets to choose from
		if !item.HasMediuxSets {
			return
		}
		recent := RecentItem{Item: library.ItemOf(item), AddedAt: item.AddedAt}
		// Episodes added with the show aren't new episodes
		if item.LatestEpisodeAddedAt > item.AddedAt+newEpisodeAfter {
			recent.AddedAt, recent.NewEpisode = item.LatestEpisodeAddedAt, true
		}
		if recent.AddedAt <= 0 {
			return
		}
		if current, found := newest[key]; !found || recent.AddedAt > current.AddedAt {
			newest[key] = recent
		}
	})
	for key := range saved {
		delete(newest, key)
	}

	items := make([]RecentItem, 0, len(newest))
	for _, recent := range newest {
		items = append(items, recent)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].AddedAt != items[j].AddedAt {
			return items[i].AddedAt > items[j].AddedAt
		}
		return items[i].Item.Title < items[j].Item.Title
	})
	if len(items) > recentlyAddedLimit {
		items = items[:recentlyAddedLimit]
	}
	return items
}
