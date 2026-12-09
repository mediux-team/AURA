// Package savedsets runs the Saved Items page's Bulk Edit actions on the server, as one background task
package savedsets

import (
	"aura/database"
	autodownload "aura/download/auto"
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	sonarr_radarr "aura/sonarr-radarr"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
)

// The Bulk Edit actions
const (
	ActionRedownload      = "redownload"          // Download the saved sets again, with their latest images
	ActionRecheck         = "recheck"             // Run the Auto Download check now
	ActionAutoDownloadOn  = "auto_download_on"    // Turn on Auto Download for the saved sets
	ActionAutoDownloadOff = "auto_download_off"   // Turn off Auto Download for the saved sets
	ActionApplyLabelsTags = "apply_labels_tags"   // Add the labels and tags for the saved sets again
	ActionNotifyOn        = "notify_new_sets_on"  // Notify about each new set for the saved items
	ActionNotifyOff       = "notify_new_sets_off" // Stop notifying about new sets for the saved items
	ActionDelete          = "delete"              // Delete the saved sets
)

// Item is a saved item
type Item struct {
	TMDB_ID      string `json:"tmdb_id"`
	LibraryTitle string `json:"library_title"`
	Edition      string `json:"edition"`
}

func (i Item) key() string { return i.TMDB_ID + "|" + i.LibraryTitle + "|" + i.Edition }

// BulkResult is what a Bulk Edit action did
type BulkResult struct {
	Action   string    `json:"action"`
	Done     int       `json:"done"`               // Items the action was done for
	Rechecks []Recheck `json:"rechecks,omitempty"` // The result of each item's check, for recheck
}

// Recheck is the result of an item's Auto Download check
type Recheck struct {
	Title  string                          `json:"title"` // The item's title
	Result autodownload.AutoDownloadResult `json:"result"`
}

// Replaced in tests
var (
	getSavedSets    = database.GetAllSavedSets
	addToQueue      = downloadqueue.AddToQueue
	checkItem       = autodownload.CheckItem
	upsertSavedItem = database.UpsertSavedItem
	deleteSavedItem = database.DeleteAllPosterSetsForMediaItem
	applyLabelsTags = applyLabelsAndTags
	isItemWatched   = database.IsItemWatched
	watchItem       = mediaserver.WatchItem
	stopWatching    = database.StopWatchingItem
)

// titles are what each action does, for the notifications
var titles = map[string]string{
	ActionRedownload:      "Redownload %d saved %s",
	ActionRecheck:         "Force Recheck %d saved %s",
	ActionAutoDownloadOn:  "Turn on Auto Download for %d saved %s",
	ActionAutoDownloadOff: "Turn off Auto Download for %d saved %s",
	ActionApplyLabelsTags: "Apply labels and tags to %d saved %s",
	ActionNotifyOn:        "Notify on new sets for %d saved %s",
	ActionNotifyOff:       "Stop notifying on new sets for %d saved %s",
	ActionDelete:          "Delete %d saved %s",
}

// StartBulk runs a Bulk Edit action on the saved items, as a background task. The task's result is a BulkResult.
func StartBulk(action string, items []Item) (tasks.Task, error) {
	title, ok := titles[action]
	if !ok {
		return tasks.Task{}, fmt.Errorf("unknown action %q", action)
	}
	if len(items) == 0 {
		return tasks.Task{}, errors.New("no saved items were chosen")
	}
	noun := "items"
	if len(items) == 1 {
		noun = "item"
	}
	return tasks.Start(tasks.KindSavedSetsBulk, fmt.Sprintf(title, len(items), noun), len(items), func(task *tasks.Handle) {
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Saved Sets Bulk Edit")
		logAction := ld.AddAction(fmt.Sprintf("Bulk Edit: %s %d Items", action, len(items)), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		result, err := runBulk(ctx, action, items, task)
		if err != nil {
			logAction.SetError("Could not finish the Bulk Edit action", err.Error(), nil)
			task.Fail(err)
			return
		}
		logAction.AppendResult("done", result.Done)
		logAction.Complete()
		task.Finish(result)
	}), nil
}

func runBulk(ctx context.Context, action string, items []Item, task *tasks.Handle) (BulkResult, error) {
	result := BulkResult{Action: action}

	// Every saved item at once, rather than one query each
	saved, Err := getSavedSets(ctx, models.DBFilter{ItemsPerPage: -1})
	if Err.Message != "" {
		return result, errors.New(Err.Message)
	}
	byKey := map[string]models.DBSavedItem{}
	for _, item := range saved.Items {
		byKey[Item{item.MediaItem.TMDB_ID, item.MediaItem.LibraryTitle, item.MediaItem.Edition}.key()] = item
	}

	for i, chosen := range items {
		savedItem, found := byKey[chosen.key()]
		title := savedItem.MediaItem.Title
		if !found {
			title = chosen.TMDB_ID
		}
		task.Progress(i, title)
		if !found {
			task.AddError(fmt.Sprintf("%s (%s) isn't saved anymore", chosen.TMDB_ID, chosen.LibraryTitle))
			continue
		}
		if err := runAction(ctx, action, savedItem, &result); err != nil {
			task.AddError(fmt.Sprintf("%s: %s", title, err))
			continue
		}
		result.Done++
	}
	task.Progress(len(items), "")
	return result, nil
}

func runAction(ctx context.Context, action string, item models.DBSavedItem, result *BulkResult) error {
	switch action {
	case ActionRedownload:
		// The queue gets the sets' latest images
		item.Source = models.SourceBulkRedownload
		return infoError(addToQueue(ctx, item))
	case ActionRecheck:
		check := checkItem(autodownload.WithSource(ctx, models.SourceAutoRecheck), item)
		result.Rechecks = append(result.Rechecks, Recheck{Title: item.MediaItem.Title, Result: check})
		if check.OverallResult == "error" {
			return errors.New(check.OverallMessage)
		}
		return nil
	case ActionAutoDownloadOn, ActionAutoDownloadOff:
		for i := range item.PosterSets {
			item.PosterSets[i].AutoDownload = action == ActionAutoDownloadOn
		}
		return infoError(upsertSavedItem(ctx, item))
	case ActionApplyLabelsTags:
		return infoError(applyLabelsTags(ctx, item))
	case ActionNotifyOn:
		// An item already notified about keeps its known sets, so a new set it hasn't been told about still notifies
		media := item.MediaItem
		watching, Err := isItemWatched(ctx, media.TMDB_ID, media.LibraryTitle, media.Edition)
		if Err.Message != "" || watching {
			return infoError(Err)
		}
		return infoError(watchItem(ctx, media))
	case ActionNotifyOff:
		return infoError(stopWatching(ctx, item.MediaItem.TMDB_ID, item.MediaItem.LibraryTitle, item.MediaItem.Edition))
	case ActionDelete:
		return infoError(deleteSavedItem(ctx, item.MediaItem.TMDB_ID, item.MediaItem.LibraryTitle, item.MediaItem.Edition))
	}
	return fmt.Errorf("unknown action %q", action)
}

// applyLabelsAndTags adds the labels and tags for every type the item's saved sets download
func applyLabelsAndTags(ctx context.Context, item models.DBSavedItem) logging.LogErrorInfo {
	var types models.SelectedTypes
	for _, set := range item.PosterSets {
		types.Poster = types.Poster || set.SelectedTypes.Poster
		types.Backdrop = types.Backdrop || set.SelectedTypes.Backdrop
		types.SeasonPoster = types.SeasonPoster || set.SelectedTypes.SeasonPoster
		types.SpecialSeasonPoster = types.SpecialSeasonPoster || set.SelectedTypes.SpecialSeasonPoster
		types.Titlecard = types.Titlecard || set.SelectedTypes.Titlecard
	}
	// No poster is applied, so the Overlay label stays when it's only removed on a poster download
	mediaserver.AddLabelToMediaItem(ctx, item.MediaItem, types, false)
	return sonarr_radarr.HandleTags(ctx, item.MediaItem, types)
}

// infoError is the error of a failed step, nil when it worked
func infoError(Err logging.LogErrorInfo) error {
	if Err.Message == "" {
		return nil
	}
	if Err.Help != "" {
		return fmt.Errorf("%s. %s", Err.Message, Err.Help)
	}
	return errors.New(Err.Message)
}
