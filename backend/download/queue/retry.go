package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"slices"
	"time"
)

// Set in tests
var (
	getHistoryEntry = database.GetDownloadHistoryEntry
	getDueRetries   = database.GetDueDownloadRetries
	markRetried     = database.MarkDownloadHistoryRetried
	stopRetries     = database.StopDownloadRetries
	countRetry      = database.CountDownloadRetry
	mediuxPaused    = mediux.PausedUntil
	getSavedSets    = database.GetAllSavedSets
	getQueueJobs    = database.GetAllDownloadQueueJobs
	addToQueue      = AddToQueue
	getLatestSet    = mediux.GetLatestSet

	saveDownloadedImage = database.SaveDownloadedImage
	saveCollection      = database.SaveCollectionImage
)

// RetryFailedDownload adds a failed download's set back to the Download Queue, from the item's saved set
func RetryFailedDownload(ctx context.Context, historyID int64) (title string, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Retry Failed Download %d", historyID), logging.LevelInfo)
	defer logAction.Complete()

	entry, found, Err := getHistoryEntry(ctx, historyID)
	if Err.Message != "" {
		return "", Err
	}
	if !found {
		logAction.SetError("This failed download no longer exists", "Refresh the page", map[string]any{"id": historyID})
		return "", *logAction.Error
	}

	// MediUX asked aura to slow down, so the set's latest images can't be got yet
	if until := mediuxPaused(); !until.IsZero() {
		logAction.SetError("MediUX asked aura to slow down", fmt.Sprintf("Retry after %s", until.Format(time.Kitchen)), map[string]any{"id": historyID})
		return entry.MediaItemTitle, *logAction.Error
	}

	alreadyQueued, Err := retryEntry(ctx, entry, true)
	if alreadyQueued {
		logAction.SetError(fmt.Sprintf("%s is already in the Download Queue", entry.MediaItemTitle), "Wait for it to finish", map[string]any{"id": historyID})
		return entry.MediaItemTitle, *logAction.Error
	}
	return entry.MediaItemTitle, Err
}

// retryDueDownloads adds the failed downloads due for an automatic retry back to the Download Queue
func retryDueDownloads(ctx context.Context) {
	ctx, ld := logging.CreateLoggingContext(logging.WithQuiet(ctx), "Download Queue Worker")
	logAction := ld.AddAction("Retry Failed Downloads", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	entries, Err := getDueRetries(ctx)
	if Err.Message == "" && len(entries) == 0 {
		ld.Discard()
		return
	}
	// MediUX asked aura to slow down, the retries wait until it allows them
	if until := mediuxPaused(); !until.IsZero() && Err.Message == "" {
		ld.Discard()
		return
	}
	ld.Show()
	defer ld.Log()
	defer logAction.Complete()

	for _, entry := range entries {
		key := fmt.Sprintf("%s (set %s)", entry.MediaItemTitle, entry.SetID)
		alreadyQueued, Err := retryEntry(ctx, entry, false)
		switch {
		case alreadyQueued:
			// Tried again on the next check
			logAction.AppendResult(key, "already in the Download Queue")
		case Err.Message == errNoLatestSet:
			// Counted as a retry, the next one tries MediUX again
			_ = countRetry(ctx, entry)
			logAction.AppendResult(key, "couldn't get the set from MediUX, retrying later")
		case Err.Message != "":
			// It can't be retried, like a set that isn't saved anymore
			_ = stopRetries(ctx, entry.ID)
		default:
			logAction.AppendResult(key, fmt.Sprintf("retry %d of %d", entry.RetryCount+1, len(database.DownloadRetryDelays)))
		}
	}
}

// errNoLatestSet is the error when MediUX didn't return the set's latest images
const errNoLatestSet = "Couldn't get the set's latest images from MediUX"

// retryEntry queues the failed set again with what added it, and counts the retry. alreadyQueued is whether the item is waiting in the Download Queue.
// manual is a retry from the Failed tab.
func retryEntry(ctx context.Context, entry database.DownloadHistoryEntry, manual bool) (alreadyQueued bool, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Retry %s", entry.MediaItemTitle), logging.LevelDebug)
	defer logAction.Complete()

	jobs, Err := getQueueJobs(ctx)
	if Err.Message != "" {
		return false, Err
	}
	if itemQueued(jobs, entry) {
		return true, logging.LogErrorInfo{}
	}

	item, set, Err := retrySet(ctx, entry)
	if Err.Message != "" {
		return false, Err
	}
	Err = addToQueue(ctx, models.DBSavedItem{
		MediaItem:  item,
		PosterSets: []models.DBPosterSetDetail{set},
		Source:     retrySource(entry),
		Retry:      &models.RetryInfo{Number: entry.RetryCount + 1, Manual: manual},
	})
	if Err.Message != "" {
		return false, Err
	}
	if Err = markRetried(ctx, entry.ID); Err.Message != "" {
		return false, Err
	}
	logAction.AppendResult("queued", fmt.Sprintf("%s set %s", entry.MediaItemTitle, set.ID))
	return false, logging.LogErrorInfo{}
}

// itemQueued is whether the failed download's item is waiting in the Download Queue
func itemQueued(jobs []database.DownloadQueueJob, entry database.DownloadHistoryEntry) bool {
	return slices.ContainsFunc(jobs, func(job database.DownloadQueueJob) bool {
		return job.TMDB_ID == entry.TMDB_ID && job.LibraryTitle == entry.LibraryTitle && job.Edition == entry.Edition &&
			(job.Status == "pending" || job.Status == "processing")
	})
}

// retrySource is what added the failed set. Failures from before the source was kept said only "retry", they're from the Download Window like the ones without a source.
func retrySource(entry database.DownloadHistoryEntry) string {
	if entry.Source == models.SourceRetry {
		return models.SourceDownloadWindow
	}
	return entry.Source
}

// retrySet is the failed download's saved set with its latest images, downloading only the ones that failed, and the item it's saved for
func retrySet(ctx context.Context, entry database.DownloadHistoryEntry) (item models.MediaItem, set models.DBPosterSetDetail, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Get the failed set of %s", entry.MediaItemTitle), logging.LevelDebug)
	defer logAction.Complete()

	// A failure from before a set was downloaded has nothing to retry
	if entry.SetID == "" {
		logAction.SetError(fmt.Sprintf("%s has no set to retry", entry.MediaItemTitle), "Download a set from the item's page", map[string]any{"id": entry.ID})
		return item, set, *logAction.Error
	}

	saved, Err := getSavedSets(ctx, models.DBFilter{
		ItemTMDB_ID:      entry.TMDB_ID,
		ItemLibraryTitle: entry.LibraryTitle,
		SetID:            entry.SetID,
		ItemsPerPage:     -1,
	})
	if Err.Message != "" {
		return item, set, Err
	}
	for _, savedItem := range saved.Items {
		if savedItem.MediaItem.Edition != entry.Edition {
			continue
		}
		for _, savedSet := range savedItem.PosterSets {
			if savedSet.ID != entry.SetID {
				continue
			}
			// The set's latest images, as images that failed before weren't saved. The saved set doesn't have them, so the retry waits.
			latest, latestErr := getLatestSet(ctx, savedSet.ID, savedSet.Type, savedItem.MediaItem)
			if latestErr.Message != "" || latest.ID != savedSet.ID {
				logAction.SetError(errNoLatestSet, "Try again later", map[string]any{"id": entry.ID, "error": latestErr.Message})
				return item, set, *logAction.Error
			}
			savedSet.PosterSet = latest
			// Only the images that failed, the others downloaded fine
			savedSet.OnlyImages = failedImages(latest.Images, entry.FailedImages)
			return savedItem.MediaItem, savedSet, logging.LogErrorInfo{}
		}
	}

	logAction.SetError(fmt.Sprintf("Set %s isn't saved for %s", entry.SetID, entry.MediaItemTitle), "Download the set again from the item's page", map[string]any{"id": entry.ID})
	return item, set, *logAction.Error
}

// failedImages is the set's images that failed, or nil to download the whole set when a failure isn't for one of its images
func failedImages(images []models.ImageFile, failed []models.ImageDownloadResult) []models.QueuedImage {
	if len(failed) == 0 {
		return nil
	}
	queued := []models.QueuedImage{}
	for _, failure := range failed {
		i := slices.IndexFunc(images, func(image models.ImageFile) bool {
			return image.Type == failure.ImageType && sameNumber(image.SeasonNumber, failure.SeasonNumber) && sameNumber(image.EpisodeNumber, failure.EpisodeNumber)
		})
		if failure.ImageType == "" || i < 0 {
			return nil
		}
		queued = append(queued, models.QueuedImage{
			ID:          images[i].ID,
			Type:        images[i].Type,
			ReasonTitle: "Retry",
			Reason:      "The image failed to download before",
		})
	}
	return queued
}

func sameNumber(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
