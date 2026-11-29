package mediaserver

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"context"
)

func CheckForMediaItemChanges(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Checking for Media Item changes", logging.LevelDebug)
	defer logAction.Complete()

	// Get all MediaItems from the database
	dbMediaItems, logErr := database.GetAllMediaItemsWithFlags(ctx)
	if logErr.Message != "" {
		logAction.SetError("Failed to retrieve MediaItems from database", "", map[string]any{"error": logErr.Message})
		return *logAction.Error
	}

	// Compare each DB MediaItem's RatingKey with the Cache's RatingKey
	// If different, update the DB MediaItem's RatingKey
	// A DB MediaItem without Saved Sets that is not Ignored is removed by the library load
	// If a DB MediaItem is not found in the Cache AND it has Saved Sets, this is an item we want to keep in the DB but we should send a notification about it so the user can investigate
	// If a DB MediaItem is not found in the Cache AND it is Temp Ignored, this is an item we can remove from the DB
	for _, dbItem := range dbMediaItems {
		// The library load keeps the library's other items up to date
		if !dbItem.HasSavedSet && !dbItem.IsIgnored {
			continue
		}

		cachedItem, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(dbItem.LibraryTitle, dbItem.TMDB_ID, dbItem.Edition)
		if !found {
			// The exact (tmdb_id, edition) pair wasn't found
			// Check if its there under a different Edition
			// If so, this is an edition change, not a removal, reconcile it.
			if editionChangedItem, editionChangedFound := cache.LibraryStore.GetMediaItemFromSectionByTMDBID(dbItem.LibraryTitle, dbItem.TMDB_ID); editionChangedFound && editionChangedItem.Edition != dbItem.Edition {
				logging.LOGGER.Info().Timestamp().Str("tmdb_id", dbItem.TMDB_ID).Str("library_title", dbItem.LibraryTitle).
					Str("old_edition", dbItem.Edition).Str("new_edition", editionChangedItem.Edition).
					Msg("MediaItem Edition changed on media server - reconciling instead of treating as removed")

				reconcileErr := database.ReconcileMediaItemEdition(ctx, dbItem.TMDB_ID, dbItem.LibraryTitle, dbItem.Edition, *editionChangedItem)
				if reconcileErr.Message != "" {
					logAction.AppendWarning("reconcile_edition_error", reconcileErr.Message)
				} else {
					logAction.AppendResult("reconciled_editions", map[string]any{
						"tmdb_id":       dbItem.TMDB_ID,
						"library_title": dbItem.LibraryTitle,
						"old_edition":   dbItem.Edition,
						"new_edition":   editionChangedItem.Edition,
					})
				}
				continue
			}

			mediaItem := models.MediaItem{
				TMDB_ID:      dbItem.TMDB_ID,
				LibraryTitle: dbItem.LibraryTitle,
				Edition:      dbItem.Edition,
				Title:        dbItem.Title,
				Year:         dbItem.Year,
				Type:         dbItem.Type,
			}
			// Only the first time the item is missing, the library load or this check marks it as not on the server
			firstTime := dbItem.OnServer || database.TakeNewlyMissing(dbItem.TMDB_ID, dbItem.LibraryTitle, dbItem.Edition)
			if dbItem.HasSavedSet {
				// If the item is not found in the cache AND it has Saved Sets
				logging.LOGGER.Warn().Timestamp().Str("tmdb_id", dbItem.TMDB_ID).Str("library_title", dbItem.LibraryTitle).Msg("MediaItem not found in cache but has Saved Sets")
			} else if dbItem.IsIgnored {
				// If the item is not found in the cache AND it is ignored, we can just remove it from the DB
				logging.LOGGER.Warn().Timestamp().Str("tmdb_id", dbItem.TMDB_ID).Str("library_title", dbItem.LibraryTitle).Msg("MediaItem not found in cache but is ignored - removing from database")
				database.DeleteMediaItemAndIgnoredStatus(ctx, dbItem.TMDB_ID, dbItem.LibraryTitle, dbItem.Edition)
				firstTime = true
			}
			logging.LOGGER.Trace().Timestamp().Str("tmdb_id", dbItem.TMDB_ID).Str("library_title", dbItem.LibraryTitle).Str("title", dbItem.Title).Msg("Checking Media Item for changes")

			// Update the Media Item on Server in the DB
			if dbItem.OnServer {
				updateErr := database.UpdateMediaItemOnServer(ctx, dbItem.TMDB_ID, dbItem.LibraryTitle, dbItem.Edition, false)
				if updateErr.Message != "" {
					logAction.AppendWarning("update_on_server_error", updateErr.Message)
				}
			}

			if firstTime {
				saved := []models.SetRef{}
				if dbItem.HasSavedSet {
					saved = savedSetsOf(ctx, mediaItem)
				}
				logging.Go("Item Missing Notification", func() { sendNotFoundNotification(mediaItem, saved, dbItem.IsIgnored && !dbItem.HasSavedSet) })
			}
			continue
		} else if dbItem.RatingKey != cachedItem.RatingKey {
			logging.LOGGER.Trace().Timestamp().Str("tmdb_id", dbItem.TMDB_ID).Str("library_title", dbItem.LibraryTitle).
				Msgf("Updating MediaItem RatingKey from %s to %s", dbItem.RatingKey, cachedItem.RatingKey)
			database.UpdateMediaItem(ctx, *cachedItem)
			logAction.AppendResult("updated_items", map[string]any{
				"tmdb_id":        dbItem.TMDB_ID,
				"library_title":  dbItem.LibraryTitle,
				"old_rating_key": dbItem.RatingKey,
				"new_rating_key": cachedItem.RatingKey,
			})
		}
	}

	return logging.LogErrorInfo{}
}

// savedSetsOf is the item's saved sets, for the notification
func savedSetsOf(ctx context.Context, mediaItem models.MediaItem) []models.SetRef {
	out, Err := database.GetAllSavedSets(ctx, models.DBFilter{ItemTMDB_ID: mediaItem.TMDB_ID, ItemLibraryTitle: mediaItem.LibraryTitle, ItemsPerPage: -1})
	if Err.Message != "" {
		return nil
	}
	sets := []models.SetRef{}
	for _, item := range out.Items {
		if item.MediaItem.Edition != mediaItem.Edition {
			continue
		}
		for _, set := range item.PosterSets {
			sets = append(sets, models.SetRef{PosterSet: set.PosterSet})
		}
	}
	return sets
}

// sendNotFoundNotification says the item isn't on the media server. saved is its saved sets, ignored is whether aura stopped ignoring it.
func sendNotFoundNotification(mediaItem models.MediaItem, saved []models.SetRef, ignored bool) {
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

	// If check for media item changes job notification is disabled, skip
	template := config.Current.Notifications.NotificationTemplate.CheckForMediaItemChangesJob
	if !template.Enabled {
		logging.LOGGER.Debug().Timestamp().Msg("Check for media item changes job notification is disabled, skipping notification")
		return
	}

	vars := utils.TemplateVars_CheckForMediaItemChangesJob(mediaItem, saved, ignored)
	msg := notification.Message{
		Title:   utils.RenderTemplate(template.Title, vars),
		Body:    utils.RenderTemplate(template.Message, vars),
		Item:    notification.ItemName(mediaItem.Title, mediaItem.Year),
		ItemURL: mediux.TitlePageURL(mediaItem.Type, mediaItem.TMDB_ID),
		Library: mediaItem.LibraryTitle,
		Result:  notification.ResultWarning,
	}
	if template.IncludeImage {
		// The item's own poster
		if mediuxInfo, Err := mediux.GetBaseItemInfoByTMDB_ID(mediaItem.TMDB_ID, mediaItem.Type); Err.Message == "" {
			msg.ImageURL = mediuxInfo.PosterURL
		}
	}

	ctx, ld := logging.CreateLoggingContext(context.Background(), "Notification - Send Not Found Alert")
	logAction := ld.AddAction("Sending Not Found Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}
