package database

import (
	"aura/logging"
	"aura/models"
	"context"
)

// ReconcileMediaItemEdition moves a movie's saved sets, ignored status, queued downloads and download history
// to its new edition in the same library, as Plex makes a new item when Radarr replaces the file with another edition.
// The new edition is usually already saved by the library load, so the two are merged.
func (s *SQliteDB) ReconcileMediaItemEdition(ctx context.Context, tmdbID, libraryTitle, oldEdition string, updatedItem models.MediaItem) (Err logging.LogErrorInfo) {
	updatedItem.TMDB_ID, updatedItem.LibraryTitle = tmdbID, libraryTitle
	return s.MoveMediaItems(ctx, []MediaItemMove{{
		TMDB_ID: tmdbID, OldLibrary: libraryTitle, OldEdition: oldEdition, NewItem: updatedItem, Found: true,
	}})
}
