// Package downloadwindow is what the download window does on the server: it saves sets and adds them to the Download Queue
package downloadwindow

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/models"
	sonarr_radarr "aura/sonarr-radarr"
	"context"
)

// SaveRequest is a media item and a set to save
type SaveRequest struct {
	MediaItem                 models.MediaItem
	PosterSet                 models.DBPosterSetDetail
	AddToDBOnly               bool     // Saved without downloading, and without labels or tags
	AutoAddNewCollectionItems bool     //
	DownloadedImageIDs        []string // Images that were downloaded, for the statistics
	FailedImages              int      // Images that couldn't be downloaded
	Complete                  bool     // The media item and the set are complete. Otherwise both are got again.
	RefreshMediaItem          bool     // Only the media item is got again, the set is complete
}

// Replaced in tests
var (
	getMediaItemDetails = mediaserver.GetMediaItemDetails
	upsertSavedItem     = database.UpsertSavedItem
)

// Save saves the set for the media item. Unless it's only added to the database, the item's labels and tags are added.
func Save(ctx context.Context, req SaveRequest) (models.DBSavedItem, logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Save Item", logging.LevelInfo)
	defer logAction.Complete()

	if req.MediaItem.TMDB_ID == "" || req.MediaItem.LibraryTitle == "" {
		logAction.SetError("Invalid Media Item Data", "TMDB ID and Library Title are required", map[string]any{
			"tmdb_id": req.MediaItem.TMDB_ID, "library_title": req.MediaItem.LibraryTitle,
		})
		return models.DBSavedItem{}, *logAction.Error
	}
	if req.PosterSet.ID == "" || req.PosterSet.Type == "" {
		logAction.SetError("Invalid Poster Set Data", "Each Poster Set must have an ID and Type", map[string]any{
			"tmdb_id": req.MediaItem.TMDB_ID, "library_title": req.MediaItem.LibraryTitle, "poster_set": req.PosterSet,
		})
		return models.DBSavedItem{}, *logAction.Error
	}

	fullSet := req.PosterSet
	fullSet.AutoAddNewCollectionItems = req.AutoAddNewCollectionItems
	if !req.Complete || req.RefreshMediaItem {
		// Get the MediaItem details from the Media Server
		found, Err := getMediaItemDetails(ctx, &req.MediaItem)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return models.DBSavedItem{}, *logAction.Error
		}
		if !found {
			logAction.SetError("Media Item not found on Media Server", "Make sure the media item exists on the connected media server", map[string]any{
				"tmdb_id": req.MediaItem.TMDB_ID, "library_title": req.MediaItem.LibraryTitle,
			})
			return models.DBSavedItem{}, *logAction.Error
		}
	}
	if !req.Complete && !req.RefreshMediaItem {
		// We also need a full PosterSet with ImageFiles
		set, Err := fullPosterSet(ctx, req)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return models.DBSavedItem{}, *logAction.Error
		}
		fullSet.PosterSet = set
	}

	saveItem := models.DBSavedItem{MediaItem: req.MediaItem, PosterSets: []models.DBPosterSetDetail{fullSet}}
	if Err := upsertSavedItem(ctx, saveItem); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return models.DBSavedItem{}, *logAction.Error
	}

	// The item's saved sets in the cache, after the request has finished
	cacheCtx := context.WithoutCancel(ctx)
	go func() {
		defer logging.RecoverPanic("Update Saved Sets in the Cache")
		_, _, dbSets, _ := database.CheckIfMediaItemExists(cacheCtx, saveItem.MediaItem.TMDB_ID, saveItem.MediaItem.LibraryTitle, saveItem.MediaItem.Edition)
		cached := saveItem.MediaItem
		cached.DBSavedSets = dbSets
		cache.LibraryStore.UpdateMediaItem(cached.LibraryTitle, &cached)
	}()
	database.RecordDownloadEvent(ctx, downloadWindowEvent(req, fullSet))

	if req.AddToDBOnly {
		return saveItem, logging.LogErrorInfo{}
	}

	// Handle any labels and tags asynchronously
	followUp := logging.FollowUp(ctx)
	go func() {
		defer logging.RecoverPanic("Labels and Tags Handling")
		ctx, ld := logging.CreateLoggingContext(followUp, "Labels and Tags")
		logAction := ld.AddAction("Handle Labels and Tags for Added Item", logging.LevelInfo)
		// The images are applied, a media server or Sonarr/Radarr that can't be reached is a warning
		logAction.FailuresAsWarnings()
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		// The Download Queue applies the images, and handles the Overlay label then
		mediaserver.AddLabelToMediaItem(ctx, saveItem.MediaItem, fullSet.SelectedTypes, false)
		sonarr_radarr.HandleTags(ctx, saveItem.MediaItem, fullSet.SelectedTypes)
	}()
	return saveItem, logging.LogErrorInfo{}
}

// fullPosterSet gets the set again from MediUX, with its images
func fullPosterSet(ctx context.Context, req SaveRequest) (models.PosterSet, logging.LogErrorInfo) {
	switch req.PosterSet.Type {
	case "show":
		set, _, Err := mediux.GetShowSetByID(ctx, req.PosterSet.ID, req.MediaItem.LibraryTitle, req.MediaItem.Edition)
		return set.PosterSet, Err
	case "movie":
		set, _, Err := mediux.GetMovieSetByID(ctx, req.PosterSet.ID, req.MediaItem.LibraryTitle, req.MediaItem.Edition)
		return set.PosterSet, Err
	case "collection":
		set, _, Err := mediux.GetMovieCollectionSetByID(ctx, req.PosterSet.ID, req.MediaItem.TMDB_ID, req.MediaItem.LibraryTitle, req.MediaItem.Edition, true)
		return set.PosterSet, Err
	}
	return models.PosterSet{}, logging.LogErrorInfo{Message: "Invalid Poster Set Type", Help: "Poster Set type must be either 'show', 'movie' or 'collection'"}
}

// downloadWindowEvent counts the images the download window downloaded for the set.
// Without the downloaded images, the item's images of the selected types are counted.
func downloadWindowEvent(req SaveRequest, set models.DBPosterSetDetail) models.DownloadEvent {
	event := models.NewDownloadEvent(req.MediaItem, set.PosterSet, models.SourceDownloadWindow, models.DownloadKindDownload)
	if req.AddToDBOnly {
		event.Kind = models.DownloadKindSaved
		return event
	}
	downloaded := map[string]bool{}
	for _, id := range req.DownloadedImageIDs {
		downloaded[id] = true
	}
	event.Estimated = req.DownloadedImageIDs == nil
	for _, image := range set.Images {
		if image.ItemTMDB_ID != "" && image.ItemTMDB_ID != req.MediaItem.TMDB_ID {
			continue
		}
		if downloaded[image.ID] || (event.Estimated && models.ImageIsSelected(req.MediaItem, set.SelectedTypes, image)) {
			event.AddImage(image, true)
		}
	}
	event.ImagesFailed += req.FailedImages
	return event
}
