package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

// GetMovieCollectionSetByID gets a collection set's movies and their images. With itemOnly, only the tmdbID movie's.
func GetMovieCollectionSetByID(ctx context.Context, setID string, tmdbID string, itemLibraryTitle string, edition string, itemOnly bool) (set models.SetRef, includedItems map[string]models.IncludedItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Movie Collection Set By Set ID", logging.LevelDebug)
	defer logAction.Complete()

	includedItems = map[string]models.IncludedItem{}

	apiCollectionSet, Err := getAPISet(ctx, "collection-set", setID)
	if Err.Message != "" {
		failStep(logAction, Err)
		return set, includedItems, Err
	}
	if apiCollectionSet.Collection == nil {
		logAction.SetError("MediUX returned a collection set without its collection", "MediUX may have changed its response", map[string]any{"collection_set_id": setID})
		return set, includedItems, *logAction.Error
	}

	var itemIDs []string
	images := []models.ImageFile{}
	for _, movie := range apiCollectionSet.Collection.Movies {
		movieID := strconv.Itoa(movie.ID)
		if itemOnly && movieID != tmdbID {
			continue
		}
		if _, exists := includedItems[movieID]; exists {
			continue
		}
		itemIDs = append(itemIDs, movieID)

		// The movie being browsed is the exact edition, the other movies in the collection are any edition
		includedItem := models.IncludedItem{MediuxInfo: itemInfo(movie, "movie")}
		var mediaItem *models.MediaItem
		var found bool
		if movieID == tmdbID {
			mediaItem, found = cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(itemLibraryTitle, movieID, edition)
		} else {
			mediaItem, found = cache.LibraryStore.GetMediaItemFromSectionByTMDBID(itemLibraryTitle, movieID)
		}
		if found {
			includedItem.MediaItem = *mediaItem
		}
		includedItems[movieID] = includedItem

		images = append(images, movieImages(ctx, movie)...)
	}

	set = models.SetRef{
		PosterSet: models.PosterSet{
			BaseSetInfo: setInfo(apiCollectionSet, "collection", apiCollectionSet.Collection),
			Images:      images,
		},
		ItemIDs: itemIDs,
	}
	logAction.SetOutcomef("%d images by %s", len(set.Images), set.Creator)
	return set, includedItems, logging.LogErrorInfo{}
}
