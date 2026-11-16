package downloadwindow

import (
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
)

// SubmitEntry is a media item and the set chosen for it in the download window
type SubmitEntry struct {
	Item        models.DBSavedItem `json:"item"`           // The media item with one set and its selected types
	AddToDBOnly bool               `json:"add_to_db_only"` // Saved without downloading
}

// SubmitRequest is what the download window downloads or saves
type SubmitRequest struct {
	Entries                   []SubmitEntry       `json:"entries"`
	AutoAddNewCollectionItems bool                `json:"auto_add_new_collection_items"`
	CollectionImages          *models.DBSavedItem `json:"collection_images,omitempty"` // A collection's own images, applied to its media server collection
}

// SubmitResult is what happened to an entry
type SubmitResult struct {
	JobID     int64               `json:"job_id,omitempty"`     // The Download Queue job downloading the item
	SavedItem *models.DBSavedItem `json:"saved_item,omitempty"` // The item, once it's saved without downloading
	Error     string              `json:"error,omitempty"`
}

// SubmitResponse is what happened to each entry, in the same order
type SubmitResponse struct {
	Results    []SubmitResult `json:"results"`
	Collection *SubmitResult  `json:"collection,omitempty"` // The collection images' job
}

// Replaced in tests
var addToQueue = downloadqueue.AddToQueueJob

// Submit adds the window's items to the Download Queue, or saves them without downloading.
// The queue jobs get each item's latest details when they run, so the window doesn't need to.
func Submit(ctx context.Context, req SubmitRequest) SubmitResponse {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Download Window: %d Items", len(req.Entries)), logging.LevelInfo)
	defer logAction.Complete()

	response := SubmitResponse{Results: make([]SubmitResult, len(req.Entries))}
	queued, saved, failed := 0, 0, 0
	for i, entry := range req.Entries {
		result := submitEntry(ctx, entry, req.AutoAddNewCollectionItems)
		response.Results[i] = result
		switch {
		case result.Error != "":
			failed++
			logAction.AppendWarning(fmt.Sprintf("%s_error", entry.Item.MediaItem.Title), result.Error)
		case result.JobID != 0:
			queued++
		default:
			saved++
		}
	}
	if req.CollectionImages != nil {
		item := *req.CollectionImages
		item.Source = models.SourceDownloadWindow
		result := queueItem(ctx, item)
		response.Collection = &result
	}
	logAction.AppendResult("queued", queued)
	logAction.AppendResult("saved", saved)
	logAction.AppendResult("failed", failed)
	return response
}

func submitEntry(ctx context.Context, entry SubmitEntry, autoAddNewCollectionItems bool) SubmitResult {
	if len(entry.Item.PosterSets) != 1 {
		return SubmitResult{Error: "Each item needs one set"}
	}
	if entry.AddToDBOnly {
		// The item's latest details are got here, the set is the one the window has
		savedItem, Err := Save(ctx, SaveRequest{
			MediaItem: entry.Item.MediaItem, PosterSet: entry.Item.PosterSets[0],
			AddToDBOnly: true, AutoAddNewCollectionItems: autoAddNewCollectionItems, RefreshMediaItem: true,
		})
		if Err.Message != "" {
			return SubmitResult{Error: errorText(Err)}
		}
		return SubmitResult{SavedItem: &savedItem}
	}
	item := entry.Item
	item.Source = models.SourceDownloadWindow
	item.PosterSets[0].AutoAddNewCollectionItems = autoAddNewCollectionItems
	return queueItem(ctx, item)
}

func queueItem(ctx context.Context, item models.DBSavedItem) SubmitResult {
	if invalid := downloadqueue.ValidateItem(item); invalid != nil {
		return SubmitResult{Error: invalid.Message}
	}
	jobID, Err := addToQueue(ctx, item)
	if Err.Message != "" {
		return SubmitResult{Error: errorText(Err)}
	}
	return SubmitResult{JobID: jobID}
}

// errorText is the error and how to fix it
func errorText(Err logging.LogErrorInfo) string {
	if Err.Help != "" {
		return Err.Message + ". " + Err.Help
	}
	return Err.Message
}
