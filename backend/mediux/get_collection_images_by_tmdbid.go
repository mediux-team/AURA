package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
)

// GetCollectionImagesByTMDBID gets the MediUX sets with images for a collection itself, by the collection's TMDB ID
func GetCollectionImagesByTMDBID(ctx context.Context, tmdbID string) (collectionSets []models.SetRef, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Collection Images By TMDB ID", logging.LevelDebug)
	defer logAction.Complete()

	collectionSets, found, Err := collectionImageSets(ctx, tmdbID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collectionSets, *logAction.Error
	}
	if !found {
		logAction.SetError("No Collection Set found", "No collection set found for the provided TMDB ID", map[string]any{
			"tmdb_id": tmdbID,
		})
		return collectionSets, *logAction.Error
	}
	return collectionSets, logging.LogErrorInfo{}
}

// collectionImageSets are a collection's sets that have images for the collection itself
func collectionImageSets(ctx context.Context, collectionID string) (collectionSets []models.SetRef, found bool, Err logging.LogErrorInfo) {
	collectionSets = []models.SetRef{}

	summaries, Err := getTitleSets(ctx, "collections", collectionID)
	if Err.Message != "" || len(summaries) == 0 {
		return collectionSets, false, Err
	}
	bodies, Err := getSetBodies(ctx, "collection-set", summaries)
	if Err.Message != "" {
		return collectionSets, false, Err
	}

	for _, body := range bodies {
		if body.Collection == nil {
			continue
		}
		images := collectionImages(ctx, *body.Collection)
		if len(images) == 0 {
			continue
		}
		collectionSets = append(collectionSets, models.SetRef{
			PosterSet: models.PosterSet{
				BaseSetInfo: setInfo(body, "collection", body.Collection),
				Images:      images,
			},
			ItemIDs:      []string{},
			CollectionID: collectionID,
		})
	}
	markSavedCollectionTypes(ctx, collectionSets)
	return collectionSets, true, logging.LogErrorInfo{}
}
