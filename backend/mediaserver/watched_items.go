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
		if checkWatchedItem(ctx, w, *item, hidden) {
			notified++
		}
	}
	logAction.SetOutcomef("%d watched items checked, %d with new sets", len(watched), notified)
	return logging.LogErrorInfo{}
}

// checkWatchedItem notifies you when the watched item has new sets. It's written as an item run.
func checkWatchedItem(ctx context.Context, w database.WatchedItem, item models.MediaItem, hidden map[string]bool) (notified bool) {
	ctx, ld := logging.ItemRun(ctx, utils.MediaItemInfo(item))
	defer ld.Log()
	// Debug until the item has new sets
	step := ld.AddAction(ld.Message, logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, step)
	defer step.Complete()

	sets, Err := itemSets(ctx, item)
	if Err.Message != "" {
		step.AppendWarning("sets", "Couldn't get the item's sets: "+Err.Message)
		return false
	}
	newSets, nowKnown := newWatchedSets(w.KnownSets, sets, hidden)
	if len(nowKnown) == len(w.KnownSets) {
		step.SetOutcomef("no new sets, %d sets", len(sets))
		return false
	}
	if Err := database.SetWatchedItemKnownSets(ctx, w.TMDB_ID, w.LibraryTitle, w.Edition, nowKnown); Err.Message != "" {
		step.SetErrorFromInfo(Err)
		return false
	}
	if len(newSets) == 0 {
		step.SetOutcome("sets changed, none of them new to you")
		return false
	}
	step.Level = logging.LevelInfo
	step.SetOutcomef("%d new sets on MediUX", len(newSets))
	saved := SavedSets(item, sets)
	followUp := logging.FollowUp(ctx)
	logging.Go("Watched Item Notification", func() { sendWatchedItemNotification(followUp, item, newSets, saved) })
	return true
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

func sendWatchedItemNotification(ctx context.Context, mediaItem models.MediaItem, newSets, saved []models.SetRef) {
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

	ctx, ld := logging.CreateLoggingContext(ctx, "Notification - Send Watched Item Update")
	logAction := ld.AddAction("Sending Watched Item Update Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}
