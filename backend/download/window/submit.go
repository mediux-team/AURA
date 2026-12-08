package downloadwindow

import (
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/mediaserver"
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
	CreateCollection          *CreateCollection   `json:"create_collection,omitempty"` // A collection to create first, the collection images are applied to it
}

// CreateCollection is a media server collection to create for the TMDB collection a movie is in
type CreateCollection struct {
	MovieTMDBID  string `json:"movie_tmdb_id"` // The movie the set is for
	LibraryTitle string `json:"library_title"`
	Title        string `json:"title"`
}

// SubmitResult is what happened to an entry
type SubmitResult struct {
	JobID     int64               `json:"job_id,omitempty"`     // The Download Queue job downloading the item
	SavedItem *models.DBSavedItem `json:"saved_item,omitempty"` // The item, once it's saved without downloading
	Error     string              `json:"error,omitempty"`
}

// SubmitResponse is what happened to each entry, in the same order
type SubmitResponse struct {
	Results           []SubmitResult         `json:"results"`
	Collection        *SubmitResult          `json:"collection,omitempty"`         // The collection images' job, or why the collection couldn't be created
	CreatedCollection *models.CollectionItem `json:"created_collection,omitempty"` // The collection created, or the one the library already had
	CollectionCreated bool                   `json:"collection_created,omitempty"` // Whether it was created, rather than already there
}

// Replaced in tests
var (
	addToQueue       = downloadqueue.AddToQueueJob
	createCollection = mediaserver.CreateCollectionForMovie
	fillCollection   = mediaserver.FillCollectionForMovie
)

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
	collectionImages := req.CollectionImages
	if req.CreateCollection != nil {
		create := req.CreateCollection
		collection, created, Err := createCollection(ctx, create.MovieTMDBID, create.LibraryTitle, create.Title)
		if Err.Message != "" {
			// The collection images have no collection to go to
			response.Collection = &SubmitResult{Error: errorText(Err)}
			collectionImages = nil
			logAction.AppendWarning("create_collection_error", Err.Message)
		} else {
			collection.MediaItems = nil
			response.CreatedCollection, response.CollectionCreated = &collection, created
			if collectionImages != nil && collectionImages.CollectionImages != nil {
				item := *collectionImages
				images := *item.CollectionImages
				images.Collection = collection
				item.CollectionImages = &images
				collectionImages = &item
			}
		}
	}
	if collectionImages != nil {
		item := *collectionImages
		// A collection you have gets the library's movies from its TMDB collection that it's missing
		if images := item.CollectionImages; images != nil && images.Collection.RatingKey != "" && !response.CollectionCreated {
			if added, Err := fillCollection(ctx, item.MediaItem.TMDB_ID, images.Collection); Err.Message != "" {
				logAction.AppendWarning("fill_collection_error", Err.Message)
			} else if added > 0 {
				logAction.AppendResult("added_to_collection", added)
			}
		}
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
