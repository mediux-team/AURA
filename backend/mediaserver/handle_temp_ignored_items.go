package mediaserver

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"context"
	"slices"
)

func HandleTempIgnoredItems(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Handling Temp Ignored Items", logging.LevelInfo)
	defer logAction.Complete()

	Err = logging.LogErrorInfo{}

	// Get all temp ignored items from the database
	tempIgnoredItems, dbErr := database.GetTempIgnoredItems(ctx)
	if dbErr.Message != "" {
		return dbErr
	}

	for _, mediaItem := range tempIgnoredItems {
		var sets []models.SetRef
		switch mediaItem.Type {
		case "movie":
			setItems := map[string]models.IncludedItem{}
			// For Movies, we get Movie Sets and Movie Collection Sets
			movieSets, _ := mediux.GetMovieItemSets(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition, &setItems)
			collectionSets, _ := mediux.GetMovieItemCollectionSets(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition, &setItems)
			sets = append(movieSets, collectionSets...)
		case "show":
			sets, _, _ = mediux.GetShowItemSets(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition)
		}
		numOfSets := len(sets)

		// If the item has sets, we can remove it from the temp ignored items
		if numOfSets > 0 && mediaItem.IgnoredMode == "until-set-available" {
			dbErr = database.StopIgnoringMediaItem(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition)
			if dbErr.Message != "" {
				logging.LOGGER.Error().Timestamp().Str("tmdb_id", mediaItem.TMDB_ID).Str("library_title", mediaItem.LibraryTitle).Str("error", dbErr.Message).Msg("Failed to stop ignoring media item")
				continue
			}
			logging.LOGGER.Info().Timestamp().Str("tmdb_id", mediaItem.TMDB_ID).Str("library_title", mediaItem.LibraryTitle).Msgf("Stopped ignoring media item %s because %d are now available", mediaItem.Title, numOfSets)
			logging.Go("Temp Ignored Item Notification", func() { sendNotification(mediaItem, sets, false) })
		} else if numOfSets > 0 && mediaItem.IgnoredMode == "until-new-set-available" {
			// For "until-new-set-available" mode, we need to check if there are new sets available compared to the current sets when the item was ignored
			if numOfSets > len(mediaItem.IgnoredSets) {
				dbErr = database.StopIgnoringMediaItem(ctx, mediaItem.TMDB_ID, mediaItem.LibraryTitle, mediaItem.Edition)
				if dbErr.Message != "" {
					logging.LOGGER.Error().Timestamp().Str("tmdb_id", mediaItem.TMDB_ID).Str("library_title", mediaItem.LibraryTitle).Str("error", dbErr.Message).Msg("Failed to stop ignoring media item")
					continue
				}
				logging.LOGGER.Info().Timestamp().Str("tmdb_id", mediaItem.TMDB_ID).Str("library_title", mediaItem.LibraryTitle).Int("current_sets", len(mediaItem.IgnoredSets)).Int("new_sets", numOfSets).Msgf("New sets are available for media item %s, there are now %d sets available compared to %d sets when the item was ignored", mediaItem.Title, numOfSets, len(mediaItem.IgnoredSets))
				// The sets it didn't have when it was ignored
				newSets := slices.DeleteFunc(slices.Clone(sets), func(set models.SetRef) bool { return slices.Contains(mediaItem.IgnoredSets, set.ID) })
				logging.Go("Temp Ignored Item Notification", func() { sendNotification(mediaItem, newSets, true) })
			}
		}
	}

	return Err
}

// sendNotification says the ignored item has sets now. sets is every set, or only the new ones when newSets is true.
func sendNotification(mediaItem models.MediaItem, sets []models.SetRef, newSets bool) {
	// If notifications are disabled, skip
	if !config.Current.Notifications.Enabled {
		logging.LOGGER.Debug().Timestamp().Msg("Notifications are disabled, skipping app start notification")
		return
	}

	// If notification providers are not configured, skip
	if len(config.Current.Notifications.Providers) == 0 {
		logging.LOGGER.Debug().Timestamp().Msg("No notification providers configured, skipping app start notification")
		return
	}

	// If new sets available for ignored items notification is disabled, skip
	template := config.Current.Notifications.NotificationTemplate.NewSetsAvailableForIgnoredItems
	if !template.Enabled {
		logging.LOGGER.Debug().Timestamp().Msg("New sets available for ignored items notification is disabled, skipping notification")
		return
	}

	vars := utils.TemplateVars_NewSetsAvailableForIgnoredItems(mediaItem, sets, newSets)
	msg := IgnoredItemMessage(mediaItem, sets)
	msg.Title = utils.RenderTemplate(template.Title, vars)
	msg.Body = utils.RenderTemplate(template.Message, vars)
	if template.IncludeImage {
		// The item's own poster
		if mediuxInfo, Err := mediux.GetBaseItemInfoByTMDB_ID(mediaItem.TMDB_ID, mediaItem.Type); Err.Message == "" {
			msg.ImageURL = mediuxInfo.PosterURL
		}
	}

	ctx, ld := logging.CreateLoggingContext(context.Background(), "Notification - Send Temp Ignored Item Update")
	logAction := ld.AddAction("Sending Temp Ignored Item Update Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}

// ignoredItemSetLinks is how many sets an ignored item's notification links to
const ignoredItemSetLinks = 3

// IgnoredItemMessage is an ignored item's notification without its text: the item, a link to each set by its creator, and its other sets
func IgnoredItemMessage(mediaItem models.MediaItem, sets []models.SetRef) notification.Message {
	page := mediux.TitlePageURL(mediaItem.Type, mediaItem.TMDB_ID)
	msg := notification.Message{
		Item:    notification.ItemName(mediaItem.Title, mediaItem.Year),
		ItemURL: page,
		Library: mediaItem.LibraryTitle,
	}
	for _, set := range sets[:min(len(sets), ignoredItemSetLinks)] {
		msg.Links = append(msg.Links, notification.Link{Label: set.Creator, URL: mediux.SetPageURL(set.Type, set.ID)})
	}
	msg.Links = append(msg.Links, notification.Link{Label: "All Sets", URL: page})
	return msg
}

func getMainImage(images []models.ImageFile) models.ImageFile {
	hasPosterImage := false
	hasBackdropImage := false
	var posterImage models.ImageFile
	var backdropImage models.ImageFile
	for _, image := range images {
		switch image.Type {
		case "poster":
			hasPosterImage = true
			posterImage = image
		case "backdrop":
			hasBackdropImage = true
			backdropImage = image
		}
	}

	if hasPosterImage {
		return posterImage
	} else if hasBackdropImage {
		return backdropImage
	}
	return images[0]
}
