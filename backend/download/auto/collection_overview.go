package autodownload

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"context"
	"errors"
	"strings"
)

// Replaced in tests
var (
	getCollectionOverview = mediux.CollectionOverview
	setCollectionSummary  = mediaserver.SetCollectionSummary
)

// UpdateSavedCollectionOverview sets the saved collection's description on the media server to its TMDB collection's overview from MediUX
func UpdateSavedCollectionOverview(ctx context.Context, key database.SavedCollectionKey) (int, error) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Updating Saved Collection Overview", logging.LevelInfo)
	defer logAction.Complete()
	logAction.AppendResult("collection", key.CollectionTitle)

	group, err := findSavedCollectionGroup(ctx, key)
	if err != nil {
		return 0, err
	}
	if group.tmdbID == "" {
		return 0, errors.New("it isn't linked to a TMDB collection, so MediUX has no overview for it")
	}
	collection, ok, reason := matchSavedCollection(ctx, group, nil)
	if !ok {
		if reason == "" {
			reason = "it isn't in the library on your media server"
		}
		return 0, errors.New(reason)
	}

	overview, Err := getCollectionOverview(ctx, group.tmdbID)
	if Err.Message != "" {
		return 0, errors.New(Err.Message)
	}
	if overview == "" {
		return 0, errors.New("MediUX has no overview for it")
	}
	// Already the same, so nothing is sent
	if strings.TrimSpace(collection.Summary) == overview {
		logAction.SetOutcome("already up to date")
		return 0, nil
	}

	if Err := setCollectionSummary(ctx, collection, overview); Err.Message != "" {
		return 0, errors.New(Err.Message)
	}
	collection.Summary = overview
	cache.CollectionsStore.UpsertCollection(&collection)
	logAction.SetOutcome("updated")
	return 0, nil
}
