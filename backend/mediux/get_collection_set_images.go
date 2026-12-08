package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

// CollectionSet is a collection set's own images, with its TMDB collection and the collection's movies
type CollectionSet struct {
	Set          models.BaseSetInfo
	CollectionID string             // The TMDB collection
	MovieIDs     []string           // The TMDB IDs of the collection's movies
	Images       []models.ImageFile // collection_poster and collection_backdrop
}

// GetCollectionSetImages gets a collection set's own images, for its saved collection
func GetCollectionSetImages(ctx context.Context, setID string) (set CollectionSet, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Collection Set Images", logging.LevelDebug)
	defer logAction.Complete()

	body, Err := getAPISet(ctx, "collection-set", setID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return set, *logAction.Error
	}
	if body.Collection == nil {
		logAction.SetError("MediUX returned a collection set without its collection", "MediUX may have changed its response", map[string]any{"collection_set_id": setID})
		return set, *logAction.Error
	}
	set = CollectionSet{
		Set:          setInfo(body, "collection", body.Collection),
		CollectionID: strconv.Itoa(body.Collection.ID),
		Images:       collectionImages(ctx, *body.Collection),
	}
	for _, movie := range body.Collection.Movies {
		set.MovieIDs = append(set.MovieIDs, strconv.Itoa(movie.ID))
	}
	logAction.SetOutcomef("%d images, %d movies", len(set.Images), len(set.MovieIDs))
	return set, logging.LogErrorInfo{}
}
