package mediux

import (
	"aura/cache"
	"aura/logging"
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"
)

// apiIndexTitle is a show, movie or collection in the title index
type apiIndexTitle struct {
	ID               int    `json:"id"`
	HasSets          bool   `json:"hasSets"`
	UpdatedAt        string `json:"updatedAt"`        // Its details changed
	ArtworkUpdatedAt string `json:"artworkUpdatedAt"` // Its sets or their images changed
}

// The title indexes, and the item type of their titles
var titleIndexes = []struct{ path, itemType string }{{"/movies", "movie"}, {"/shows", "show"}, {"/collections", "collection"}}

// How long the title index is used before it's read again
const titleIndexMaxAge = time.Hour

// How long to wait before reading the title index again after it failed
const titleIndexRetry = 10 * time.Minute

// How old the title index can be for background jobs to trust that unchanged titles haven't changed
const titleIndexTrusted = 2 * time.Hour

// When the title index is read again, zero until aura reads it at startup
var titleIndex = struct {
	sync.Mutex
	nextRead time.Time
	lastRead time.Time // The last read that worked
	reading  bool
}{}

// PreLoadMediuxItemsWithSets keeps the movies, shows and collections that have sets on MediUX, from MediUX's title index
func PreLoadMediuxItemsWithSets(ctx context.Context) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Preloading MediUX Items with Sets", logging.LevelTrace)
	defer logAction.Complete()

	counts, Err := loadTitleIndex(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		logging.Event(ctx, logging.LevelError, fmt.Sprintf("Failed to load the MediUX items with sets: %s", Err.Message), nil)
		return
	}
	for itemType, count := range counts {
		logAction.AppendResult(itemType+"s_with_sets", count)
	}
	logging.Event(ctx, logging.LevelInfo, fmt.Sprintf("Loaded %d items with sets from MediUX", counts["movie"]+counts["show"]+counts["collection"]), map[string]any{"movies_count": counts["movie"], "shows_count": counts["show"], "collections_count": counts["collection"]})
}

// loadTitleIndex reads the title indexes into the cache. Only unchanged chunks are read without asking MediUX.
func loadTitleIndex(ctx context.Context) (counts map[string]int, Err logging.LogErrorInfo) {
	titleIndex.Lock()
	titleIndex.nextRead = time.Now().Add(titleIndexRetry)
	titleIndex.Unlock()

	withSets := map[string]map[string]cache.MediuxTitle{}
	complete := true
	for _, index := range titleIndexes {
		withSets[index.itemType] = map[string]cache.MediuxTitle{}
		skipped, Err := readIndex(ctx, index.path, func(titles []apiIndexTitle) {
			for _, title := range titles {
				if title.HasSets {
					withSets[index.itemType][strconv.Itoa(title.ID)] = cache.MediuxTitle{UpdatedAt: title.UpdatedAt, ArtworkUpdatedAt: title.ArtworkUpdatedAt}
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
	titleIndex.lastRead = time.Now()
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

// RefreshTitleIndex reads the title index now, before a background job that reuses unchanged titles
func RefreshTitleIndex(ctx context.Context) logging.LogErrorInfo {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Refreshing the MediUX Title Index", logging.LevelDebug)
	defer logAction.Complete()
	if _, Err := loadTitleIndex(ctx); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return Err
	}
	return logging.LogErrorInfo{}
}

// titleIndexIsTrusted is whether the title index was read recently enough to reuse unchanged titles
func titleIndexIsTrusted() bool {
	titleIndex.Lock()
	defer titleIndex.Unlock()
	return !titleIndex.lastRead.IsZero() && time.Since(titleIndex.lastRead) < titleIndexTrusted
}
