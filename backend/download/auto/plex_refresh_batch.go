package autodownload

import (
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"sync"
	"time"
)

// Plex refreshes a show's seasons and episodes one after another, so an item's refreshes wait plexRefreshBatchDelay
// for the next one, then go in the Download Queue as one job. They wait at most plexRefreshBatchMaxWait.
var (
	plexRefreshBatchDelay   = 5 * time.Second
	plexRefreshBatchMaxWait = 30 * time.Second
)

type plexRefreshBatch struct {
	item      models.MediaItem
	sets      []models.DBPosterSetDetail
	refreshes int
	started   time.Time
	timer     *time.Timer
}

var plexRefreshBatches = struct {
	sync.Mutex
	byItem map[string]*plexRefreshBatch // Key: item TMDB ID|library|edition
}{byItem: map[string]*plexRefreshBatch{}}

// Set in tests, false queues each item's refreshes only when flushPlexRefreshBatches is called
var plexRefreshBatchTimers = true

// batchPlexRefresh adds a refresh's saved images to the item's batch
func batchPlexRefresh(item models.MediaItem, updates []models.DBPosterSetDetail) {
	key := item.TMDB_ID + "|" + item.LibraryTitle + "|" + item.Edition
	plexRefreshBatches.Lock()
	defer plexRefreshBatches.Unlock()

	batch, ok := plexRefreshBatches.byItem[key]
	if !ok {
		batch = &plexRefreshBatch{started: time.Now()}
		plexRefreshBatches.byItem[key] = batch
	}
	batch.item = item
	batch.refreshes++
	for _, update := range updates {
		i := slices.IndexFunc(batch.sets, func(set models.DBPosterSetDetail) bool { return set.ID == update.ID })
		if i == -1 {
			batch.sets = append(batch.sets, update)
			continue
		}
		for _, image := range update.OnlyImages {
			if !slices.ContainsFunc(batch.sets[i].OnlyImages, func(queued models.QueuedImage) bool { return queued.ID == image.ID }) {
				batch.sets[i].OnlyImages = append(batch.sets[i].OnlyImages, image)
			}
		}
	}

	if !plexRefreshBatchTimers {
		return
	}
	wait := min(plexRefreshBatchDelay, plexRefreshBatchMaxWait-time.Since(batch.started))
	if batch.timer == nil {
		batch.timer = time.AfterFunc(wait, func() { queuePlexRefreshBatch(key, batch) })
	} else {
		batch.timer.Reset(wait)
	}
}

// queuePlexRefreshBatch puts the item's batch in the Download Queue as one job
func queuePlexRefreshBatch(key string, batch *plexRefreshBatch) {
	defer logging.RecoverPanic("Queue Plex Refresh Batch")
	plexRefreshBatches.Lock()
	// Not a newer batch of the item
	if plexRefreshBatches.byItem[key] != batch {
		plexRefreshBatches.Unlock()
		return
	}
	delete(plexRefreshBatches.byItem, key)
	plexRefreshBatches.Unlock()

	ctx, ld := logging.CreateLoggingContext(context.Background(), "Plex Event Listener")
	logAction := ld.AddAction("Queue Saved Images After Plex Refresh", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()

	images := 0
	for _, set := range batch.sets {
		images += len(set.OnlyImages)
	}
	logAction.AppendResult("refreshes", batch.refreshes)
	logAction.AppendResult("sets_queued", len(batch.sets))
	logAction.AppendResult("images_queued", images)
	if Err := addToQueue(ctx, models.DBSavedItem{MediaItem: batch.item, PosterSets: batch.sets, Source: models.SourcePlexRefresh}); Err.Message != "" {
		logAction.SetError("Failed to add the saved images to the Download Queue", Err.Message, nil)
		return
	}
	logAction.Complete()
}

// flushPlexRefreshBatches queues every item's batch now
func flushPlexRefreshBatches() {
	plexRefreshBatches.Lock()
	batches := map[string]*plexRefreshBatch{}
	for key, batch := range plexRefreshBatches.byItem {
		if batch.timer != nil {
			batch.timer.Stop()
		}
		batches[key] = batch
	}
	plexRefreshBatches.Unlock()
	for key, batch := range batches {
		queuePlexRefreshBatch(key, batch)
	}
}
