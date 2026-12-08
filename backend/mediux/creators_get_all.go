package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"sort"
)

// apiDirectoryCreator is a creator in MediUX's creator directory
type apiDirectoryCreator struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	LegacyUsername *string   `json:"legacyUsername"` // Their mediux.pro username when the move to mediux.io renamed them
	Avatar         *apiImage `json:"avatar"`
	ContentCounts  struct {
		Sets int `json:"sets"`
	} `json:"contentCounts"`
}

// GetAllCreators gets every MediUX creator with sets, most sets first, and keeps them in the cache
func GetAllCreators(ctx context.Context) (creators []models.MediuxCreatorInfo, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting All Creators from MediUX", logging.LevelDebug)
	defer logAction.Complete()

	creators = []models.MediuxCreatorInfo{}
	listed := []apiDirectoryCreator{}
	skipped, Err := readIndex(ctx, "/users", func(chunk []apiDirectoryCreator) {
		listed = append(listed, chunk...)
		for _, creator := range chunk {
			if creator.Username == "" || creator.ContentCounts.Sets == 0 {
				continue
			}
			info := models.MediuxCreatorInfo{ID: creator.ID, Username: creator.Username, TotalSets: creator.ContentCounts.Sets}
			if creator.Avatar != nil {
				info.Avatar = creator.Avatar.ID
			}
			creators = append(creators, info)
		}
	})
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return creators, *logAction.Error
	}

	sort.SliceStable(creators, func(i, j int) bool {
		return creators[i].TotalSets > creators[j].TotalSets
	})

	// Load the list of creators into the cache for faster access later. Creators MediUX no longer lists are dropped,
	// unless a chunk was skipped and they may be in it.
	if skipped == 0 {
		cache.MediuxCreators.ReplaceMediuxCreators(creators)
	} else {
		cache.MediuxCreators.StoreMediuxCreators(creators)
	}
	keepIndexNames(listed, skipped == 0)
	logging.LOGGER.Info().Timestamp().Int("mediux_creators", len(creators)).Msg("Loaded MediUX creators into cache")

	// Old usernames are only renamed with the whole index, so a username in a skipped chunk isn't taken for an old one
	if skipped == 0 {
		renameStoredCreators(ctx, listed)
	}
	return creators, logging.LogErrorInfo{}
}
