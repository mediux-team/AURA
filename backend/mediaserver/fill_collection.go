package mediaserver

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"slices"
)

// FillCollectionForMovie adds the library's movies from the movie's TMDB collection that a collection doesn't have yet.
// Only a collection for that TMDB collection is filled: one with its TMDB ID, or with more of its movies than others.
// A bigger collection like a franchise box set is left as it is.
func FillCollectionForMovie(ctx context.Context, movieTMDBID string, collection models.CollectionItem) (added int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Adding the Missing Movies to the Collection '%s'", collection.Title), logging.LevelDebug)
	defer logAction.Complete()

	createCollectionMu.Lock()
	defer createCollectionMu.Unlock()

	collectionID, movieIDs, Err := movieCollection(ctx, movieTMDBID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return 0, *logAction.Error
	}
	if collectionID == "" {
		logAction.SetOutcome("not in a TMDB collection")
		return 0, logging.LogErrorInfo{}
	}

	existing := collection
	if cached, found := cache.CollectionsStore.GetCollectionByRatingKey(collection.RatingKey); found {
		existing.Index = cached.Index
	}
	if Err = loadCollectionMembers(ctx, &existing); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return 0, *logAction.Error
	}
	overlap := 0
	for _, member := range existing.MediaItems {
		if slices.Contains(movieIDs, member.TMDB_ID) {
			overlap++
		}
	}
	if existing.TMDB_ID != collectionID && overlap < len(existing.MediaItems)-overlap {
		logAction.SetOutcome("not this collection's, left as it is")
		return 0, logging.LogErrorInfo{}
	}

	added = addMissingMovies(ctx, &existing, libraryMovies(existing.LibraryTitle, movieIDs))
	if added > 0 {
		stored := existing
		cache.CollectionsStore.UpsertCollection(&stored)
		logAction.SetOutcome(fmt.Sprintf("added %d", added))
	} else {
		logAction.SetOutcome("none missing")
	}
	return added, logging.LogErrorInfo{}
}
