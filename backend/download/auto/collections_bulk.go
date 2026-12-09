package autodownload

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"errors"
	"fmt"
	"slices"
)

// findSavedCollectionGroup is a saved collection's images, matched like the database matches a collection
func findSavedCollectionGroup(ctx context.Context, key database.SavedCollectionKey) (*savedCollection, error) {
	saved, Err := listSavedCollections(ctx)
	if Err.Message != "" {
		return nil, errors.New(Err.Message)
	}
	for _, group := range groupSavedCollections(saved, false) {
		if group.library != key.LibraryTitle {
			continue
		}
		if (key.CollectionTMDB_ID != "" && group.tmdbID == key.CollectionTMDB_ID) || group.title == key.CollectionTitle {
			return group, nil
		}
	}
	return nil, errors.New("it isn't saved anymore")
}

// RecheckSavedCollection queues the collection's images that changed on MediUX, even with Auto Download off.
// It's how many jobs were queued.
func RecheckSavedCollection(ctx context.Context, key database.SavedCollectionKey) (int, error) {
	return runSavedCollectionCheck(ctx, key, "Rechecking Saved Collection", models.SourceAutoRecheck, false)
}

// RedownloadSavedCollection queues every saved image of the collection again, with its latest version.
// It's how many jobs were queued.
func RedownloadSavedCollection(ctx context.Context, key database.SavedCollectionKey) (int, error) {
	return runSavedCollectionCheck(ctx, key, "Redownloading Saved Collection", models.SourceBulkRedownload, true)
}

func runSavedCollectionCheck(ctx context.Context, key database.SavedCollectionKey, title, source string, redownload bool) (int, error) {
	ctx, logAction := logging.AddSubActionToContext(ctx, title, logging.LevelInfo)
	defer logAction.Complete()
	group, err := findSavedCollectionGroup(ctx, key)
	if err != nil {
		return 0, err
	}
	queued, problem := checkSavedCollection(ctx, logAction, group, source, redownload)
	if problem != "" {
		return queued, errors.New(problem)
	}
	return queued, nil
}

// UpgradeSavedCollection queues the collection's images from a favorite creator who ranks higher for the type than the
// saved image's creator, only for the types it has saved. It's how many jobs were queued.
func UpgradeSavedCollection(ctx context.Context, key database.SavedCollectionKey) (int, error) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Upgrading Saved Collection to Favorite Creators", logging.LevelInfo)
	defer logAction.Complete()
	group, err := findSavedCollectionGroup(ctx, key)
	if err != nil {
		return 0, err
	}
	order := FavoriteOrder(ctx)
	favorites := order.All()
	if len(favorites) == 0 {
		return 0, errors.New("you have no favorite creators")
	}

	// A saved set gives the collection's TMDB ID and movies
	set, Err := getCollectionSet(ctx, group.images[0].SetID)
	if Err.Message != "" {
		return 0, errors.New(Err.Message)
	}
	if group.tmdbID == "" {
		group.tmdbID = set.CollectionID
	}
	if group.tmdbID == "" {
		return 0, errors.New("its TMDB collection isn't known")
	}

	types := []string{}
	for _, c := range group.images {
		types = append(types, c.ImageType)
	}
	sets, Err := collectionImageSetsBy(ctx, group.tmdbID, favorites)
	if Err.Message != "" {
		return 0, errors.New(Err.Message)
	}
	picks := upgradePicks(group, pickCollectionImages(sets, order, types), order)
	if len(picks) == 0 {
		logAction.AppendResult(group.title, "already from your favorite creators")
		return 0, nil
	}

	collection, ok, reason := matchSavedCollection(ctx, group, set.MovieIDs)
	if !ok {
		if reason == "" {
			reason = "the collection isn't on your media server"
		}
		return 0, errors.New(reason)
	}
	if Err := setSavedCollection(ctx, group.library, group.title, group.tmdbID, collection.RatingKey); Err.Message != "" {
		logAction.AppendWarning(group.title, Err.Message)
	}
	queued, Err := QueueCollectionImages(ctx, collection, group.tmdbID, picks, models.SourceManualUpgrade)
	if Err.Message != "" {
		return queued, errors.New(Err.Message)
	}
	logAction.AppendResult(group.title, fmt.Sprintf("queued %d sets", queued))
	return queued, nil
}

// upgradePicks keeps the picked images whose creator ranks higher for the type than the saved image's creator
func upgradePicks(group *savedCollection, picks []CollectionImagesPick, order models.FavoriteOrder) []CollectionImagesPick {
	upgrades := []CollectionImagesPick{}
	for _, pick := range picks {
		images := slices.DeleteFunc(slices.Clone(pick.Images), func(image models.ImageFile) bool {
			i := slices.IndexFunc(group.images, func(c database.SavedCollection) bool { return c.ImageType == image.Type })
			if i == -1 {
				return true
			}
			saved := group.images[i]
			return saved.SetID == pick.Set.ID || order.Rank(image.Type, pick.Set.Creator) >= order.Rank(image.Type, saved.SetCreator)
		})
		if len(images) > 0 {
			upgrades = append(upgrades, CollectionImagesPick{Set: pick.Set, Images: images})
		}
	}
	return upgrades
}
