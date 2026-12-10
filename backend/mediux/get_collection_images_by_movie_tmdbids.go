package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

// GetCollectionImagesByMovieTMDBIDs gets the MediUX sets with images for a collection itself,
// from the collection of the first of its movies MediUX knows. collectionID is that collection's TMDB ID, empty when none is in one.
func GetCollectionImagesByMovieTMDBIDs(ctx context.Context, tmdbIDs []string) (collectionSets []models.SetRef, collectionID string, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Collection Images By Movie TMDB IDs", logging.LevelDebug)
	defer logAction.Complete()

	collectionSets = []models.SetRef{}
	for _, tmdbID := range tmdbIDs {
		movieInfo, Err := getTitleInfo(ctx, "movies", tmdbID)
		if Err.Message != "" || movieInfo.Collection == nil {
			continue
		}
		collectionID = strconv.Itoa(movieInfo.Collection.ID)
		collectionSets, _, Err = collectionImageSets(ctx, collectionID)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return collectionSets, collectionID, *logAction.Error
		}

		// The images are for the collection, the set for the movie its collection was found from
		for i := range collectionSets {
			collectionSets[i].ItemIDs = []string{tmdbID}
			for j := range collectionSets[i].Images {
				collectionSets[i].Images[j].ItemTMDB_ID = collectionID
			}
		}
		logAction.AppendResult("collection_id", collectionID)
		return collectionSets, collectionID, logging.LogErrorInfo{}
	}
	return collectionSets, "", logging.LogErrorInfo{}
}
