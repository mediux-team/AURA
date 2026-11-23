package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"strconv"
)

// GetMovieItemCollectionSets gets the MediUX sets of a movie's collection that have images for the movie,
// with the collection's own images, and adds the collection's movies to setItems
func GetMovieItemCollectionSets(ctx context.Context, tmdbID string, itemLibraryTitle string, edition string, setItems *map[string]models.IncludedItem) (sets []models.SetRef, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Movie Item Collection Sets", logging.LevelInfo)
	defer logAction.Complete()

	sets = []models.SetRef{}

	// The movie's collection
	movieInfo, Err := getTitleInfo(ctx, "movies", tmdbID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, *logAction.Error
	}
	if movieInfo.Collection == nil {
		logAction.AppendResult("collections_found", 0)
		return sets, logging.LogErrorInfo{}
	}
	collectionID := strconv.Itoa(movieInfo.Collection.ID)

	summaries, Err := getTitleSets(ctx, "collections", collectionID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, *logAction.Error
	}
	logAction.AppendResult("collections_found", len(summaries))
	if len(summaries) == 0 {
		return sets, logging.LogErrorInfo{}
	}

	bodies, Err := getSetBodies(ctx, "collection-set", summaries)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, *logAction.Error
	}

	// The collection's movies, with their media items when they're in the library.
	// The movie being browsed is the exact edition, the other movies are any edition.
	if *setItems == nil {
		*setItems = map[string]models.IncludedItem{}
	}
	collectionMovieIDs := []string{}
	for _, movie := range movieInfo.Collection.Movies {
		movieID := strconv.Itoa(movie.ID)
		collectionMovieIDs = append(collectionMovieIDs, movieID)
		includedItem := (*setItems)[movieID]
		if movieID == tmdbID {
			includedItem.MediuxInfo = titleItemInfo(movieInfo, "movie")
		} else {
			includedItem.MediuxInfo = models.BaseMediuxItemInfo{TMDB_ID: movieID, Type: "movie", Title: movie.Title, ReleaseDate: movie.ReleaseDate}
		}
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
		(*setItems)[movieID] = includedItem
	}

	// The media server collection the collection images apply to
	var serverCollection *models.CollectionItem
	if match, found := cache.CollectionsStore.FindCollectionForMovie(collectionID, itemLibraryTitle, tmdbID, collectionMovieIDs); found {
		serverCollection = &match
		logAction.AppendResult("server_collection", match.Title)
	}

	// Only the sets with images for the movie
	for _, body := range bodies {
		if body.Collection == nil {
			continue
		}
		images := []models.ImageFile{}
		itemIDs := []string{}
		for _, movie := range body.Collection.Movies {
			movieImages := movieImages(ctx, movie)
			if len(movieImages) == 0 {
				continue
			}
			images = append(images, movieImages...)
			itemIDs = append(itemIDs, strconv.Itoa(movie.ID))
		}
		if !slices.Contains(itemIDs, tmdbID) {
			continue
		}
		ownImages := collectionImages(ctx, *body.Collection)
		images = append(images, ownImages...)

		setRef := models.SetRef{
			PosterSet: models.PosterSet{
				BaseSetInfo: setInfo(body, "collection", body.Collection),
				Images:      images,
			},
			ItemIDs: itemIDs,
		}
		if serverCollection != nil && len(ownImages) > 0 {
			setRef.Collection = serverCollection
		}
		sets = append(sets, setRef)
	}
	logAction.AppendResult("collections_returned", len(sets))
	return sets, logging.LogErrorInfo{}
}
