package mediaserver

import (
	"aura/cache"
	"aura/logging"
	"aura/tasks"
	"aura/utils"
	"context"
	"errors"
	"fmt"
)

// RefreshTarget is something of an item to refresh: the item, one of its seasons, or an episode
type RefreshTarget struct {
	RatingKey string `json:"rating_key"` // Empty when the media server doesn't have it, then it's skipped
	Label     string `json:"label"`      // What it is, like "Season 1"
}

// ItemTaskResult is what happened to each target or image of an item task, in order
type ItemTaskResult struct {
	Label   string `json:"label"`
	Status  string `json:"status"` // completed, failed or skipped
	Message string `json:"message,omitempty"`
}

// Replaced in tests
var (
	refreshMetadata = RefreshMediaItemMetadata
	cachedMediaItem = cache.LibraryStore.GetMediaItemByRatingKey
)

// StartRefreshMetadata refreshes an item's metadata on the main media server, and its seasons and episodes, as a background task.
// The task's result is an ItemTaskResult for each target.
func StartRefreshMetadata(ratingKey string, targets []RefreshTarget) (tasks.Task, error) {
	item, found := cachedMediaItem(ratingKey)
	if !found {
		return tasks.Task{}, errors.New("the media item isn't in aura's libraries, refresh the page and try again")
	}
	if len(targets) == 0 {
		return tasks.Task{}, errors.New("nothing was chosen to refresh")
	}
	return tasks.Start(tasks.KindRefreshMetadata, fmt.Sprintf("Refresh %s", item.Title), len(targets), func(task *tasks.Handle) {
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Refresh Media Item Metadata")
		logAction := ld.AddAction(fmt.Sprintf("Refresh %s", utils.MediaItemInfo(*item)), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		results := make([]ItemTaskResult, 0, len(targets))
		for i, target := range targets {
			task.Progress(i, target.Label)
			if target.RatingKey == "" {
				results = append(results, ItemTaskResult{Label: target.Label, Status: "skipped", Message: "The media server doesn't have it"})
				continue
			}
			if Err := refreshMetadata(ctx, item, target.RatingKey, true); Err.Message != "" {
				results = append(results, ItemTaskResult{Label: target.Label, Status: "failed", Message: Err.Message})
				task.AddError(fmt.Sprintf("%s: %s", target.Label, Err.Message))
				continue
			}
			results = append(results, ItemTaskResult{Label: target.Label, Status: "completed"})
		}
		task.Progress(len(targets), "")
		logAction.Complete()
		task.Finish(results)
	}), nil
}
