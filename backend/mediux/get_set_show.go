package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

func GetShowSetByID(ctx context.Context, setID string, itemLibraryTitle string, edition string) (set models.SetRef, includedItems map[string]models.IncludedItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get Show Set By ID", logging.LevelInfo)
	defer logAction.Complete()

	includedItems = map[string]models.IncludedItem{}

	apiShowSet, Err := getAPISet(ctx, "show-set", setID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return set, includedItems, *logAction.Error
	}
	if apiShowSet.Show == nil {
		logAction.SetError("MediUX returned a show set without its show", "MediUX may have changed its response", map[string]any{"set_id": setID})
		return set, includedItems, *logAction.Error
	}
	show := *apiShowSet.Show
	showID := strconv.Itoa(show.ID)

	// The show, with its media item when it's in the library
	includedItem := models.IncludedItem{MediuxInfo: itemInfo(show, "show")}
	if mediaItem, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(itemLibraryTitle, showID, edition); found {
		includedItem.MediaItem = *mediaItem
	}
	includedItems[showID] = includedItem

	set = models.SetRef{
		PosterSet: models.PosterSet{
			BaseSetInfo: setInfo(apiShowSet, "show", &show),
			Images:      showImages(ctx, show),
		},
		ItemIDs: []string{showID},
	}
	return set, includedItems, logging.LogErrorInfo{}
}
