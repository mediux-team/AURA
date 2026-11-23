package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
)

// apiIndexTitle is a show or movie in the title index
type apiIndexTitle struct {
	ID      int  `json:"id"`
	HasSets bool `json:"hasSets"`
}

// PreLoadMediuxItemsWithSets keeps the movies and shows that have sets on MediUX, from MediUX's title index
func PreLoadMediuxItemsWithSets(ctx context.Context) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Preloading MediUX Items with Sets", logging.LevelTrace)
	defer logAction.Complete()

	withSets := map[string][]models.MediuxContentID{}
	for _, family := range []struct{ path, itemType string }{{"/movies", "movie"}, {"/shows", "show"}} {
		Err := readIndex(ctx, family.path, func(titles []apiIndexTitle) {
			for _, title := range titles {
				if title.HasSets {
					withSets[family.itemType] = append(withSets[family.itemType], models.MediuxContentID{ID: strconv.Itoa(title.ID)})
				}
			}
		})
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			logging.LOGGER.Error().Timestamp().Msgf("Failed to load the MediUX %s with sets: %s", family.path, Err.Message)
			return
		}
	}

	cache.MediuxItems.StoreMediuxItems(withSets["movie"], withSets["show"])
	logAction.AppendResult("movies_with_sets", len(withSets["movie"]))
	logAction.AppendResult("shows_with_sets", len(withSets["show"]))
	logging.LOGGER.Info().Timestamp().Int("movies_count", len(withSets["movie"])).Int("shows_count", len(withSets["show"])).
		Msgf("Loaded %d items with sets from MediUX", len(withSets["movie"])+len(withSets["show"]))
}
