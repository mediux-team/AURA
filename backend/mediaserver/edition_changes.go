package mediaserver

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"slices"
)

// OnEditionChanged is set at startup and called after a movie's saved sets moved to its new edition
var OnEditionChanged func(ctx context.Context, item models.MediaItem, oldEdition string)

// editionChange is a saved or ignored movie that is gone, and the one edition of it now in its library
type editionChange struct {
	old      database.MediaItemWithFlags
	new      models.MediaItem
	sameItem bool // Plex kept the item and only changed its edition, so it still has its images
}

// findEditionChanges is the saved or ignored movies that are gone while exactly one other edition is in their library,
// which isn't saved or ignored itself, unless it is the same item. Plex makes a new item when Radarr replaces the file
// with another edition, and keeps the item when the edition is changed in Plex.
// editions is a movie's editions in a library now, gone is whether a saved or ignored item is gone from the media server.
func findEditionChanges(dbItems []database.MediaItemWithFlags, editions func(libraryTitle, tmdbID string) []models.MediaItem,
	gone func(database.MediaItemWithFlags) bool) []editionChange {
	byMovie := map[string][]database.MediaItemWithFlags{}
	order := []string{}
	for _, item := range dbItems {
		if item.Type != "movie" || item.TMDB_ID == "" {
			continue
		}
		key := item.TMDB_ID + "|" + item.LibraryTitle
		if _, seen := byMovie[key]; !seen {
			order = append(order, key)
		}
		byMovie[key] = append(byMovie[key], item)
	}

	changes := []editionChange{}
	for _, key := range order {
		rows := byMovie[key]

		// Exactly one saved or ignored edition is gone
		goneRows := slices.DeleteFunc(slices.Clone(rows), func(row database.MediaItemWithFlags) bool {
			return !(row.HasSavedSet || row.IsIgnored) || !gone(row)
		})
		if len(goneRows) != 1 {
			continue
		}
		old := goneRows[0]

		// Exactly one other edition is in the library, and it isn't saved or ignored
		current := slices.DeleteFunc(editions(old.LibraryTitle, old.TMDB_ID), func(item models.MediaItem) bool {
			return item.Edition == old.Edition
		})
		if len(current) != 1 {
			continue
		}
		newItem := current[0]
		sameItem := old.RatingKey != "" && old.RatingKey == newItem.RatingKey
		if !sameItem && (len(newItem.DBSavedSets) > 0 || newItem.IgnoredInDB || slices.ContainsFunc(rows, func(row database.MediaItemWithFlags) bool {
			return row.Edition == newItem.Edition && (row.HasSavedSet || row.IsIgnored)
		})) {
			continue
		}
		changes = append(changes, editionChange{old: old, new: newItem, sameItem: sameItem})
	}
	return changes
}

// carryOverEditionChanges moves the saved sets of movies that aren't in aura's library anymore to their new edition.
// It returns the new editions, by library|TMDB ID|edition.
func carryOverEditionChanges(ctx context.Context, dbItems []database.MediaItemWithFlags) map[string]bool {
	gone := func(item database.MediaItemWithFlags) bool {
		_, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(item.LibraryTitle, item.TMDB_ID, item.Edition)
		return !found
	}
	return moveToNewEditions(ctx, findEditionChanges(dbItems, cache.LibraryStore.GetMediaItemEditionsFromSection, gone))
}

// carryOverToNewItems moves saved sets to new items that are a new edition of a saved movie.
// The library isn't loaded again for new items, so the media server is asked whether the old edition is gone,
// or its item has another edition now.
// The new items moved to get their saved sets.
func carryOverToNewItems(ctx context.Context, newItems []models.MediaItem, itemDetails func(ctx context.Context, item *models.MediaItem) (bool, logging.LogErrorInfo)) {
	newMovies := map[string]bool{}
	for _, item := range newItems {
		if item.Type == "movie" {
			newMovies[item.TMDB_ID+"|"+item.LibraryTitle] = true
		}
	}
	if len(newMovies) == 0 {
		return
	}
	dbItems, Err := database.GetAllMediaItemsWithFlags(ctx)
	if Err.Message != "" {
		return
	}
	dbItems = slices.DeleteFunc(dbItems, func(item database.MediaItemWithFlags) bool {
		return !newMovies[item.TMDB_ID+"|"+item.LibraryTitle]
	})

	gone := func(item database.MediaItemWithFlags) bool {
		cached, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(item.LibraryTitle, item.TMDB_ID, item.Edition)
		if !found {
			return true
		}
		// Not logged, as a 404 is expected here
		lookup := *cached
		found, Err := itemDetails(logging.WithCurrentAction(ctx, nil), &lookup)
		if found {
			return lookup.Edition != item.Edition
		}
		return isNotFound(Err)
	}
	moved := moveToNewEditions(ctx, findEditionChanges(dbItems, cache.LibraryStore.GetMediaItemEditionsFromSection, gone))
	withSavedSets(newItems, moved)
}

// moveToNewEditions moves each change's saved sets to the new edition, then applies them to it.
// It returns the new editions, by library|TMDB ID|edition.
func moveToNewEditions(ctx context.Context, changes []editionChange) map[string]bool {
	moved := map[string]bool{}
	if len(changes) == 0 {
		return moved
	}
	ctx, logAction := logging.AddSubActionToContext(ctx, "Moving Saved Sets to New Editions", logging.LevelInfo)
	defer logAction.Complete()

	for _, change := range changes {
		old, newItem := change.old, change.new
		name := fmt.Sprintf("%s (%d) [%s]", old.Title, old.Year, old.LibraryTitle)
		if Err := database.ReconcileMediaItemEdition(ctx, old.TMDB_ID, old.LibraryTitle, old.Edition, newItem); Err.Message != "" {
			logAction.AppendWarning(name, Err.Message)
			continue
		}
		cache.LibraryStore.RemoveMediaItem(old.LibraryTitle, old.TMDB_ID, old.Edition)
		moved[editionKey(newItem.LibraryTitle, newItem.TMDB_ID, newItem.Edition)] = true
		logAction.AppendResult(name, map[string]any{"old_edition": old.Edition, "new_edition": newItem.Edition, "same_item": change.sameItem})
		logging.LOGGER.Info().Timestamp().Str("tmdb_id", old.TMDB_ID).Str("library_title", old.LibraryTitle).
			Str("old_edition", old.Edition).Str("new_edition", newItem.Edition).
			Msg("Moved the saved sets of a movie to its new edition")

		// The same item still has its images
		if OnEditionChanged != nil && !change.sameItem {
			if cached, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(newItem.LibraryTitle, newItem.TMDB_ID, newItem.Edition); found {
				newItem = *cached
			}
			OnEditionChanged(ctx, newItem, old.Edition)
		}
	}
	return moved
}

// withSavedSets gives the items moved to their saved sets from aura's library, so Favorite Creators skips them
func withSavedSets(items []models.MediaItem, moved map[string]bool) {
	for i, item := range items {
		if !moved[editionKey(item.LibraryTitle, item.TMDB_ID, item.Edition)] {
			continue
		}
		if cached, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(item.LibraryTitle, item.TMDB_ID, item.Edition); found {
			items[i] = *cached
		}
	}
}

func editionKey(libraryTitle, tmdbID, edition string) string {
	return libraryTitle + "|" + tmdbID + "|" + edition
}
