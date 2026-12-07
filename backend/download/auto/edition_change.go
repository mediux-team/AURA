package autodownload

import (
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
)

// Set in tests
var getLatestSet = mediux.GetLatestSet

// ReapplyToNewEdition queues the saved sets' images for a movie whose saved sets moved to its new edition,
// as the media server's new item doesn't have them yet
func ReapplyToNewEdition(ctx context.Context, item models.MediaItem, oldEdition string) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Applying Saved Sets to the New Edition of %s", item.Title), logging.LevelInfo)
	defer logAction.Complete()

	saved, found, Err := latestSavedItem(ctx, item)
	if Err.Message != "" || !found {
		return Err
	}

	reason := fmt.Sprintf("The movie changed from %s to %s", editionName(oldEdition), editionName(item.Edition))
	updates := []models.DBPosterSetDetail{}
	for _, dbSet := range saved.PosterSets {
		latest, Err := getLatestSet(ctx, dbSet.ID, dbSet.Type, item)
		if Err.Message != "" {
			logAction.AppendWarning(dbSet.ID, Err.Message)
			continue
		}

		itemImages := []models.ImageFile{}
		images := []ImageFileWithReason{}
		for _, image := range latest.Images {
			if image.ItemTMDB_ID != item.TMDB_ID {
				continue
			}
			itemImages = append(itemImages, image)
			if (image.Type == "poster" && dbSet.SelectedTypes.Poster) || (image.Type == "backdrop" && dbSet.SelectedTypes.Backdrop) {
				images = append(images, ImageFileWithReason{ImageFile: image, ReasonTitle: "Edition Changed", Reason: reason, Changes: []string{"edition"}})
			}
		}
		if len(images) == 0 {
			continue
		}
		latest.Images = itemImages
		updates = append(updates, queuedUpdate(dbSet, latest, images))
	}
	if len(updates) == 0 {
		logAction.AppendResult("skipped", "no saved images to apply")
		return logging.LogErrorInfo{}
	}

	// One job applies every set, like an Auto Download check
	Err = addToQueue(ctx, models.DBSavedItem{MediaItem: item, PosterSets: updates, Source: models.SourceAutoDownload})
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return Err
	}
	logAction.AppendResult("queued_sets", len(updates))
	return logging.LogErrorInfo{}
}

// editionName is the edition as a notification says it
func editionName(edition string) string {
	if edition == "" {
		return "no edition"
	}
	return fmt.Sprintf("the %s edition", edition)
}
