package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

// GetCollectionSetMovies is the TMDB IDs of the movies a collection set has images for, and its cover:
// the collection's poster, a movie's poster, the collection's backdrop, then a movie's backdrop
func GetCollectionSetMovies(ctx context.Context, setID string) (movieIDs []string, cover *models.ImageFile, Err logging.LogErrorInfo) {
	set, Err := getAPISet(ctx, "collection-set", setID)
	if Err.Message != "" || set.Collection == nil {
		return nil, nil, Err
	}

	images := collectionImages(ctx, *set.Collection)
	for _, movie := range set.Collection.Movies {
		movieImages := movieImages(ctx, movie)
		if len(movieImages) == 0 {
			continue
		}
		movieIDs = append(movieIDs, strconv.Itoa(movie.ID))
		images = append(images, movieImages...)
	}

	for _, imageType := range []string{"collection_poster", "poster", "collection_backdrop", "backdrop"} {
		for i := range images {
			if images[i].Type == imageType {
				return movieIDs, &images[i], logging.LogErrorInfo{}
			}
		}
	}
	return movieIDs, nil, logging.LogErrorInfo{}
}
