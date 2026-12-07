package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"strconv"
	"sync"
	"time"
)

// apiIndexTitle is a show, movie or collection in the title index
type apiIndexTitle struct {
	ID      int  `json:"id"`
	HasSets bool `json:"hasSets"`
}

// The title indexes, and the item type of their titles
var titleIndexes = []struct{ path, itemType string }{{"/movies", "movie"}, {"/shows", "show"}, {"/collections", "collection"}}

// How long the title index is used before it's read again
const titleIndexMaxAge = time.Hour

// How long to wait before reading the title index again after it failed
const titleIndexRetry = 10 * time.Minute

// When the title index is read again, zero until aura reads it at startup
var titleIndex = struct {
	sync.Mutex
	nextRead time.Time
	reading  bool
}{}

// PreLoadMediuxItemsWithSets keeps the movies, shows and collections that have sets on MediUX, from MediUX's title index
func PreLoadMediuxItemsWithSets(ctx context.Context) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Preloading MediUX Items with Sets", logging.LevelTrace)
	defer logAction.Complete()

	counts, Err := loadTitleIndex(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		logging.LOGGER.Error().Timestamp().Msgf("Failed to load the MediUX items with sets: %s", Err.Message)
		return
	}
	for itemType, count := range counts {
		logAction.AppendResult(itemType+"s_with_sets", count)
	}
	logging.LOGGER.Info().Timestamp().Int("movies_count", counts["movie"]).Int("shows_count", counts["show"]).Int("collections_count", counts["collection"]).
		Msgf("Loaded %d items with sets from MediUX", counts["movie"]+counts["show"]+counts["collection"])
}

// loadTitleIndex reads the title indexes into the cache. Only unchanged chunks are read without asking MediUX.
func loadTitleIndex(ctx context.Context) (counts map[string]int, Err logging.LogErrorInfo) {
	titleIndex.Lock()
	titleIndex.nextRead = time.Now().Add(titleIndexRetry)
	titleIndex.Unlock()

	withSets := map[string][]models.MediuxContentID{}
	complete := true
	for _, index := range titleIndexes {
		withSets[index.itemType] = []models.MediuxContentID{}
		skipped, Err := readIndex(ctx, index.path, func(titles []apiIndexTitle) {
			for _, title := range titles {
				if title.HasSets {
					withSets[index.itemType] = append(withSets[index.itemType], models.MediuxContentID{ID: strconv.Itoa(title.ID)})
				}
			}
		})
		if Err.Message != "" {
			return nil, Err
		}
		complete = complete && skipped == 0
	}
	cache.MediuxItems.StoreMediuxItems(withSets, complete)

	titleIndex.Lock()
	titleIndex.nextRead = time.Now().Add(titleIndexMaxAge)
	titleIndex.Unlock()

	counts = map[string]int{}
	for itemType, titles := range withSets {
		counts[itemType] = len(titles)
	}
	return counts, logging.LogErrorInfo{}
}

// refreshTitleIndexWhenOld reads the title index again in the background once it's older than titleIndexMaxAge
func refreshTitleIndexWhenOld() {
	titleIndex.Lock()
	defer titleIndex.Unlock()
	if titleIndex.nextRead.IsZero() || titleIndex.reading || time.Now().Before(titleIndex.nextRead) {
		return
	}
	titleIndex.reading = true
	logging.Go("Refresh MediUX Title Index", func() {
		defer func() {
			titleIndex.Lock()
			titleIndex.reading = false
			titleIndex.Unlock()
		}()
		ctx, ld := logging.CreateLoggingContext(context.Background(), "MediUX Title Index")
		logAction := ld.AddAction("Refreshing the MediUX Title Index", logging.LevelDebug)
		ctx = logging.WithCurrentAction(ctx, logAction)
		if _, Err := loadTitleIndex(ctx); Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
		}
		logAction.Complete()
		ld.Log()
	})
}

// The item type of each family's titles in the title index
var familyItemTypes = map[string]string{"movies": "movie", "shows": "show", "collections": "collection"}

// hasNoSets is whether the title index says the title has no sets, so they aren't asked for
func hasNoSets(family, tmdbID string) bool {
	refreshTitleIndexWhenOld()
	return cache.MediuxItems.HasNoSets(familyItemTypes[family], tmdbID)
}
