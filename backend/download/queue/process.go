package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/models"
	sonarr_radarr "aura/sonarr-radarr"
	"aura/utils"
	"context"
	"fmt"
	"slices"
	"time"
)

// claimNextJob atomically claims the next pending Download Queue Job. Returns
// false if there was no pending job to claim.
func claimNextJob(ctx context.Context) (job database.DownloadQueueJob, found bool) {
	// The worker runs on a bare background context, unlike HTTP handlers, so
	// create a logging context here for the DB calls below to attach to.
	ctx, ld := logging.CreateLoggingContext(logging.WithQuiet(ctx), "Download Queue Worker")
	claimAction := ld.AddAction("Claim Next Download Queue Job", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, claimAction)

	job, found, claimErr := database.ClaimNextDownloadQueueJob(ctx, workerID)
	claimAction.Complete()
	if claimErr.Message != "" {
		ld.Show()
		ld.Log()
		return job, false
	}
	// Damaged jobs were removed, so the log is kept and the queue page reloads
	if len(claimAction.Warnings) > 0 {
		ld.Show()
		ld.Log()
		QueueBroadcaster.Publish(QueueEvent{Type: "queue_reordered"})
	} else {
		// Only a failed claim is written
		ld.Discard()
	}
	if !found {
		return job, false
	}

	QueueBroadcaster.Publish(QueueEvent{Type: "job_started", Job: &job})
	return job, true
}

// jobProgress publishes how far a job is
type jobProgress struct {
	progress QueueProgress
}

func newJobProgress(jobID int64, title string, images []models.ImageFile) *jobProgress {
	progress := QueueProgress{JobID: jobID, MediaItemTitle: title, Active: []ProgressImage{}, Images: []ProgressImage{}, Total: len(images)}
	for _, image := range images {
		progress.Images = append(progress.Images, progressImage(image, ImageWaiting))
	}
	return &jobProgress{progress: progress}
}

func progressImage(image models.ImageFile, status string) ProgressImage {
	return ProgressImage{
		ID:            image.ID,
		ImageType:     image.Type,
		SeasonNumber:  image.SeasonNumber,
		EpisodeNumber: image.EpisodeNumber,
		Status:        status,
	}
}

// update adds an image that started, or counts one that finished
func (p *jobProgress) update(update mediaserver.ImageUpdate) {
	status := ImageDownloading
	if !update.Finished {
		p.progress.Active = append(p.progress.Active, progressImage(update.Image, ""))
	} else {
		if i := slices.IndexFunc(p.progress.Active, func(image ProgressImage) bool { return image.ID == update.Image.ID }); i >= 0 {
			p.progress.Active = slices.Delete(p.progress.Active, i, i+1)
		}
		p.progress.Done++
		status = ImageDone
		if update.Failed {
			p.progress.Failed++
			status = ImageFailed
		}
	}
	changed := progressImage(update.Image, status)
	if i := slices.IndexFunc(p.progress.Images, func(image ProgressImage) bool {
		return image.ID == changed.ID && image.ImageType == changed.ImageType
	}); i >= 0 {
		p.progress.Images[i] = changed
	}
	p.publish(&changed)
}

// publish sends the progress, with every image when changed is nil, or only the image that changed
func (p *jobProgress) publish(changed *ProgressImage) {
	progress := p.progress
	progress.Active = slices.Clone(p.progress.Active)
	progress.Images = nil
	progress.Changed = changed
	if changed == nil {
		progress.Images = slices.Clone(p.progress.Images)
	}
	QueueBroadcaster.Publish(QueueEvent{Type: "job_progress", Progress: &progress})
}

// processQueueJob downloads a job's images. When stop ends, the images that haven't started aren't downloaded and the job is removed.
func processQueueJob(ctx, stop context.Context, job database.DownloadQueueJob) {
	ctx, ld := logging.CreateLoggingContext(ctx, "Download Queue Processing")
	subAction := ld.AddAction(fmt.Sprintf("Processing Job %d: %s", job.ID, job.MediaItemTitle), logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, subAction)
	defer ld.Log()
	defer subAction.Complete()

	queueItem := job.Payload

	fileErrors := []string{}
	fileWarnings := []string{}
	appliedCount, failedCount := 0, 0

	finalize := func() {
		subAction.SetOutcome(jobOutcome(appliedCount, failedCount, len(fileErrors), len(fileWarnings)))
		status := "success"
		if len(fileErrors) > 0 {
			status = "error"
		} else if len(fileWarnings) > 0 {
			status = "warning"
		}

		_, libraryTitle, _, title := queueItem.QueueEntry()
		message := fmt.Sprintf("%s (%s)", title, libraryTitle)

		finishErr := database.FinishDownloadQueueJob(ctx, job.ID, status, message, fileErrors, fileWarnings)
		if finishErr.Message != "" {
			subAction.AppendWarning(fmt.Sprintf("job_%d", job.ID), "Failed to finalize Download Queue Job")
		}

		finishedJob := job
		finishedJob.Status = status
		finishedJob.ResultMessage = message
		finishedJob.ResultErrors = fileErrors
		finishedJob.ResultWarnings = fileWarnings
		QueueBroadcaster.Publish(QueueEvent{Type: "job_finished", Job: &finishedJob})

		// Clear the job from the queue regardless of outcome. Download History
		// is now the permanent record, so the queue only shows active jobs.
		_ = database.DeleteDownloadQueueJob(ctx, job.ID)
	}

	// The job was removed or the queue was cleared. The images already applied stay applied, but the sets aren't saved.
	stopped := func() {
		_, _, _, title := queueItem.QueueEntry()
		subAction.SetOutcomef("stopped, %s was removed from the Download Queue after %d images", title, appliedCount)
		_ = database.DeleteDownloadQueueJob(ctx, job.ID)
		QueueBroadcaster.Publish(QueueEvent{Type: "job_removed", Job: &database.DownloadQueueJob{ID: job.ID}})
	}

	// Only collection images, applied to their media server collection
	if queueItem.IsCollectionOnly() {
		progress := newJobProgress(job.ID, queueItem.CollectionImages.Collection.Title, queueItem.CollectionImages.Images)
		progress.publish(nil)
		applied, failed, reasons, errors, wasStopped := applyCollectionImages(ctx, stop, queueItem.CollectionImages, queueItem.Source, progress)
		appliedCount, failedCount = len(applied), len(failed)
		if wasStopped {
			stopped()
			return
		}
		fileErrors = append(fileErrors, errors...)
		sendCollectionNotification(ctx, queueItem, applied, failed, reasons, errors)
		finalize()
		return
	}

	if queueItem.MediaItem.RatingKey == "" || queueItem.MediaItem.Title == "" || queueItem.MediaItem.LibraryTitle == "" || queueItem.MediaItem.TMDB_ID == "" {
		reason := "Media Item missing required fields: ratingKey/title/libraryTitle/tmdbId"
		fileErrors = append(fileErrors, reason)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, reason)
		finalize()
		return
	}

	if len(queueItem.PosterSets) == 0 && !queueItem.HasCollectionImages() {
		reason := "No poster sets found"
		fileWarnings = append(fileWarnings, reason)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, reason)
		finalize()
		return
	}

	mediuxItemInfo, mErr := mediux.GetBaseItemInfoByTMDB_ID(queueItem.MediaItem.TMDB_ID, queueItem.MediaItem.Type)
	if mErr.Message != "" {
		fileWarnings = append(fileWarnings, fmt.Sprintf("MediUX lookup failed: %s", mErr.Message))
	}

	found, mediaErr := mediaserver.GetMediaItemDetails(ctx, &queueItem.MediaItem)
	if mediaErr.Message != "" || !found {
		fileErrors = append(fileErrors, mediaErr.Message)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, mediaErr.Message)
		finalize()
		return
	}

	// What is saved now, so an image that fails keeps what was saved before
	before := savedBeforeJob(ctx, queueItem.MediaItem)

	// A redownload gets the sets' latest images, as images that failed before weren't saved. A retry already has them.
	savedImagesUsed := map[string]bool{} // The sets MediUX didn't return, downloaded with their saved images
	if models.IsRedownload(queueItem.Source) && queueItem.Retry == nil {
		for i, posterSet := range queueItem.PosterSets {
			latest, latestErr := getLatestSet(ctx, posterSet.ID, posterSet.Type, queueItem.MediaItem)
			if latestErr.Message != "" || latest.ID != posterSet.ID {
				fileWarnings = append(fileWarnings, fmt.Sprintf("Couldn't get the latest images of set %s from MediUX, downloading the saved images", posterSet.ID))
				savedImagesUsed[posterSet.ID] = true
				continue
			}
			queueItem.PosterSets[i].PosterSet = latest
		}
	}

	// Images the job downloads, for the progress
	progress := newJobProgress(job.ID, queueItem.MediaItem.Title, jobImages(queueItem))
	progress.publish(nil)

	downloadedSets := map[string]bool{}
	failedImages := []models.ImageFile{}
	posterApplied := false
	for i, posterSet := range queueItem.PosterSets {
		if stop.Err() != nil {
			stopped()
			return
		}

		setErrors := []string{}
		setWarnings := []string{}
		if savedImagesUsed[posterSet.ID] {
			setWarnings = append(setWarnings, "MediUX didn't return the set's latest images, so the saved images were downloaded.")
		}
		imageResults := []models.ImageDownloadResult{}

		if posterSet.ID == "" || posterSet.Type == "" || posterSet.Title == "" {
			setErrors = append(setErrors, "poster set missing required fields: id/type/title")
			fileErrors = append(fileErrors, setErrors...)
			recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, posterSet, setErrors[0])
			SendNotification(ctx,
				setOutcome(ctx, queueItem.MediaItem, posterSet, nil, nil, setErrors, setWarnings),
				queueItem.MediaItem,
				posterSet,
				mediuxItemInfo.PosterURL,
				mediuxItemInfo.BackdropURL,
				queueItem.Source,
				queueItem.Retry,
			)
			continue
		}

		if !posterSet.SelectedTypes.Poster &&
			!posterSet.SelectedTypes.Backdrop &&
			!posterSet.SelectedTypes.SeasonPoster &&
			!posterSet.SelectedTypes.SpecialSeasonPoster &&
			!posterSet.SelectedTypes.Titlecard {
			setWarnings = append(setWarnings, "poster set has no selected image types")
			fileWarnings = append(fileWarnings, setWarnings...)
			recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, posterSet, setWarnings[0])
			SendNotification(ctx,
				setOutcome(ctx, queueItem.MediaItem, posterSet, nil, nil, setErrors, setWarnings),
				queueItem.MediaItem,
				posterSet,
				mediuxItemInfo.PosterURL,
				mediuxItemInfo.BackdropURL,
				queueItem.Source,
				queueItem.Retry,
			)
			continue
		}

		images := []models.ImageFile{}
		for idx, image := range models.SortImagesForApply(posterSet.Images) {
			if !models.IsKnownImageType(image.Type) {
				subAction.AppendWarning(fmt.Sprintf("job_%d_image_%d", job.ID, idx), fmt.Sprintf("Image has unrecognized type '%s'", image.Type))
				fileWarnings = append(fileWarnings, fmt.Sprintf("Image '%s' has unrecognized type '%s'", image.Src, image.Type))
				continue
			}
			// Only the selected types, for seasons and episodes the item has
			if !models.ImageIsSelected(queueItem.MediaItem, posterSet.SelectedTypes, image) {
				continue
			}
			// Only the images the job updates, when it updates some of the set
			if !posterSet.Downloads(image) {
				continue
			}
			images = append(images, image)
		}

		// Each image is saved as it downloads, so a job that stops keeps the images it applied
		onUpdate := func(update mediaserver.ImageUpdate) {
			progress.update(update)
			if update.Finished && !update.Failed {
				if _, Err := saveDownloadedImage(ctx, queueItem.MediaItem, posterSet.ID, update.Image); Err.Message != "" {
					subAction.AppendWarning(fmt.Sprintf("save_%s", update.Image.ID), Err.Message)
				}
			}
		}
		applyImages := mediaserver.ApplyImages
		if queueItem.Source == models.SourcePlexRefresh {
			// Plex refreshed the item on the main media server, the other media servers still have the images
			applyImages = mediaserver.ApplyImagesToMainMediaServer
		}
		results, updatedItem := applyImages(ctx, stop, queueItem.MediaItem, images, onUpdate)
		queueItem.MediaItem = updatedItem

		event := models.NewDownloadEvent(queueItem.MediaItem, posterSet.PosterSet, queueItem.Source, downloadKind(queueItem.Source))
		wasStopped := false
		downloaded := []models.ImageFile{}
		setFailed := []models.ImageFile{}
		setFailedReasons := []string{}
		for _, r := range results {
			if r.Stopped {
				wasStopped = true
				continue
			}
			result := models.ImageDownloadResult{
				ImageType:     r.Image.Type,
				SeasonNumber:  r.Image.SeasonNumber,
				EpisodeNumber: r.Image.EpisodeNumber,
				Success:       r.Err.Message == "",
			}
			if r.Err.Message != "" {
				setErrors = append(setErrors, fmt.Sprintf("%s: %s", utils.GetFileDownloadName(queueItem.MediaItem.Title, r.Image), r.Err.Message))
				result.FailureReason = r.Err.Message
				failedImages = append(failedImages, r.Image)
				setFailed = append(setFailed, r.Image)
				setFailedReasons = append(setFailedReasons, r.Err.Message)
			} else {
				downloaded = append(downloaded, r.Image)
			}
			event.AddImage(r.Image, r.Err.Message == "")
			imageResults = append(imageResults, result)
		}
		appliedCount += len(downloaded)
		failedCount += len(setFailed)
		database.RecordDownloadEvent(ctx, event)
		// Plex refreshes the item after the upload, which shouldn't apply the images again
		recordApplied(queueItem.MediaItem, downloaded, time.Now())
		downloadedSets[posterSet.ID] = len(downloaded) > 0
		posterApplied = posterApplied || appliedItemPoster(queueItem.MediaItem, downloaded)
		if wasStopped {
			stopped()
			return
		}

		// Only the images that downloaded are saved, so the ones that failed are tried again
		queueItem.PosterSets[i].Images = imagesToSave(posterSet.Images, results, before.images[posterSet.ID])

		recordDownloadHistory(ctx, queueItem.Source, queueItem.MediaItem, posterSet, imageResults, len(setWarnings))

		// Per-set notification (success/warning/error), after the history says whether the failures are retried
		outcome := setOutcome(ctx, queueItem.MediaItem, posterSet, downloaded, setFailed, setErrors, setWarnings)
		outcome.FailedReasons = setFailedReasons
		SendNotification(ctx,
			outcome,
			queueItem.MediaItem,
			posterSet,
			mediuxItemInfo.PosterURL,
			mediuxItemInfo.BackdropURL,
			queueItem.Source,
			queueItem.Retry,
		)

		fileErrors = append(fileErrors, setErrors...)
		fileWarnings = append(fileWarnings, setWarnings...)
	}

	// The collection's own poster and backdrop, applied to the media server collection and saved
	if queueItem.HasCollectionImages() {
		applied, failed, _, errors, wasStopped := applyCollectionImages(ctx, stop, queueItem.CollectionImages, queueItem.Source, progress)
		appliedCount += len(applied)
		failedCount += len(failed)
		if wasStopped {
			stopped()
			return
		}
		fileErrors = append(fileErrors, errors...)
	}

	// Only collection images, there are no sets to save
	if len(queueItem.PosterSets) == 0 {
		finalize()
		return
	}

	// A set keeps its saved date when none of its images downloaded
	for i, posterSet := range queueItem.PosterSets {
		queueItem.PosterSets[i].LastDownloaded = setDownloadDate(downloadedSets[posterSet.ID], before.dates[posterSet.ID])
	}
	// What a failed image was for stays as it was saved, so the next auto download check tries it again
	queueItem.MediaItem = keepChangesForFailedImages(queueItem.MediaItem, before.item, failedImages)
	upsertErr := database.UpsertSavedItem(ctx, queueItem)
	if upsertErr.Message != "" {
		fileErrors = append(fileErrors, upsertErr.Message)
		recordDownloadHistoryFailure(ctx, queueItem.Source, queueItem.MediaItem, models.DBPosterSetDetail{}, upsertErr.Message)
		finalize()
		return
	}

	// The sets this replaces are removed now the new sets are saved
	for _, setID := range queueItem.ReplaceSetIDs {
		if slices.ContainsFunc(queueItem.PosterSets, func(set models.DBPosterSetDetail) bool { return set.ID == setID }) {
			continue
		}
		if Err := database.DeletePosterSetForMediaItem(ctx, queueItem.MediaItem.TMDB_ID, queueItem.MediaItem.LibraryTitle, queueItem.MediaItem.Edition, setID); Err.Message != "" {
			fileWarnings = append(fileWarnings, fmt.Sprintf("Failed to remove the replaced set %s: %s", setID, Err.Message))
		}
	}

	finalize()

	// Handle any labels and tags asynchronously
	followUp := logging.FollowUp(ctx)
	go func() {
		defer logging.RecoverPanic("Download Queue Labels and Tags")
		ctx, ld := logging.CreateLoggingContext(followUp, "Labels and Tags")
		logAction := ld.AddAction("Handle Labels and Tags for Added Item", logging.LevelInfo)
		// The images are applied, a media server or Sonarr/Radarr that can't be reached is a warning
		logAction.FailuresAsWarnings()
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()
		selectedTypes := models.SelectedTypes{}
		for _, posterSet := range queueItem.PosterSets {
			selectedTypes.Poster = selectedTypes.Poster || posterSet.SelectedTypes.Poster
			selectedTypes.Backdrop = selectedTypes.Backdrop || posterSet.SelectedTypes.Backdrop
			selectedTypes.SeasonPoster = selectedTypes.SeasonPoster || posterSet.SelectedTypes.SeasonPoster
			selectedTypes.SpecialSeasonPoster = selectedTypes.SpecialSeasonPoster || posterSet.SelectedTypes.SpecialSeasonPoster
			selectedTypes.Titlecard = selectedTypes.Titlecard || posterSet.SelectedTypes.Titlecard
		}

		mediaserver.AddLabelToMediaItem(ctx, queueItem.MediaItem, selectedTypes, posterApplied)
		sonarr_radarr.HandleTags(ctx, queueItem.MediaItem, selectedTypes)
	}()
}

// jobOutcome says what a job did, like "12 images applied, 1 failed"
func jobOutcome(applied, failed, errors, warnings int) string {
	text := fmt.Sprintf("%d images applied", applied)
	if failed > 0 {
		text += fmt.Sprintf(", %d failed", failed)
	}
	if other := errors - failed; other > 0 {
		text += fmt.Sprintf(", %d errors", other)
	}
	if warnings > 0 {
		text += fmt.Sprintf(", %d warnings", warnings)
	}
	return text
}

// setOutcome is what the job did with a set, for its notification
func setOutcome(ctx context.Context, item models.MediaItem, set models.DBPosterSetDetail, applied, failed []models.ImageFile, errors, warnings []string) utils.DownloadOutcome {
	outcome := utils.DownloadOutcome{Applied: applied, Failed: failed, Errors: errors, Warnings: warnings}
	if len(errors) > 0 {
		next, retries := database.DownloadRetryState(ctx, item.TMDB_ID, item.LibraryTitle, item.Edition, set.ID)
		if next != nil {
			outcome.Retrying, outcome.RetryIn = true, time.Until(*next)
		}
		outcome.GaveUp, outcome.Tries = next == nil && retries >= len(database.DownloadRetryDelays), retries
	}
	return outcome
}

// appliedItemPoster is whether the item's own poster is among the downloaded images
func appliedItemPoster(item models.MediaItem, downloaded []models.ImageFile) bool {
	return slices.ContainsFunc(downloaded, func(image models.ImageFile) bool {
		return image.Type == "poster" && (image.ItemTMDB_ID == "" || image.ItemTMDB_ID == item.TMDB_ID)
	})
}

// applyCollectionImages applies a collection's own images to the media server collection, and returns what was applied and what failed
func applyCollectionImages(ctx, stop context.Context, images *models.QueuedCollectionImages, source string, progress *jobProgress) (applied, failed []models.ImageFile, reasons, errors []string, stopped bool) {
	collection := images.Collection
	event := models.NewCollectionDownloadEvent(collection, images.Set, source)
	defer func() { database.RecordDownloadEvent(ctx, event) }()
	for _, r := range mediaserver.ApplyCollectionImages(ctx, stop, collection, images.Images, progress.update) {
		if r.Stopped {
			stopped = true
			continue
		}
		if r.Err.Message != "" {
			errors = append(errors, fmt.Sprintf("%s %s: %s", collection.Title, r.Image.Type, r.Err.Message))
			failed, reasons = append(failed, r.Image), append(reasons, r.Err.Message)
		} else {
			saveCollectionImage(ctx, images, r.Image)
			applied = append(applied, r.Image)
		}
		event.AddImage(r.Image, r.Err.Message == "")
	}
	return applied, failed, reasons, errors, stopped
}

// sendCollectionNotification sends the notification of a job with only collection images, like a set's
func sendCollectionNotification(ctx context.Context, queueItem models.DBSavedItem, applied, failed []models.ImageFile, reasons, errors []string) {
	images := queueItem.CollectionImages
	if images.Set == nil {
		return
	}
	collectionID := images.CollectionID
	if collectionID == "" {
		collectionID = images.Collection.TMDB_ID
	}
	item := models.MediaItem{Title: images.Collection.Title, LibraryTitle: images.Collection.LibraryTitle, Type: "collection", TMDB_ID: collectionID}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: *images.Set}, OnlyImages: images.OnlyImages}
	// A collection download isn't retried, it's downloaded again from its set
	outcome := utils.DownloadOutcome{Applied: applied, Failed: failed, FailedReasons: reasons, Errors: errors, Redownload: true}
	SendNotification(ctx, outcome, item, set, "", "", queueItem.Source, queueItem.Retry)
}

// saveCollectionImage saves a collection image that was applied, so it shows as Saved and Auto Download updates it
func saveCollectionImage(ctx context.Context, images *models.QueuedCollectionImages, image models.ImageFile) {
	if images.Set == nil || images.Set.ID == "" {
		return
	}
	collectionID := images.CollectionID
	if collectionID == "" {
		// Emby, Jellyfin and Silo know the collection's TMDB ID
		collectionID = images.Collection.TMDB_ID
	}
	saved := database.SavedCollection{
		LibraryTitle:      images.Collection.LibraryTitle,
		CollectionTMDB_ID: collectionID,
		CollectionTitle:   images.Collection.Title,
		ImageType:         image.Type,
		SetID:             images.Set.ID,
		SetTitle:          images.Set.Title,
		SetCreator:        images.Set.Creator,
		ImageID:           image.ID,
		ServerRatingKey:   images.Collection.RatingKey,
	}
	if Err := saveCollection(ctx, saved); Err.Message != "" {
		logging.Event(ctx, logging.LevelWarn, "Failed to save a collection image", map[string]any{"collection": saved.CollectionTitle, "error": Err.Message})
	}
}

// recordDownloadHistory keeps a set's failed download in the history. A set that downloaded without failures clears its earlier ones instead.
func recordDownloadHistory(ctx context.Context, source string, mediaItem models.MediaItem, posterSet models.DBPosterSetDetail, imageResults []models.ImageDownloadResult, warningCount int) {
	succeeded := 0
	failedImages := []models.ImageDownloadResult{}
	for _, r := range imageResults {
		if r.Success {
			succeeded++
		} else {
			failedImages = append(failedImages, r)
		}
	}

	if succeeded == 0 && len(failedImages) == 0 {
		// Nothing was actually attempted for this set (e.g. all images filtered out); skip history.
		return
	}

	// The Saved Items page shows the successful downloads, the history only keeps failures
	if len(failedImages) == 0 {
		if deleteErr := database.DeleteDownloadHistoryForSet(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition, posterSet.ID); deleteErr.Message != "" {
			logging.Event(ctx, logging.LevelError, "Failed to clear earlier Download History failures", map[string]any{"error": deleteErr.Message})
		}
		return
	}

	entry := database.DownloadHistoryEntry{
		TMDB_ID:         mediaItem.TMDB_ID,
		LibraryTitle:    mediaItem.LibraryTitle,
		Edition:         mediaItem.Edition,
		MediaItemTitle:  mediaItem.Title,
		MediaItemYear:   mediaItem.Year,
		SetID:           posterSet.ID,
		SetTitle:        posterSet.Title,
		SetCreator:      posterSet.Creator,
		SelectedTypes:   posterSet.SelectedTypes,
		WarningCount:    warningCount,
		ImagesSucceeded: succeeded,
		ImagesFailed:    len(failedImages),
		FailedImages:    failedImages,
		Source:          source,
	}
	// A job that doesn't say what added it is from the Download Window
	entry.Source = models.DownloadSource(entry.Source)

	if insertErr := database.InsertDownloadHistoryEntry(ctx, entry); insertErr.Message != "" {
		logging.Event(ctx, logging.LevelError, "Failed to insert Download History entry", map[string]any{"error": insertErr.Message})
	}
}

func recordDownloadHistoryFailure(ctx context.Context, source string, mediaItem models.MediaItem, posterSet models.DBPosterSetDetail, reason string) {
	recordDownloadHistory(ctx, source, mediaItem, posterSet, []models.ImageDownloadResult{
		{FailureReason: reason},
	}, 0)
}

// jobImages is the images a job downloads, in the order they're downloaded, skipping the same sets and images as processQueueJob
func jobImages(queueItem models.DBSavedItem) (images []models.ImageFile) {
	images = []models.ImageFile{}
	for _, posterSet := range queueItem.PosterSets {
		if posterSet.ID == "" || posterSet.Type == "" || posterSet.Title == "" {
			continue
		}
		for _, image := range models.SortImagesForApply(posterSet.Images) {
			if models.IsKnownImageType(image.Type) && models.ImageIsSelected(queueItem.MediaItem, posterSet.SelectedTypes, image) && posterSet.Downloads(image) {
				images = append(images, image)
			}
		}
	}
	if queueItem.HasCollectionImages() {
		images = append(images, queueItem.CollectionImages.Images...)
	}
	return images
}

// countJobImages counts the images a job downloads
func countJobImages(queueItem models.DBSavedItem) int {
	return len(jobImages(queueItem))
}

// downloadKind is what a job from the source counts as in the statistics
func downloadKind(source string) string {
	switch source {
	case models.SourceAutoDownload, models.SourceUpdatedSets, models.SourceAutoRecheck:
		return models.DownloadKindUpdate
	case models.SourceSonarrWebhook, models.SourcePlexRefresh:
		return models.DownloadKindReapply
	}
	return models.DownloadKindDownload
}

// savedBefore is what was saved for the item before the job
type savedBefore struct {
	item   *models.MediaItem                      // nil when the item isn't saved yet
	images map[string]map[string]models.ImageFile // By set ID and image
	dates  map[string]time.Time                   // When each set was last downloaded, by set ID
}

// savedBeforeJob is what is saved for the item now
func savedBeforeJob(ctx context.Context, item models.MediaItem) (before savedBefore) {
	before.images = map[string]map[string]models.ImageFile{}
	before.dates = map[string]time.Time{}
	saved, Err := getSavedSets(ctx, models.DBFilter{ItemTMDB_ID: item.TMDB_ID, ItemLibraryTitle: item.LibraryTitle, ItemsPerPage: -1})
	if Err.Message != "" {
		return before
	}
	for _, savedItem := range saved.Items {
		if savedItem.MediaItem.Edition != item.Edition {
			continue
		}
		before.item = &savedItem.MediaItem
		for _, set := range savedItem.PosterSets {
			images := map[string]models.ImageFile{}
			for _, image := range set.Images {
				images[imageKey(image)] = image
			}
			before.images[set.ID] = images
			before.dates[set.ID] = set.LastDownloaded
		}
	}
	return before
}

// setDownloadDate is when a set was last downloaded after the job, a new set is saved with now
func setDownloadDate(downloaded bool, saved time.Time) time.Time {
	if downloaded || saved.IsZero() {
		return time.Now()
	}
	return saved
}

// keepChangesForFailedImages is the item to save, with the file, season or episode a failed image was for kept as it was saved
func keepChangesForFailedImages(item models.MediaItem, saved *models.MediaItem, failed []models.ImageFile) models.MediaItem {
	if saved == nil || len(failed) == 0 {
		return item
	}
	item = item.Clone()
	for _, image := range failed {
		switch image.Type {
		case "poster", "backdrop":
			if item.Movie != nil && saved.Movie != nil {
				item.Movie.File = saved.Movie.File
			}
			if item.Series != nil && saved.Series != nil {
				item.Series.Location = saved.Series.Location
			}
		case "season_poster", "titlecard":
			if item.Series == nil || image.SeasonNumber == nil {
				continue
			}
			number := *image.SeasonNumber
			savedSeason := findSeason(saved.Series, number)
			if savedSeason == nil {
				// A new season is left out, so it's still new
				item.Series.Seasons = slices.DeleteFunc(item.Series.Seasons, func(s models.MediaItemSeason) bool { return s.SeasonNumber == number })
				continue
			}
			season := findSeason(item.Series, number)
			if image.Type != "titlecard" || season == nil || image.EpisodeNumber == nil {
				continue
			}
			episodeNumber := *image.EpisodeNumber
			savedEpisode := findEpisode(savedSeason, episodeNumber)
			if savedEpisode == nil {
				// A new episode is left out, so it's still new
				season.Episodes = slices.DeleteFunc(season.Episodes, func(e models.MediaItemEpisode) bool { return e.EpisodeNumber == episodeNumber })
				continue
			}
			if episode := findEpisode(season, episodeNumber); episode != nil {
				episode.File = savedEpisode.File
			}
		}
	}
	return item
}

func findSeason(series *models.MediaItemSeries, number int) *models.MediaItemSeason {
	if series == nil {
		return nil
	}
	for i := range series.Seasons {
		if series.Seasons[i].SeasonNumber == number {
			return &series.Seasons[i]
		}
	}
	return nil
}

func findEpisode(season *models.MediaItemSeason, number int) *models.MediaItemEpisode {
	for i := range season.Episodes {
		if season.Episodes[i].EpisodeNumber == number {
			return &season.Episodes[i]
		}
	}
	return nil
}

// imagesToSave is the set's images to save after downloading. A failed image keeps what was saved before, or isn't saved if it's new to the set.
func imagesToSave(setImages []models.ImageFile, results []mediaserver.ImageResult, previous map[string]models.ImageFile) []models.ImageFile {
	failed := map[string]bool{}
	for _, result := range results {
		if result.Err.Message != "" {
			failed[imageKey(result.Image)] = true
		}
	}
	images := make([]models.ImageFile, 0, len(setImages))
	for _, image := range setImages {
		if !failed[imageKey(image)] {
			images = append(images, image)
			continue
		}
		if old, ok := previous[imageKey(image)]; ok {
			images = append(images, old)
		}
	}
	return images
}

func imageKey(image models.ImageFile) string {
	return image.Type + "|" + image.ID
}
