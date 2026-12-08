package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
)

// GetBaseItemInfoByTMDB_ID gets a movie or show's info from MediUX
func GetBaseItemInfoByTMDB_ID(tmdbID string, itemType string) (itemInfo models.BaseMediuxItemInfo, Err logging.LogErrorInfo) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Get Base Item Info By TMDB ID")
	defer ld.Log()
	logAction := ld.AddAction(fmt.Sprintf("Get %s Info for TMDB ID '%s'", itemType, tmdbID), logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer logAction.Complete()

	family := ""
	switch itemType {
	case "movie":
		family = "movies"
	case "show":
		family = "shows"
	default:
		logAction.SetError("Unknown item type", "The item type must be movie or show", map[string]any{"item_type": itemType})
		return itemInfo, *logAction.Error
	}

	info, Err := getTitleInfo(ctx, family, tmdbID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return itemInfo, *logAction.Error
	}
	itemInfo = titleItemInfo(info, itemType)
	logAction.SetOutcome(itemInfo.Title)
	return itemInfo, logging.LogErrorInfo{}
}
