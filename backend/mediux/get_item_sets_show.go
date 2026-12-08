package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
)

// GetShowItemSets gets every MediUX set for a show, with the show's info
func GetShowItemSets(ctx context.Context, tmdbID string, itemLibraryTitle string, edition string) (sets []models.SetRef, includedItems map[string]models.IncludedItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Show Item Sets", logging.LevelDebug)
	defer logAction.Complete()

	sets = []models.SetRef{}
	includedItems = map[string]models.IncludedItem{}

	summaries, Err := getTitleSets(ctx, "shows", tmdbID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, includedItems, *logAction.Error
	}
	logAction.AppendResult("sets_found", len(summaries))
	if len(summaries) == 0 {
		return sets, includedItems, logging.LogErrorInfo{}
	}

	bodies, Err := getSetBodies(ctx, "show-set", summaries)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, includedItems, *logAction.Error
	}

	// The show's info, with its media item when it's in the library
	includedItem := models.IncludedItem{}
	if info, Err := getTitleInfo(ctx, "shows", tmdbID); Err.Message == "" {
		includedItem.MediuxInfo = titleItemInfo(info, "show")
	} else if len(bodies) > 0 && bodies[0].Show != nil {
		includedItem.MediuxInfo = itemInfo(*bodies[0].Show, "show")
	}
	if mediaItem, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(itemLibraryTitle, tmdbID, edition); found {
		includedItem.MediaItem = *mediaItem
	}
	includedItems[tmdbID] = includedItem

	for _, body := range bodies {
		if body.Show == nil {
			continue
		}
		sets = append(sets, models.SetRef{
			PosterSet: models.PosterSet{
				BaseSetInfo: setInfo(body, "show", body.Show),
				Images:      showImages(ctx, *body.Show),
			},
			ItemIDs: []string{tmdbID},
		})
	}
	logAction.AppendResult("sets_returned", len(sets))
	return sets, includedItems, logging.LogErrorInfo{}
}
