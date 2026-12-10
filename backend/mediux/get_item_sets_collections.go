package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"strconv"
	"strings"
)

// GetMovieItemCollectionSets gets the MediUX sets of a movie's collection that have images for the movie,
// with the collection's own images, and adds the collection's movies to setItems
func GetMovieItemCollectionSets(ctx context.Context, tmdbID string, itemLibraryTitle string, edition string, setItems *map[string]models.IncludedItem) (sets []models.SetRef, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Movie Item Collection Sets", logging.LevelDebug)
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

	// The media server collections the collection images can apply to, and the one they apply to
	collectionTitle := ""
	for _, body := range bodies {
		if body.Collection != nil && body.Collection.Title != "" {
			collectionTitle = body.Collection.Title
			break
		}
	}
	collectionOptions := cache.CollectionsStore.CollectionsForMovie(collectionID, collectionTitle, itemLibraryTitle, tmdbID, collectionMovieIDs)
	var serverCollection *models.CollectionItem
	if match, found := cache.CollectionsStore.FindCollectionForMovie(collectionID, collectionTitle, itemLibraryTitle, tmdbID, collectionMovieIDs); found {
		serverCollection = &match
		logAction.AppendResult("server_collection", match.Title)
	}

	// The library's movies each collection in the library doesn't have
	missingMovies := map[string][]models.NewCollectionMovie{}
	for _, option := range collectionOptions {
		if option.LibraryTitle != itemLibraryTitle {
			continue
		}
		for _, movieID := range cache.CollectionsStore.MissingMovies(option.RatingKey, collectionID, collectionMovieIDs) {
			item := (*setItems)[movieID].MediaItem
			if item.RatingKey != "" && item.LibraryTitle == itemLibraryTitle {
				missingMovies[option.RatingKey] = append(missingMovies[option.RatingKey], models.NewCollectionMovie{TMDB_ID: movieID, RatingKey: item.RatingKey, Title: item.Title, Year: item.Year})
			}
		}
	}
	if len(missingMovies) == 0 {
		missingMovies = nil
	}

	// Without a match, the collection aura can create, with the library's movies from it
	var newCollection *models.NewCollection
	if serverCollection == nil {
		movies := []models.NewCollectionMovie{}
		for _, movieID := range collectionMovieIDs {
			item := (*setItems)[movieID].MediaItem
			if item.RatingKey != "" && item.LibraryTitle == itemLibraryTitle {
				movies = append(movies, models.NewCollectionMovie{TMDB_ID: movieID, RatingKey: item.RatingKey, Title: item.Title, Year: item.Year})
			}
		}
		if len(movies) > 0 {
			newCollection = &models.NewCollection{TMDB_ID: collectionID, LibraryTitle: itemLibraryTitle, Movies: movies}
		}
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
			ItemIDs:      itemIDs,
			CollectionID: collectionID,
		}
		if serverCollection != nil && len(ownImages) > 0 {
			setRef.Collection = serverCollection
		}
		if newCollection != nil && len(ownImages) > 0 {
			created := *newCollection
			created.Title = body.Collection.Title
			setRef.NewCollection = &created
		}
		if len(collectionOptions) > 0 && len(ownImages) > 0 {
			setRef.CollectionOptions = collectionOptions
			setRef.CollectionMissingMovies = missingMovies
		}
		sets = append(sets, setRef)
	}
	markSavedCollectionTypes(ctx, sets)
	PickSavedCollections(ctx, sets)
	logAction.AppendResult("collections_returned", len(sets))
	return sets, logging.LogErrorInfo{}
}

// MovieCollection is the TMDB collection a movie is in, and the collection's movies. The ID is empty when it's in none.
func MovieCollection(ctx context.Context, movieTMDBID string) (collectionID string, movieIDs []string, Err logging.LogErrorInfo) {
	info, Err := getTitleInfo(ctx, "movies", movieTMDBID)
	if Err.Message != "" || info.Collection == nil {
		return "", nil, Err
	}
	for _, movie := range info.Collection.Movies {
		movieIDs = append(movieIDs, strconv.Itoa(movie.ID))
	}
	return strconv.Itoa(info.Collection.ID), movieIDs, logging.LogErrorInfo{}
}

// CollectionMovieIDs are the TMDB IDs of a TMDB collection's movies
func CollectionMovieIDs(ctx context.Context, collectionTMDBID string) (movieIDs []string, Err logging.LogErrorInfo) {
	_, movieIDs, Err = CollectionInfo(ctx, collectionTMDBID)
	return movieIDs, Err
}

// CollectionInfo is a TMDB collection's title and the TMDB IDs of its movies
func CollectionInfo(ctx context.Context, collectionTMDBID string) (title string, movieIDs []string, Err logging.LogErrorInfo) {
	if _, err := strconv.Atoi(collectionTMDBID); err != nil {
		return "", nil, logging.LogErrorInfo{Message: "'" + collectionTMDBID + "' isn't a TMDB ID"}
	}
	var collection struct {
		Title  string `json:"title"`
		Movies []struct {
			ID int `json:"id"`
		} `json:"movies"`
	}
	if _, Err = getAPI(ctx, "/collections/"+collectionTMDBID, &collection, nil); Err.Message != "" {
		return "", nil, Err
	}
	for _, movie := range collection.Movies {
		movieIDs = append(movieIDs, strconv.Itoa(movie.ID))
	}
	return collection.Title, movieIDs, logging.LogErrorInfo{}
}

// CollectionOverview is a TMDB collection's overview, empty when it has none
func CollectionOverview(ctx context.Context, collectionTMDBID string) (string, logging.LogErrorInfo) {
	if _, err := strconv.Atoi(collectionTMDBID); err != nil {
		return "", logging.LogErrorInfo{Message: "'" + collectionTMDBID + "' isn't a TMDB ID"}
	}
	var collection struct {
		Overview *string `json:"overview"`
	}
	if _, Err := getAPI(ctx, "/collections/"+collectionTMDBID, &collection, nil); Err.Message != "" {
		return "", Err
	}
	if collection.Overview == nil {
		return "", logging.LogErrorInfo{}
	}
	return strings.TrimSpace(*collection.Overview), logging.LogErrorInfo{}
}

// CollectionSetCount is how many MediUX sets a TMDB collection has. The title index answers for one with none.
func CollectionSetCount(ctx context.Context, collectionTMDBID string) (int, logging.LogErrorInfo) {
	summaries, Err := getTitleSets(ctx, "collections", collectionTMDBID)
	return len(summaries), Err
}
