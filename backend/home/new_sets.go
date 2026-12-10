package home

import (
	"aura/cache"
	"aura/library"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"slices"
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

// NewSets is the sets made or updated on MediUX lately, for items on the main media server or for every item
type NewSets struct {
	Days    int      `json:"days"`
	Sets    []NewSet `json:"sets"`
	Total   int      `json:"total"` // The sets matching the query, on every page
	Page    int      `json:"page"`
	PerPage int      `json:"per_page"`
	Error   string   `json:"error,omitempty"` // Why MediUX's feed couldn't be read
}

// NewSetsQuery is which new sets are wanted
type NewSetsQuery struct {
	All          bool   // Every set in MediUX's feed, not only sets for the main media server's items that don't have them saved
	Type         string // movie, show or collection, empty for every type
	NotInLibrary bool   // Only sets for items not on the main media server
	Creator      string // Part of the creator's username
	NewestFirst  bool   // Newest first, without favorite creators first
	Page         int    // From 1
	PerPage      int    // newSetsLimit when 0
}

// NewSet is a set made or updated on MediUX. A collection set is shown for one of its movies on the main media server.
type NewSet struct {
	Item          library.Item      `json:"item"`       // Empty when the item isn't on the main media server
	InLibrary     bool              `json:"in_library"` // The item, or one of a collection's movies, is on the main media server
	Saved         bool              `json:"saved"`      // The set is saved for the item
	ItemTMDB_ID   string            `json:"item_tmdb_id"`
	ItemTitle     string            `json:"item_title"` // The movie, show or collection the set is for, as MediUX names it
	ItemYear      int               `json:"item_year,omitempty"`
	SetID         string            `json:"set_id"`
	SetTitle      string            `json:"set_title"`
	SetType       string            `json:"set_type"` // movie, show or collection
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

// collectionSet is the movies a collection set has images for, and its cover
type collectionSet struct {
	updatedAt time.Time
	movieIDs  []string
	cover     *models.ImageFile
}

// The feed, the creators you hide and the collection sets' movies, read again in the background once older than newSetsCache
var feedCache struct {
	sync.Mutex
	sets        []mediux.ChangedSet
	hidden      map[string]bool
	collections map[string]collectionSet // By set ID
	readAt      time.Time
	refreshing  bool
}

// Reads a collection set's movies and cover, replaced in tests
var getCollectionSet = mediux.GetCollectionSetMovies

// Reads a set's cover, replaced in tests
var getSetCover = mediux.GetSetCover

// Reads the feed again without waiting for it, replaced in tests
var refreshInBackground = func() { go refreshFeed() }

// changedSets is MediUX's feed of the sets changed in the last days, the creators you hide and the collection sets' movies.
// Once read, the kept copy is used right away and an old one is read again in the background.
func changedSets(ctx context.Context, now time.Time) ([]mediux.ChangedSet, map[string]bool, map[string]collectionSet, string) {
	feedCache.Lock()
	if !feedCache.readAt.IsZero() {
		sets, hidden, collections := feedCache.sets, feedCache.hidden, feedCache.collections
		if now.Sub(feedCache.readAt) >= newSetsCache && !feedCache.refreshing {
			feedCache.refreshing = true
			refreshInBackground()
		}
		feedCache.Unlock()
		return sets, hidden, collections, ""
	}
	feedCache.Unlock()
	return readFeed(ctx, now)
}

// readFeed reads MediUX's feed, the creators you hide and the collection sets' movies, and keeps them
func readFeed(ctx context.Context, now time.Time) ([]mediux.ChangedSet, map[string]bool, map[string]collectionSet, string) {
	// The creators you hide are read while the feed is
	var hidden map[string]bool
	var wait sync.WaitGroup
	wait.Go(func() { hidden = hiddenCreators(ctx) })
	sets, _, Err := mediux.GetChangedSets(ctx, now.AddDate(0, 0, -newSetsDays))
	wait.Wait()
	if Err.Message != "" {
		return nil, nil, nil, Err.Message
	}
	collections := readCollectionSets(ctx, sets, hidden)
	feedCache.Lock()
	feedCache.sets, feedCache.hidden, feedCache.collections, feedCache.readAt = sets, hidden, collections, now
	feedCache.Unlock()
	return sets, hidden, collections, ""
}

// readCollectionSets reads the movies of the feed's collection sets, keeping the ones that haven't changed.
// A set MediUX can't read is left out until the next read.
func readCollectionSets(ctx context.Context, sets []mediux.ChangedSet, hidden map[string]bool) map[string]collectionSet {
	feedCache.Lock()
	kept := feedCache.collections
	feedCache.Unlock()

	collections := map[string]collectionSet{}
	var mutex sync.Mutex
	var wait sync.WaitGroup
	reads := make(chan struct{}, coverReads)
	for _, set := range sets {
		if set.Type != "collection" || hidden[strings.ToLower(set.Creator)] {
			continue
		}
		// The reads started below write to collections too
		mutex.Lock()
		_, found := collections[set.ID]
		previous, isKept := kept[set.ID]
		switch {
		case found:
		case isKept && previous.updatedAt.Equal(set.UpdatedAt):
			collections[set.ID] = previous
		default:
			collections[set.ID] = collectionSet{} // Read once
		}
		mutex.Unlock()
		if found || (isKept && previous.updatedAt.Equal(set.UpdatedAt)) {
			continue
		}
		wait.Add(1)
		go func(set mediux.ChangedSet) {
			defer wait.Done()
			reads <- struct{}{}
			defer func() { <-reads }()
			movieIDs, cover, Err := getCollectionSet(ctx, set.ID)
			mutex.Lock()
			defer mutex.Unlock()
			if Err.Message != "" {
				delete(collections, set.ID)
				return
			}
			collections[set.ID] = collectionSet{updatedAt: set.UpdatedAt, movieIDs: movieIDs, cover: cover}
		}(set)
	}
	wait.Wait()
	return collections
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
	if _, _, _, errMessage := readFeed(ctx, time.Now()); errMessage != "" {
		logAction.SetError("Failed to refresh New Sets", "The kept copy is used until MediUX can be read", map[string]any{"error": errMessage})
	}
}

// newSets is the movie, show and collection sets from MediUX's feed, for the main media server's items or for every item.
// Sets by creators you hide on MediUX are left out. For your items only, sets already saved for the item and items
// that are always ignored are left out too.
// A collection set is shown for the first of its movies on the media server that doesn't have it saved.
// Favorite creators come first, then the newest.
func newSets(ctx context.Context, now time.Time, query NewSetsQuery) NewSets {
	if query.Page < 1 {
		query.Page = 1
	}
	if query.PerPage < 1 {
		query.PerPage = newSetsLimit
	}
	result := NewSets{Days: newSetsDays, Sets: []NewSet{}, Page: query.Page, PerPage: query.PerPage}
	feed, hidden, collections, errMessage := changedSets(ctx, now)
	if errMessage != "" {
		result.Error = errMessage
		return result
	}

	since := now.AddDate(0, 0, -newSetsDays)
	creator := strings.ToLower(strings.TrimSpace(query.Creator))
	seen := map[string]bool{}
	for _, set := range feed {
		if seen[set.ID] || hidden[strings.ToLower(set.Creator)] {
			continue
		}
		if (query.Type != "" && set.Type != query.Type) || (creator != "" && !strings.Contains(strings.ToLower(set.Creator), creator)) {
			continue
		}
		var item *models.MediaItem
		var cover *models.ImageFile
		switch set.Type {
		case "movie", "show":
			item = setItem(set.ItemTMDB_ID, set.Type, set.ID, query.All)
		case "collection":
			collection := collections[set.ID]
			item = collectionItem(collection.movieIDs, set.ID, query.All)
			cover = collection.cover
		}
		if (item == nil && !query.All) || (item != nil && query.NotInLibrary) {
			continue
		}
		seen[set.ID] = true
		newSet := NewSet{
			InLibrary:     item != nil,
			ItemTMDB_ID:   set.ItemTMDB_ID,
			ItemTitle:     set.ItemTitle,
			ItemYear:      set.ItemYear,
			SetID:         set.ID,
			SetTitle:      set.Title,
			SetType:       set.Type,
			SetCreator:    set.Creator,
			New:           !set.CreatedAt.Before(since),
			FavoriteRank:  favoriteRank(set.Creator),
			DownloadCount: set.DownloadCount,
			UpdatedAt:     set.UpdatedAt,
			Image:         cover,
		}
		if item != nil {
			newSet.Item = library.ItemOf(item)
			newSet.Saved = hasSavedSet(item.DBSavedSets, set.ID)
		}
		result.Sets = append(result.Sets, newSet)
	}

	sort.SliceStable(result.Sets, func(i, j int) bool {
		a, b := result.Sets[i], result.Sets[j]
		if query.NewestFirst {
			return a.UpdatedAt.After(b.UpdatedAt)
		}
		if (a.FavoriteRank > 0) != (b.FavoriteRank > 0) {
			return a.FavoriteRank > 0
		}
		if a.FavoriteRank != b.FavoriteRank {
			return a.FavoriteRank < b.FavoriteRank
		}
		return a.UpdatedAt.After(b.UpdatedAt)
	})
	result.Total = len(result.Sets)
	start := min((query.Page-1)*query.PerPage, result.Total)
	result.Sets = result.Sets[start:min(start+query.PerPage, result.Total)]
	addCovers(ctx, result.Sets, feed)
	return result
}

// setItem is the movie or show the set is for. With all, an item that has the set saved or is always ignored is used too.
func setItem(tmdbID, itemType, setID string, all bool) *models.MediaItem {
	if item := unsavedItem(tmdbID, itemType, setID); item != nil || !all {
		return item
	}
	return anyItem(tmdbID, itemType)
}

// collectionItem is the first of a collection set's movies on the media server, one without the set saved first
func collectionItem(movieIDs []string, setID string, all bool) *models.MediaItem {
	for _, movieID := range movieIDs {
		if item := unsavedItem(movieID, "movie", setID); item != nil {
			return item
		}
	}
	if !all {
		return nil
	}
	for _, movieID := range movieIDs {
		if item := anyItem(movieID, "movie"); item != nil {
			return item
		}
	}
	return nil
}

// anyItem is the item in the first library that has it, nil when there's none
func anyItem(tmdbID, itemType string) *models.MediaItem {
	if tmdbID == "" {
		return nil
	}
	items := cache.LibraryStore.GetMediaItemsByTMDBID(tmdbID)
	slices.SortStableFunc(items, func(a, b models.MediaItem) int { return strings.Compare(a.LibraryTitle, b.LibraryTitle) })
	for _, item := range items {
		if item.Type == itemType {
			return &item
		}
	}
	return nil
}

// unsavedItem is the item in the first library that has it, without the set saved, nil when there's none.
// Items that are always ignored are left out.
func unsavedItem(tmdbID, itemType, setID string) *models.MediaItem {
	if tmdbID == "" {
		return nil
	}
	// The same library each time, the first by name
	items := cache.LibraryStore.GetMediaItemsByTMDBID(tmdbID)
	slices.SortStableFunc(items, func(a, b models.MediaItem) int { return strings.Compare(a.LibraryTitle, b.LibraryTitle) })
	for _, item := range items {
		if item.Type != itemType || (item.IgnoredInDB && item.IgnoredMode == "always") || hasSavedSet(item.DBSavedSets, setID) {
			continue
		}
		return &item
	}
	return nil
}

// Each set's cover, by set ID and when it was updated
var coverCache struct {
	sync.Mutex
	covers map[string]*models.ImageFile
}

// addCovers adds each movie and show set's cover, reading the ones not kept yet from MediUX.
// Collection sets already have theirs. Covers are kept while their set is in the feed.
func addCovers(ctx context.Context, sets []NewSet, feed []mediux.ChangedSet) {
	key := func(set NewSet) string { return set.SetID + "|" + set.UpdatedAt.String() }

	coverCache.Lock()
	kept := coverCache.covers
	coverCache.Unlock()

	covers := map[string]*models.ImageFile{}
	var mutex sync.Mutex
	var wait sync.WaitGroup
	reads := make(chan struct{}, coverReads)
	for i := range sets {
		if sets[i].SetType == "collection" {
			continue
		}
		if cover, found := kept[key(sets[i])]; found {
			covers[key(sets[i])] = cover
			continue
		}
		wait.Add(1)
		go func(set NewSet) {
			defer wait.Done()
			reads <- struct{}{}
			defer func() { <-reads }()
			cover, Err := getSetCover(ctx, set.SetType, set.SetID)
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
		if sets[i].SetType != "collection" {
			sets[i].Image = covers[key(sets[i])]
		}
	}
	// The covers of sets still in the feed are kept, for the other pages and the Dashboard
	inFeed := map[string]bool{}
	for _, set := range feed {
		inFeed[set.ID+"|"+set.UpdatedAt.String()] = true
	}
	for k, cover := range kept {
		if _, found := covers[k]; !found && inFeed[k] {
			covers[k] = cover
		}
	}
	coverCache.Lock()
	coverCache.covers = covers
	coverCache.Unlock()
}
