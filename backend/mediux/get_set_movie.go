package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

func GetMovieSetByID(ctx context.Context, setID string, itemLibraryTitle string, edition string) (set models.SetRef, includedItems map[string]models.IncludedItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Movie Set By ID", logging.LevelDebug)
	defer logAction.Complete()

	includedItems = map[string]models.IncludedItem{}

	apiMovieSet, Err := getAPISet(ctx, "movie-set", setID)
	if Err.Message != "" {
		failStep(logAction, Err)
		return set, includedItems, Err
	}
	if apiMovieSet.Movie == nil {
		logAction.SetError("MediUX returned a movie set without its movie", "MediUX may have changed its response", map[string]any{"set_id": setID})
		return set, includedItems, *logAction.Error
	}
	movie := *apiMovieSet.Movie
	movieID := strconv.Itoa(movie.ID)

	// The movie, with its media item when it's in the library
	includedItem := models.IncludedItem{MediuxInfo: itemInfo(movie, "movie")}
	if mediaItem, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(itemLibraryTitle, movieID, edition); found {
		includedItem.MediaItem = *mediaItem
	}
	includedItems[movieID] = includedItem

	set = models.SetRef{
		PosterSet: models.PosterSet{
			BaseSetInfo: setInfo(apiMovieSet, "movie", &movie),
			Images:      movieImages(ctx, movie),
		},
		ItemIDs: []string{movieID},
	}
	logAction.SetOutcomef("%d images by %s", len(set.Images), set.Creator)
	return set, includedItems, logging.LogErrorInfo{}
}
