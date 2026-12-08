package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"strings"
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
	collectionSets, Err = collectionImageSetsFrom(ctx, collectionID, summaries)
	if Err.Message != "" {
		return collectionSets, false, Err
	}
	markSavedCollectionTypes(ctx, collectionSets)
	return collectionSets, true, logging.LogErrorInfo{}
}

// CollectionImageSetsBy are a collection's sets by the creators that have images for the collection itself.
// Only those creators' sets are got from MediUX.
func CollectionImageSetsBy(ctx context.Context, collectionID string, creators []string) ([]models.SetRef, logging.LogErrorInfo) {
	summaries, Err := getTitleSets(ctx, "collections", collectionID)
	if Err.Message != "" {
		return nil, Err
	}
	summaries = slices.DeleteFunc(summaries, func(summary apiSetSummary) bool {
		return !slices.ContainsFunc(creators, func(creator string) bool { return strings.EqualFold(creator, summary.Creator.Username) })
	})
	if len(summaries) == 0 {
		return nil, logging.LogErrorInfo{}
	}
	return collectionImageSetsFrom(ctx, collectionID, summaries)
}

// collectionImageSetsFrom are the sets of the summaries that have images for the collection itself
func collectionImageSetsFrom(ctx context.Context, collectionID string, summaries []apiSetSummary) ([]models.SetRef, logging.LogErrorInfo) {
	collectionSets := []models.SetRef{}
	bodies, Err := getSetBodies(ctx, "collection-set", summaries)
	if Err.Message != "" {
		return collectionSets, Err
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
	return collectionSets, logging.LogErrorInfo{}
}
