package autodownload

import (
	"aura/config"
	"aura/models"
	"context"
	"slices"
	"strings"
)

// RankSets orders an item's sets: saved sets first, then favorite creator rank, then the most downloaded, then newest
func RankSets(ctx context.Context, item models.MediaItem, sets []models.SetRef) []models.SetRef {
	return RankSetsBy(item, sets, favoriteOrder(ctx, config.Current.UserPreferences).Main)
}

// RankSetsBy is RankSets with the favorites given, ranked best first
func RankSetsBy(item models.MediaItem, sets []models.SetRef, favorites []string) []models.SetRef {
	saved := map[string]bool{}
	for _, set := range item.DBSavedSets {
		saved[set.ID] = true
	}

	// A favorite's rank is its place in the list, creators that aren't favorites come after them
	creatorRank := func(username string) int {
		if i := slices.IndexFunc(favorites, func(name string) bool { return strings.EqualFold(name, username) }); i >= 0 {
			return i
		}
		return len(favorites)
	}

	ranked := slices.Clone(sets)
	slices.SortStableFunc(ranked, func(a, b models.SetRef) int {
		if saved[a.ID] != saved[b.ID] {
			if saved[a.ID] {
				return -1
			}
			return 1
		}
		if byCreator := creatorRank(a.Creator) - creatorRank(b.Creator); byCreator != 0 {
			return byCreator
		}
		if byRank := compareDownloads(a.DownloadCount, b.DownloadCount); byRank != 0 {
			return byRank
		}
		return b.DateUpdated.Compare(a.DateUpdated)
	})
	return ranked
}
