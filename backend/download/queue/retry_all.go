package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"time"
)

// Set in tests
var getAllFailures = func(ctx context.Context) ([]database.DownloadHistoryEntry, logging.LogErrorInfo) {
	entries, _, Err := database.GetDownloadHistory(ctx, "", -1, 0)
	return entries, Err
}

// RetryAllResult is what Retry All did
type RetryAllResult struct {
	Jobs          int `json:"jobs"`           // Download Queue jobs added, one for each item
	Retried       int `json:"retried"`        // Failed downloads added back to the Download Queue
	AlreadyQueued int `json:"already_queued"` // Failed downloads whose item was already waiting in the Download Queue
	Failed        int `json:"failed"`         // Failed downloads that couldn't be retried
}

// retryingAll is whether Retry All is running, so it only runs once at a time
var retryingAll atomic.Bool

// RetryAllFailedDownloads adds every failed download back to the Download Queue in a background task.
// An item's failed sets go in one job.
func RetryAllFailedDownloads(ctx context.Context) (tasks.Task, error) {
	if until := mediuxPaused(); !until.IsZero() {
		return tasks.Task{}, fmt.Errorf("MediUX asked aura to slow down, retry after %s", until.Format(time.Kitchen))
	}
	failures, Err := getAllFailures(ctx)
	if Err.Message != "" {
		return tasks.Task{}, errors.New(Err.Message)
	}
	if len(failures) == 0 {
		return tasks.Task{}, errors.New("there are no failed downloads")
	}
	if !retryingAll.CompareAndSwap(false, true) {
		return tasks.Task{}, errors.New("the failed downloads are already being retried")
	}

	noun := "downloads"
	if len(failures) == 1 {
		noun = "download"
	}
	return tasks.Start(tasks.KindRetryAllFailed, fmt.Sprintf("Retry %d failed %s", len(failures), noun), len(failures), func(task *tasks.Handle) {
		defer retryingAll.Store(false)
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Download History - Retry All")
		logAction := ld.AddAction(fmt.Sprintf("Retry %d Failed Downloads", len(failures)), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		result, err := retryAll(ctx, failures, task)
		logAction.AppendResult("result", result)
		if err != nil {
			logAction.SetError("Stopped retrying the failed downloads", err.Error(), nil)
			task.Fail(err)
			return
		}
		logAction.Complete()
		task.Finish(result)
	}), nil
}

// retryAll queues each item's failed sets as one job, newest failure first
func retryAll(ctx context.Context, failures []database.DownloadHistoryEntry, task *tasks.Handle) (result RetryAllResult, err error) {
	jobs, Err := getQueueJobs(ctx)
	if Err.Message != "" {
		return result, errors.New(Err.Message)
	}

	// Each item's failures, in the order the items first fail
	byItem := map[string][]database.DownloadHistoryEntry{}
	order := []string{}
	for _, entry := range failures {
		key := entry.TMDB_ID + "|" + entry.LibraryTitle + "|" + entry.Edition
		if _, seen := byItem[key]; !seen {
			order = append(order, key)
		}
		byItem[key] = append(byItem[key], entry)
	}

	done := 0
	for _, key := range order {
		entries := byItem[key]
		title := entries[0].MediaItemTitle
		task.Progress(done, title)
		done += len(entries)

		// MediUX asked aura to slow down, the rest keep their automatic retries
		if until := mediuxPaused(); !until.IsZero() {
			return result, fmt.Errorf("MediUX asked aura to slow down, retry the rest after %s", until.Format(time.Kitchen))
		}
		if itemQueued(jobs, entries[0]) {
			result.AlreadyQueued += len(entries)
			continue
		}

		var item models.MediaItem
		sets := []models.DBPosterSetDetail{}
		retried := []database.DownloadHistoryEntry{}
		for _, entry := range entries {
			setItem, set, Err := retrySet(ctx, entry)
			if Err.Message != "" {
				result.Failed++
				task.AddError(fmt.Sprintf("%s: %s", title, Err.Message))
				continue
			}
			item = setItem
			sets = addRetrySet(sets, set)
			retried = append(retried, entry)
		}
		if len(retried) == 0 {
			continue
		}

		// The newest failure says what added the job, and the most retries counts this one
		number := 0
		for _, entry := range retried {
			number = max(number, entry.RetryCount+1)
		}
		Err := addToQueue(ctx, models.DBSavedItem{
			MediaItem:  item,
			PosterSets: sets,
			Source:     retrySource(retried[0]),
			Retry:      &models.RetryInfo{Number: number, Manual: true},
		})
		if Err.Message != "" {
			result.Failed += len(retried)
			task.AddError(fmt.Sprintf("%s: %s", title, Err.Message))
			continue
		}
		for _, entry := range retried {
			_ = markRetried(ctx, entry.ID)
		}
		result.Jobs++
		result.Retried += len(retried)
	}
	task.Progress(done, "")
	return result, nil
}

// addRetrySet adds a failed set to an item's job. A set that failed more than once downloads the images of each failure, or the whole set if one was.
func addRetrySet(sets []models.DBPosterSetDetail, set models.DBPosterSetDetail) []models.DBPosterSetDetail {
	i := slices.IndexFunc(sets, func(existing models.DBPosterSetDetail) bool { return existing.ID == set.ID })
	if i < 0 {
		return append(sets, set)
	}
	if sets[i].OnlyImages == nil || set.OnlyImages == nil {
		sets[i].OnlyImages = nil
		return sets
	}
	for _, image := range set.OnlyImages {
		if !slices.ContainsFunc(sets[i].OnlyImages, func(queued models.QueuedImage) bool { return queued.ID == image.ID }) {
			sets[i].OnlyImages = append(sets[i].OnlyImages, image)
		}
	}
	return sets
}
