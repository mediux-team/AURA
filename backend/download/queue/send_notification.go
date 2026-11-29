package downloadqueue

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"context"
	"strings"
)

// SendNotification sends the result of a Download Queue set, sets from other sources use their own notification
func SendNotification(
	outcome utils.DownloadOutcome,
	mediaItem models.MediaItem,
	posterSet models.DBPosterSetDetail,
	itemPoster string,
	itemBackdrop string,
	source string,
	retry *models.RetryInfo,
) {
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

	// Nothing was applied and nothing failed
	if outcome.Empty() {
		return
	}
	// Jobs from before the source was saved are from the Download Window
	source = models.DownloadSource(source)

	fromFavoriteCreator := source == models.SourceFavoriteCreatorsNewItem || source == models.SourceFavoriteCreatorsAllItems
	template := config.Current.Notifications.NotificationTemplate.DownloadQueue
	switch {
	case fromFavoriteCreator:
		template = config.Current.Notifications.NotificationTemplate.NewItemAutoDownload
	case source == models.SourceSiloPlugin:
		template = config.Current.Notifications.NotificationTemplate.SiloPlugin
	case models.IsAutoDownload(source):
		template = config.Current.Notifications.NotificationTemplate.Autodownload
	case source == models.SourceSonarrWebhook:
		template = config.Current.Notifications.NotificationTemplate.SonarrNotification
	case source == models.SourcePlexRefresh:
		// Images applied again after Plex refreshed an item don't send a notification
		return
	}

	// If this notification is disabled, skip
	if !template.Enabled {
		logging.LOGGER.Debug().Timestamp().Msg("Download queue notification is disabled, skipping the notification")
		return
	}

	// The set's page and creator, before the empty parts get placeholders
	msg := downloadMessage(mediaItem, posterSet)
	msg.Result = outcome.Result()

	if posterSet.ID == "" {
		posterSet.ID = "Unknown Set ID"
	}
	if mediaItem.Title == "" {
		mediaItem.Title = "Unknown Title"
	}
	if mediaItem.LibraryTitle == "" {
		mediaItem.LibraryTitle = "Unknown Library"
	}
	if mediaItem.TMDB_ID == "" {
		mediaItem.TMDB_ID = "Unknown TMDB ID"
	}
	if mediaItem.RatingKey == "" {
		mediaItem.RatingKey = "Unknown RatingKey"
	}
	if mediaItem.Type == "" {
		mediaItem.Type = "Unknown Type"
	}

	var vars map[string]string
	switch {
	case fromFavoriteCreator:
		vars = utils.TemplateVars_NewItemAutoDownload(mediaItem, posterSet, outcome, source == models.SourceFavoriteCreatorsNewItem)
		msg.Result = outcome.PartialResult()
	case source == models.SourceSiloPlugin:
		vars = utils.TemplateVars_SiloPlugin(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	case models.IsAutoDownload(source):
		vars = utils.TemplateVars_AutodownloadSet(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	case source == models.SourceSonarrWebhook:
		vars = utils.TemplateVars_SonarrSet(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	case source == models.SourceDownloadWindow:
		vars = utils.TemplateVars_DownloadWindow(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	case models.IsRedownload(source):
		vars = utils.TemplateVars_Redownload(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	case source == models.SourceAutoUpgrade || source == models.SourceManualUpgrade:
		vars = utils.TemplateVars_Upgrade(mediaItem, posterSet, outcome)
		msg.Result = outcome.PartialResult()
	default:
		vars = utils.TemplateVars_DownloadQueue(mediaItem, posterSet, outcome)
	}
	// What added the set, for the Download Queue notification, and which retry it is
	vars["Source"] = models.SourceLabel(source)
	if source == models.SourceSiloPlugin {
		vars["Source"] = utils.SiloSourceLabel(posterSet)
	}
	if source == models.SourceSonarrWebhook {
		vars["Source"] = utils.SonarrSourceLabel(posterSet)
	}
	if retry != nil {
		vars["Source"] += " (" + retry.Label(len(database.DownloadRetryDelays)) + ")"
	}
	msg.Title = utils.RenderTemplate(template.Title, vars)
	// Without the blank lines of an empty {{Note}}
	msg.Body = strings.TrimSpace(utils.RenderTemplate(template.Message, vars))
	if template.IncludeImage {
		// One image shows that image, more show the item's
		if image, ok := outcome.OnlyImage(); ok {
			msg.ImageURL = mediux.NotificationImageURL(context.Background(), image)
		}
		if msg.ImageURL == "" {
			msg.ImageURL = getImageURLFromPosterSet(posterSet, itemPoster, itemBackdrop)
		}
	}

	ctx, ld := logging.CreateLoggingContext(context.Background(), "Notification - Send Download Queue Update")
	logAction := ld.AddAction("Sending Download Queue Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}

// downloadMessage is a set's notification without its text: the item, its set on MediUX, the item's other sets and the creator
func downloadMessage(mediaItem models.MediaItem, posterSet models.DBPosterSetDetail) notification.Message {
	msg := notification.Message{
		Item:    notification.ItemName(mediaItem.Title, mediaItem.Year),
		ItemURL: mediux.SetPageURL(posterSet.Type, posterSet.ID),
		Library: mediaItem.LibraryTitle,
	}
	// The title opens the set, this opens every set for the item
	if page := mediux.TitlePageURL(mediaItem.Type, mediaItem.TMDB_ID); page != "" {
		msg.Links = append(msg.Links, notification.Link{Label: "All Sets", URL: page})
	}
	if posterSet.Creator != "" {
		msg.Links = append(msg.Links, notification.Link{Label: posterSet.Creator, URL: mediux.CreatorPageURL(posterSet.Creator)})
	}
	return msg
}

func getImageURLFromPosterSet(posterSet models.DBPosterSetDetail, itemPoster, itemBackdrop string) string {
	ctx := context.Background()
	item_tmdb_id := ""
	posterURL := ""
	backdropURL := ""
	seasonURL := ""
	titlecardURL := ""
	itemPosterURL := itemPoster
	itemBackdropURL := itemBackdrop

	for _, img := range posterSet.Images {
		switch img.Type {
		case "poster":
			posterURL = mediux.NotificationImageURL(ctx, img)
			if item_tmdb_id == "" {
				item_tmdb_id = img.ItemTMDB_ID
			}
		case "backdrop":
			backdropURL = mediux.NotificationImageURL(ctx, img)
			if item_tmdb_id == "" {
				item_tmdb_id = img.ItemTMDB_ID
			}
		case "seasonPoster":
			if seasonURL == "" {
				seasonURL = mediux.NotificationImageURL(ctx, img)
				if item_tmdb_id == "" {
					item_tmdb_id = img.ItemTMDB_ID
				}
			}
		case "titlecard":
			if titlecardURL == "" {
				titlecardURL = mediux.NotificationImageURL(ctx, img)
				if item_tmdb_id == "" {
					item_tmdb_id = img.ItemTMDB_ID
				}
			}
		}
	}

	if item_tmdb_id != "" && itemPoster == "" && itemBackdrop == "" {
		itemType := posterSet.Type
		if posterSet.Type == "collection" {
			itemType = "movie"
		}

		itemInfo, Err := mediux.GetBaseItemInfoByTMDB_ID(item_tmdb_id, itemType)
		if Err.Message == "" {
			itemPosterURL = itemInfo.PosterURL
			itemBackdropURL = itemInfo.BackdropURL
		}
	}

	// Single-image fallback order:
	// poster -> item poster -> backdrop -> item backdrop -> season -> titlecard
	if posterURL != "" {
		return posterURL
	}
	if itemPosterURL != "" {
		return itemPosterURL
	}
	if backdropURL != "" {
		return backdropURL
	}
	if itemBackdropURL != "" {
		return itemBackdropURL
	}
	if seasonURL != "" {
		return seasonURL
	}
	if titlecardURL != "" {
		return titlecardURL
	}
	return ""
}
