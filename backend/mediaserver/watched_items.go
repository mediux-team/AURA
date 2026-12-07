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
	"slices"
)

// itemSets are the item's sets on MediUX, a movie's collection sets too
func itemSets(ctx context.Context, item models.MediaItem) (sets []models.SetRef, Err logging.LogErrorInfo) {
	switch item.Type {
	case "movie":
		setItems := map[string]models.IncludedItem{}
		movieSets, Err := mediux.GetMovieItemSets(ctx, item.TMDB_ID, item.LibraryTitle, item.Edition, &setItems)
		if Err.Message != "" {
			return nil, Err
		}
		collectionSets, Err := mediux.GetMovieItemCollectionSets(ctx, item.TMDB_ID, item.LibraryTitle, item.Edition, &setItems)
		if Err.Message != "" {
			return nil, Err
		}
		return append(movieSets, collectionSets...), logging.LogErrorInfo{}
	case "show":
		showSets, _, Err := mediux.GetShowItemSets(ctx, item.TMDB_ID, item.LibraryTitle, item.Edition)
		return showSets, Err
	}
	return nil, logging.LogErrorInfo{Message: "Only movies and shows have sets", Detail: map[string]any{"type": item.Type}}
}

// WatchItem notifies you about the item's new sets from now on, the sets it has now aren't new
func WatchItem(ctx context.Context, item models.MediaItem) logging.LogErrorInfo {
	sets, Err := itemSets(ctx, item)
	if Err.Message != "" {
		return Err
	}
	known := []string{}
	for _, set := range sets {
		known = append(known, set.ID)
	}
	return database.WatchItem(ctx, database.WatchedItem{TMDB_ID: item.TMDB_ID, LibraryTitle: item.LibraryTitle, Edition: item.Edition, KnownSets: known})
}

// newWatchedSets are the sets that aren't known yet, without hidden creators' sets, and every set ID known after them
func newWatchedSets(known []string, sets []models.SetRef, hiddenCreators map[string]bool) (newSets []models.SetRef, nowKnown []string) {
	nowKnown = slices.Clone(known)
	for _, set := range sets {
		if slices.Contains(nowKnown, set.ID) {
			continue
		}
		nowKnown = append(nowKnown, set.ID)
		if !hiddenCreators[set.Creator] {
			newSets = append(newSets, set)
		}
	}
	return newSets, nowKnown
}

// CheckWatchedItems notifies you about each watched item's sets that are new since the last check
func CheckWatchedItems(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Checking Watched Items for New Sets", logging.LevelInfo)
	defer logAction.Complete()

	watched, Err := database.ListWatchedItems(ctx)
	if Err.Message != "" {
		return Err
	}
	if len(watched) == 0 {
		return logging.LogErrorInfo{}
	}

	// Items whose sets haven't changed on MediUX use their kept copies
	mediux.RefreshTitleIndex(ctx)
	ctx = mediux.ReuseUnchanged(ctx)

	// Sets by creators you hide on MediUX aren't new sets to you
	hidden := map[string]bool{}
	if creators, Err := mediux.GetFollowedAndHiddenCreators(ctx); Err.Message == "" {
		for _, creator := range creators {
			if creator.Hide {
				hidden[creator.Username] = true
			}
		}
	}

	notified := 0
	for _, w := range watched {
		item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(w.LibraryTitle, w.TMDB_ID, w.Edition)
		if !found {
			continue
		}
		sets, Err := itemSets(ctx, *item)
		if Err.Message != "" {
			logging.LOGGER.Warn().Timestamp().Str("tmdb_id", w.TMDB_ID).Str("library_title", w.LibraryTitle).Str("error", Err.Message).Msg("Couldn't get a watched item's sets")
			continue
		}
		newSets, nowKnown := newWatchedSets(w.KnownSets, sets, hidden)
		if len(nowKnown) == len(w.KnownSets) {
			continue
		}
		if Err := database.SetWatchedItemKnownSets(ctx, w.TMDB_ID, w.LibraryTitle, w.Edition, nowKnown); Err.Message != "" {
			logging.LOGGER.Error().Timestamp().Str("tmdb_id", w.TMDB_ID).Str("library_title", w.LibraryTitle).Str("error", Err.Message).Msg("Failed to update a watched item")
			continue
		}
		if len(newSets) == 0 {
			continue
		}
		notified++
		logging.LOGGER.Info().Timestamp().Str("tmdb_id", w.TMDB_ID).Str("library_title", w.LibraryTitle).Int("new_sets", len(newSets)).Msgf("%s has new sets on MediUX", item.Title)
		mediaItem := *item
		saved := SavedSets(mediaItem, sets)
		logging.Go("Watched Item Notification", func() { sendWatchedItemNotification(mediaItem, newSets, saved) })
	}
	logAction.AppendResult("watched_items", len(watched))
	logAction.AppendResult("notified_items", notified)
	return logging.LogErrorInfo{}
}

// SavedSets is the item's saved sets, with their titles from its sets on MediUX
func SavedSets(mediaItem models.MediaItem, sets []models.SetRef) []models.SetRef {
	saved := []models.SetRef{}
	for _, savedSet := range mediaItem.DBSavedSets {
		i := slices.IndexFunc(sets, func(set models.SetRef) bool { return set.ID == savedSet.ID })
		if i >= 0 {
			saved = append(saved, sets[i])
			continue
		}
		// A set MediUX doesn't list for the item anymore
		saved = append(saved, models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: savedSet.ID, Title: "Set " + savedSet.ID, Creator: savedSet.Creator}}})
	}
	return saved
}

func sendWatchedItemNotification(mediaItem models.MediaItem, newSets, saved []models.SetRef) {
	template := config.Current.Notifications.NotificationTemplate.NewSetsAvailableForSavedItems
	if !config.Current.Notifications.Enabled || len(config.Current.Notifications.Providers) == 0 || !template.Enabled {
		return
	}

	vars := utils.TemplateVars_NewSetsAvailableForSavedItems(mediaItem, newSets, saved)
	msg := NewSetsMessage(mediaItem, newSets)
	msg.Title = utils.RenderTemplate(template.Title, vars)
	msg.Body = utils.RenderTemplate(template.Message, vars)
	msg.Result = notification.ResultInfo
	if template.IncludeImage {
		// A new set's image is a JPG every provider can show, the item's own poster is the fallback
		if len(newSets[0].Images) > 0 {
			msg.ImageURL = mediux.NotificationImageURL(context.Background(), getMainImage(newSets[0].Images))
		}
		if msg.ImageURL == "" {
			if mediuxInfo, Err := mediux.GetBaseItemInfoByTMDB_ID(mediaItem.TMDB_ID, mediaItem.Type); Err.Message == "" {
				msg.ImageURL = mediuxInfo.PosterURL
			}
		}
	}

	ctx, ld := logging.CreateLoggingContext(context.Background(), "Notification - Send Watched Item Update")
	logAction := ld.AddAction("Sending Watched Item Update Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}
