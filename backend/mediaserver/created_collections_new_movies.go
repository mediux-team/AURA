package mediaserver

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"slices"
)

// Replaced in tests
var (
	collectionMovieIDs      = mediux.CollectionMovieIDs
	listCreatedCollections  = database.ListCreatedCollections
	forgetCreatedCollection = database.DeleteCreatedCollection
)

// AddNewMoviesToCreatedCollections adds new movies to the collections aura created for their TMDB collection, in their library.
// Only collections aura created are changed, and MediUX is only asked about those collections.
func AddNewMoviesToCreatedCollections(ctx context.Context, items []models.MediaItem) (added int) {
	serverID := config.Current.MediaServer.ID
	created, Err := listCreatedCollections(ctx, serverID)
	if Err.Message != "" || len(created) == 0 {
		return 0
	}

	// The new movies of each library, by TMDB ID
	newMovies := map[string]map[string]models.MediaItem{}
	for _, item := range items {
		if item.Type != "movie" || item.TMDB_ID == "" || item.RatingKey == "" {
			continue
		}
		if newMovies[item.LibraryTitle] == nil {
			newMovies[item.LibraryTitle] = map[string]models.MediaItem{}
		}
		newMovies[item.LibraryTitle][item.TMDB_ID] = item
	}
	if len(newMovies) == 0 {
		return 0
	}

	ctx, logAction := logging.AddSubActionToContext(ctx, "Adding New Movies to the Collections aura Created", logging.LevelInfo)
	defer logAction.Complete()

	for _, collection := range created {
		inLibrary := newMovies[collection.LibraryTitle]
		if len(inLibrary) == 0 {
			continue
		}

		// The collection's movies, from the media server when aura's collections don't have it, like an empty one
		var members []models.MediaItem
		if cached, found := cache.CollectionsStore.GetCollectionByRatingKey(collection.RatingKey); found {
			members = slices.Clone(cached.MediaItems)
		} else {
			onServer := models.CollectionItem{RatingKey: collection.RatingKey, Title: collection.Title, LibraryTitle: collection.LibraryTitle}
			if loadErr := mayBeDeleted(ctx, collection.Title, func(ctx context.Context) logging.LogErrorInfo {
				return loadCollectionMembers(ctx, &onServer)
			}); loadErr.Message != "" {
				// A collection deleted on the media server is forgotten
				if isNotFound(loadErr) {
					_ = forgetCreatedCollection(ctx, serverID, collection.RatingKey)
					logAction.AppendResult(fmt.Sprintf("forgot_%s", collection.Title), "it's no longer on the media server")
				}
				continue
			}
			members = onServer.MediaItems
		}

		movieIDs, Err := collectionMovieIDs(ctx, collection.TMDB_ID)
		if Err.Message != "" {
			logAction.AppendWarning(collection.Title, Err.Message)
			continue
		}
		toAdd := []models.MediaItem{}
		for _, movieID := range movieIDs {
			movie, isNew := inLibrary[movieID]
			if !isNew || slices.ContainsFunc(members, func(m models.MediaItem) bool { return m.TMDB_ID == movieID }) {
				continue
			}
			toAdd = append(toAdd, movie)
		}
		if len(toAdd) == 0 {
			continue
		}

		target := models.CollectionItem{RatingKey: collection.RatingKey, Title: collection.Title, LibraryTitle: collection.LibraryTitle, TMDB_ID: collection.TMDB_ID, ChildCount: len(members)}
		if Err := mayBeDeleted(ctx, collection.Title, func(ctx context.Context) logging.LogErrorInfo {
			return addToMovieCollection(ctx, target, toAdd)
		}); Err.Message != "" {
			logAction.AppendWarning(collection.Title, Err.Message)
			if isNotFound(Err) {
				_ = forgetCreatedCollection(ctx, serverID, collection.RatingKey)
				cache.CollectionsStore.RemoveCollection(collection.RatingKey)
			}
			continue
		}
		stored := target
		stored.MediaItems = append(slices.Clone(members), toAdd...)
		stored.ChildCount = len(stored.MediaItems)
		cache.CollectionsStore.UpsertCollection(&stored)
		added += len(toAdd)
		for _, movie := range toAdd {
			logAction.AppendResult(fmt.Sprintf("added_%s", movie.Title), collection.Title)
		}
	}
	return added
}
