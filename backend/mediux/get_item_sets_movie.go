package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
)

// GetMovieItemSets gets every MediUX movie set for a movie, and adds the movie's info to setItems
func GetMovieItemSets(ctx context.Context, tmdbID string, itemLibraryTitle string, edition string, setItems *map[string]models.IncludedItem) (sets []models.SetRef, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Movie Item Sets", logging.LevelDebug)
	defer logAction.Complete()

	sets = []models.SetRef{}

	summaries, Err := getTitleSets(ctx, "movies", tmdbID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, *logAction.Error
	}
	logAction.AppendResult("sets_found", len(summaries))
	if len(summaries) == 0 {
		return sets, logging.LogErrorInfo{}
	}

	bodies, Err := getSetBodies(ctx, "movie-set", summaries)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, *logAction.Error
	}

	// The movie's info, with its media item when it's in the library
	if *setItems == nil {
		*setItems = map[string]models.IncludedItem{}
	}
	includedItem := (*setItems)[tmdbID]
	if info, Err := getTitleInfo(ctx, "movies", tmdbID); Err.Message == "" {
		includedItem.MediuxInfo = titleItemInfo(info, "movie")
	} else if len(bodies) > 0 && bodies[0].Movie != nil {
		includedItem.MediuxInfo = itemInfo(*bodies[0].Movie, "movie")
	}
	if mediaItem, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(itemLibraryTitle, tmdbID, edition); found {
		includedItem.MediaItem = *mediaItem
	}
	(*setItems)[tmdbID] = includedItem

	for _, body := range bodies {
		if body.Movie == nil {
			continue
		}
		sets = append(sets, models.SetRef{
			PosterSet: models.PosterSet{
				BaseSetInfo: setInfo(body, "movie", body.Movie),
				Images:      movieImages(ctx, *body.Movie),
			},
			ItemIDs: []string{tmdbID},
		})
	}
	logAction.AppendResult("sets_returned", len(sets))
	return sets, logging.LogErrorInfo{}
}
