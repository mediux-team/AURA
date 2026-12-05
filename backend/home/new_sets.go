package home

import (
	"aura/cache"
	"aura/library"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	newSetsDays  = 7                // How far back New Sets goes
	newSetsLimit = 24               // How many sets New Sets shows
	newSetsCache = 10 * time.Minute // How long MediUX's feed is kept before it's read again in the background
	coverReads   = 4                // How many set covers are read from MediUX at once
)

// NewSets is the sets made or updated on MediUX lately, for items on the main media server
type NewSets struct {
	Days  int      `json:"days"`
	Sets  []NewSet `json:"sets"`
	Error string   `json:"error,omitempty"` // Why MediUX's feed couldn't be read
}

// NewSet is a set made or updated on MediUX, for an item on the main media server
type NewSet struct {
	Item          library.Item      `json:"item"`
	SetID         string            `json:"set_id"`
	SetTitle      string            `json:"set_title"`
	SetType       string            `json:"set_type"`
	SetCreator    string            `json:"set_creator"`
	New           bool              `json:"new"`           // Made in the last days, not only updated
	FavoriteRank  int               `json:"favorite_rank"` // From 1 for the best favorite creator, 0 when the creator isn't one
	DownloadCount int               `json:"download_count"`
	UpdatedAt     time.Time         `json:"updated_at"`
	Image         *models.ImageFile `json:"image,omitempty"` // The set's poster, or another of its images, nil when MediUX couldn't be read
}

// The creators you follow and hide on MediUX, replaced in tests
var getFollowedAndHidden = mediux.GetFollowedAndHiddenCreators

// hiddenCreators is the creators you hide on MediUX, lowercase, none when aura isn't signed in
func hiddenCreators(ctx context.Context) map[string]bool {
	hidden := map[string]bool{}
	creators, Err := getFollowedAndHidden(ctx)
	if Err.Message != "" {
		return hidden
	}
	for _, creator := range creators {
		if creator.Hide {
			hidden[strings.ToLower(creator.Username)] = true
		}
	}
	return hidden
}

// The feed and the creators you hide, read again in the background once older than newSetsCache
var feedCache struct {
	sync.Mutex
	sets       []mediux.ChangedSet
	hidden     map[string]bool
	readAt     time.Time
	refreshing bool
}

// Reads the feed again without waiting for it, replaced in tests
var refreshInBackground = func() { go refreshFeed() }

// changedSets is MediUX's feed of the sets changed in the last days, and the creators you hide.
// Once read, the kept copy is used right away and an old one is read again in the background.
func changedSets(ctx context.Context, now time.Time) ([]mediux.ChangedSet, map[string]bool, string) {
	feedCache.Lock()
	if !feedCache.readAt.IsZero() {
		sets, hidden := feedCache.sets, feedCache.hidden
		if now.Sub(feedCache.readAt) >= newSetsCache && !feedCache.refreshing {
			feedCache.refreshing = true
			refreshInBackground()
		}
		feedCache.Unlock()
		return sets, hidden, ""
	}
	feedCache.Unlock()
	return readFeed(ctx, now)
}

// readFeed reads MediUX's feed and the creators you hide, and keeps them
func readFeed(ctx context.Context, now time.Time) ([]mediux.ChangedSet, map[string]bool, string) {
	sets, _, Err := mediux.GetChangedSets(ctx, now.AddDate(0, 0, -newSetsDays))
	if Err.Message != "" {
		return nil, nil, Err.Message
	}
	hidden := hiddenCreators(ctx)
	feedCache.Lock()
	feedCache.sets, feedCache.hidden, feedCache.readAt = sets, hidden, now
	feedCache.Unlock()
	return sets, hidden, ""
}

// refreshFeed reads the feed again, the kept copy stays when MediUX can't be read
func refreshFeed() {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Dashboard - Refresh New Sets")
	logAction := ld.AddAction("Refreshing New Sets from MediUX", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer func() {
		feedCache.Lock()
		feedCache.refreshing = false
		feedCache.Unlock()
		logAction.Complete()
		ld.Log()
	}()
	if _, _, errMessage := readFeed(ctx, time.Now()); errMessage != "" {
		logAction.SetError("Failed to refresh New Sets", "The kept copy is used until MediUX can be read", map[string]any{"error": errMessage})
	}
}

// newSets is the movie and show sets from MediUX's feed for items on the main media server.
// Sets already saved for the item, sets by creators you hide on MediUX, and items that are always ignored are left out.
// Favorite creators come first, then the newest.
func newSets(ctx context.Context, now time.Time) NewSets {
	result := NewSets{Days: newSetsDays, Sets: []NewSet{}}
	feed, hidden, errMessage := changedSets(ctx, now)
	if errMessage != "" {
		result.Error = errMessage
		return result
	}

	since := now.AddDate(0, 0, -newSetsDays)
	seen := map[string]bool{}
	for _, set := range feed {
		if (set.Type != "movie" && set.Type != "show") || set.ItemTMDB_ID == "" || seen[set.ID] || hidden[strings.ToLower(set.Creator)] {
			continue
		}
		for _, item := range cache.LibraryStore.GetMediaItemsByTMDBID(set.ItemTMDB_ID) {
			if item.Type != set.Type || (item.IgnoredInDB && item.IgnoredMode == "always") || hasSavedSet(item.DBSavedSets, set.ID) {
				continue
			}
			// One card per set, for the first library that has the item
			seen[set.ID] = true
			result.Sets = append(result.Sets, NewSet{
				Item:          library.ItemOf(&item),
				SetID:         set.ID,
				SetTitle:      set.Title,
				SetType:       set.Type,
				SetCreator:    set.Creator,
				New:           !set.CreatedAt.Before(since),
				FavoriteRank:  favoriteRank(set.Creator),
				DownloadCount: set.DownloadCount,
				UpdatedAt:     set.UpdatedAt,
			})
			break
		}
	}

	sort.SliceStable(result.Sets, func(i, j int) bool {
		a, b := result.Sets[i], result.Sets[j]
		if (a.FavoriteRank > 0) != (b.FavoriteRank > 0) {
			return a.FavoriteRank > 0
		}
		if a.FavoriteRank != b.FavoriteRank {
			return a.FavoriteRank < b.FavoriteRank
		}
		return a.UpdatedAt.After(b.UpdatedAt)
	})
	if len(result.Sets) > newSetsLimit {
		result.Sets = result.Sets[:newSetsLimit]
	}
	addCovers(ctx, result.Sets)
	return result
}

// Each set's cover, by set ID and when it was updated
var coverCache struct {
	sync.Mutex
	covers map[string]*models.ImageFile
}

// addCovers adds each set's cover, reading the ones not kept yet from MediUX
func addCovers(ctx context.Context, sets []NewSet) {
	key := func(set NewSet) string { return set.SetID + "|" + set.UpdatedAt.String() }

	coverCache.Lock()
	kept := coverCache.covers
	coverCache.Unlock()

	covers := map[string]*models.ImageFile{}
	var mutex sync.Mutex
	var wait sync.WaitGroup
	reads := make(chan struct{}, coverReads)
	for i := range sets {
		if cover, found := kept[key(sets[i])]; found {
			covers[key(sets[i])] = cover
			continue
		}
		wait.Add(1)
		go func(set NewSet) {
			defer wait.Done()
			reads <- struct{}{}
			defer func() { <-reads }()
			cover, Err := mediux.GetSetCover(ctx, set.SetType, set.SetID)
			if Err.Message != "" {
				return // Read again next time
			}
			mutex.Lock()
			covers[key(set)] = cover
			mutex.Unlock()
		}(sets[i])
	}
	wait.Wait()

	for i := range sets {
		sets[i].Image = covers[key(sets[i])]
	}
	// Only the sets shown now are kept
	coverCache.Lock()
	coverCache.covers = covers
	coverCache.Unlock()
}
