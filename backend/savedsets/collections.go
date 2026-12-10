package savedsets

import (
	"aura/database"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
)

// The Saved Collections Bulk Edit actions, besides delete
const (
	CollectionRecheck         = "recheck"           // Check for updated images now, even with Auto Download off
	CollectionRedownload      = "redownload"        // Download the saved images again, with their latest versions
	CollectionUpgrade         = "upgrade"           // Replace images with ones from a higher ranked favorite creator
	CollectionAutoDownloadOn  = "auto_download_on"  // Turn on Auto Download
	CollectionAutoDownloadOff = "auto_download_off" // Turn off Auto Download
	CollectionUpdateOverview  = "update_overview"   // Set the description on the media server to the TMDB collection's overview
)

// CollectionsBulkResult is what a Saved Collections Bulk Edit action did
type CollectionsBulkResult struct {
	Action string `json:"action"`
	Done   int    `json:"done"`   // Collections the action was done for
	Queued int    `json:"queued"` // Download Queue jobs added
}

// Replaced in tests
var (
	recheckCollection    = autodownload.RecheckSavedCollection
	redownloadCollection = autodownload.RedownloadSavedCollection
	upgradeCollection    = autodownload.UpgradeSavedCollection
	setCollectionAuto    = database.SetSavedCollectionAutoDownload
	updateOverview       = autodownload.UpdateSavedCollectionOverview
)

// collectionTitles are what each action does, for the notifications
var collectionTitles = map[string]string{
	CollectionRecheck:         "Recheck %d %s",
	CollectionRedownload:      "Redownload %d %s",
	CollectionUpgrade:         "Upgrade %d %s",
	CollectionAutoDownloadOn:  "Auto Download on for %d %s",
	CollectionAutoDownloadOff: "Auto Download off for %d %s",
	CollectionUpdateOverview:  "Update the overview of %d %s",
}

// StartCollectionsBulk runs a Bulk Edit action on the saved collections, as a background task. The task's result is a CollectionsBulkResult.
func StartCollectionsBulk(action string, collections []database.SavedCollectionKey) (tasks.Task, error) {
	title, ok := collectionTitles[action]
	if !ok {
		return tasks.Task{}, fmt.Errorf("unknown action %q", action)
	}
	if len(collections) == 0 {
		return tasks.Task{}, errors.New("no saved collections were chosen")
	}
	noun := "collections"
	if len(collections) == 1 {
		noun = "collection"
	}
	return tasks.Start(tasks.KindSavedCollectionsBulk, fmt.Sprintf(title, len(collections), noun), len(collections), func(task *tasks.Handle) {
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Saved Collections Bulk Edit")
		logAction := ld.AddAction(fmt.Sprintf("Bulk Edit: %s %d Collections", action, len(collections)), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		result := runCollectionsBulk(ctx, action, collections, task)
		logAction.AppendResult("done", result.Done)
		logAction.AppendResult("queued", result.Queued)
		logAction.Complete()
		task.Finish(result)
	}), nil
}

func runCollectionsBulk(ctx context.Context, action string, collections []database.SavedCollectionKey, task *tasks.Handle) CollectionsBulkResult {
	result := CollectionsBulkResult{Action: action}
	for i, c := range collections {
		task.Progress(i, c.CollectionTitle)
		queued, err := runCollectionAction(ctx, action, c)
		result.Queued += queued
		if err != nil {
			task.AddError(fmt.Sprintf("%s (%s): %s", c.CollectionTitle, c.LibraryTitle, err))
			continue
		}
		result.Done++
	}
	task.Progress(len(collections), "")
	return result
}

func runCollectionAction(ctx context.Context, action string, c database.SavedCollectionKey) (int, error) {
	switch action {
	case CollectionRecheck:
		return recheckCollection(ctx, c)
	case CollectionRedownload:
		return redownloadCollection(ctx, c)
	case CollectionUpgrade:
		return upgradeCollection(ctx, c)
	case CollectionUpdateOverview:
		return updateOverview(ctx, c)
	case CollectionAutoDownloadOn, CollectionAutoDownloadOff:
		return 0, infoError(setCollectionAuto(ctx, c.LibraryTitle, c.CollectionTMDB_ID, c.CollectionTitle, action == CollectionAutoDownloadOn))
	}
	return 0, fmt.Errorf("unknown action %q", action)
}
