package cache

import (
	"aura/models"
	"slices"
	"strings"
	"sync"
)

// ---   Cache Global Variables (Backend Library Collections Cache) --- ---
var CollectionsStore *MediaServerCollectionsCache

type MediaServerCollectionsCache struct {
	// libraryTitle -> ratingKey -> CollectionItem
	collections map[string]map[string]*models.CollectionItem
	// The movies added to each collection while a library loads, by library then collection title.
	// They replace the collection's movies when the library finishes loading.
	loadingMembers map[string]map[string][]models.MediaItem
	mu             sync.RWMutex
	LastFullUpdate int64
}

// NewCollectionsCache creates a new CollectionsCache instance
func Cache_NewCollectionsCache() *MediaServerCollectionsCache {
	return &MediaServerCollectionsCache{
		collections:    make(map[string]map[string]*models.CollectionItem),
		loadingMembers: make(map[string]map[string][]models.MediaItem),
		LastFullUpdate: 0,
	}
}

func init() {
	CollectionsStore = Cache_NewCollectionsCache()
}

// ClearAllCollections removes every collection
func (msc *MediaServerCollectionsCache) ClearAllCollections() {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	msc.collections = make(map[string]map[string]*models.CollectionItem)
	msc.loadingMembers = make(map[string]map[string][]models.MediaItem)
	msc.LastFullUpdate = 0
}

// HasCollections is whether any library has a collection
func (msc *MediaServerCollectionsCache) HasCollections() bool {
	msc.mu.RLock()
	defer msc.mu.RUnlock()
	for _, lib := range msc.collections {
		if len(lib) > 0 {
			return true
		}
	}
	return false
}

func (msc *MediaServerCollectionsCache) GetAllCollections() []models.CollectionItem {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	out := []models.CollectionItem{}
	for _, lib := range msc.collections {
		for _, coll := range lib {
			out = append(out, *coll)
		}
	}
	return out
}

func (msc *MediaServerCollectionsCache) GetCollectionByRatingKey(ratingKey string) (*models.CollectionItem, bool) {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	for _, lib := range msc.collections {
		for _, coll := range lib {
			if coll.RatingKey == ratingKey {
				return coll, true
			}
		}
	}
	return nil, false
}

func (msc *MediaServerCollectionsCache) UpsertCollection(collection *models.CollectionItem) {
	msc.mu.Lock()
	defer msc.mu.Unlock()

	lib := msc.collections[collection.LibraryTitle]
	if lib == nil {
		lib = make(map[string]*models.CollectionItem)
		msc.collections[collection.LibraryTitle] = lib
	}
	// A collection fetched without its movies keeps the ones it has
	if existing, ok := lib[collection.RatingKey]; ok && len(collection.MediaItems) == 0 {
		collection.MediaItems = existing.MediaItems
	}
	lib[collection.RatingKey] = collection
}

func (msc *MediaServerCollectionsCache) UpdateMediaItemInCollectionByIndex(collectionIndex string, item *models.MediaItem) {
	msc.mu.Lock()
	defer msc.mu.Unlock()

	if item == nil || item.LibraryTitle == "" {
		return
	}

	lib := msc.collections[item.LibraryTitle]
	if lib == nil {
		return
	}

	// Collections are stored by rating key, which isn't always the same as the index
	var collection *models.CollectionItem
	for _, coll := range lib {
		if coll != nil && coll.Index == collectionIndex {
			collection = coll
			break
		}
	}
	if collection == nil {
		return
	}

	for i := range collection.MediaItems {
		if collection.MediaItems[i].RatingKey == item.RatingKey {
			// Update existing item
			collection.MediaItems[i] = *item
			return
		}
	}

	// If not found, append new item
	collection.MediaItems = append(collection.MediaItems, *item)
}

func (msc *MediaServerCollectionsCache) UpdateMediaItemInCollectionByTitle(collectionTitle string, item *models.MediaItem) {
	msc.mu.Lock()
	defer msc.mu.Unlock()

	if item == nil || item.LibraryTitle == "" {
		return
	}

	// While the library loads, the movies are kept aside until it finishes
	if loading, ok := msc.loadingMembers[item.LibraryTitle]; ok {
		members := loading[collectionTitle]
		for i := range members {
			if members[i].RatingKey == item.RatingKey {
				members[i] = *item
				return
			}
		}
		loading[collectionTitle] = append(members, *item)
		return
	}

	lib := msc.collections[item.LibraryTitle]
	if lib == nil {
		return
	}

	for _, collection := range lib {
		if collection == nil || collection.Title != collectionTitle {
			continue
		}

		for i := range collection.MediaItems {
			if collection.MediaItems[i].RatingKey == item.RatingKey {
				collection.MediaItems[i] = *item
				return
			}
		}

		collection.MediaItems = append(collection.MediaItems, *item)
		return
	}

}

// StartLoadingMembers keeps the movies added to a library's collections aside until FinishLoadingMembers,
// so the collections keep their current movies while the library loads
func (msc *MediaServerCollectionsCache) StartLoadingMembers(libraryTitle string) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	msc.loadingMembers[libraryTitle] = map[string][]models.MediaItem{}
}

// FinishLoadingMembers replaces the movies of the library's collections with the ones added while it loaded
func (msc *MediaServerCollectionsCache) FinishLoadingMembers(libraryTitle string) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	loading, ok := msc.loadingMembers[libraryTitle]
	if !ok {
		return
	}
	delete(msc.loadingMembers, libraryTitle)
	for _, collection := range msc.collections[libraryTitle] {
		if collection != nil {
			collection.MediaItems = loading[collection.Title]
		}
	}
}

// StopLoadingMembers stops keeping a library's movies aside, without changing its collections
func (msc *MediaServerCollectionsCache) StopLoadingMembers(libraryTitle string) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	delete(msc.loadingMembers, libraryTitle)
}

// SetCollectionMembers replaces the movies of a collection
func (msc *MediaServerCollectionsCache) SetCollectionMembers(ratingKey string, items []models.MediaItem) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	for _, lib := range msc.collections {
		if collection, ok := lib[ratingKey]; ok && collection != nil {
			collection.MediaItems = items
			return
		}
	}
}

// RemoveCollection removes a collection, like one deleted on the media server
func (msc *MediaServerCollectionsCache) RemoveCollection(ratingKey string) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	for libraryTitle, lib := range msc.collections {
		delete(lib, ratingKey)
		if len(lib) == 0 {
			delete(msc.collections, libraryTitle)
		}
	}
}

// Retain removes the collections whose rating keys aren't in keep
func (msc *MediaServerCollectionsCache) Retain(keep map[string]bool) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	for libraryTitle, lib := range msc.collections {
		for ratingKey := range lib {
			if !keep[ratingKey] {
				delete(lib, ratingKey)
			}
		}
		if len(lib) == 0 {
			delete(msc.collections, libraryTitle)
		}
	}
}

// SetAllCollections replaces every collection, for example with the ones saved in the database
func (msc *MediaServerCollectionsCache) SetAllCollections(collections []models.CollectionItem) {
	msc.mu.Lock()
	defer msc.mu.Unlock()
	msc.collections = make(map[string]map[string]*models.CollectionItem)
	for i := range collections {
		collection := collections[i]
		lib := msc.collections[collection.LibraryTitle]
		if lib == nil {
			lib = make(map[string]*models.CollectionItem)
			msc.collections[collection.LibraryTitle] = lib
		}
		lib[collection.RatingKey] = &collection
	}
}

// FindCollectionForMovie returns the media server collection that a MediUX collection's images apply to, for a movie in it.
// It's the best of CollectionsForMovie that matches: it has the same TMDB ID or title, or most of its movies are in the
// MediUX collection. It's returned without its movies.
func (msc *MediaServerCollectionsCache) FindCollectionForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID string, collectionMovieTMDBIDs []string) (models.CollectionItem, bool) {
	for _, ranked := range msc.rankCollectionsForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID, collectionMovieTMDBIDs) {
		if ranked.match {
			return ranked.collection, true
		}
	}
	return models.CollectionItem{}, false
}

// HasMatchInLibrary is whether the library has a collection that matches the TMDB collection, for a movie in it.
// A bigger collection like a franchise box set isn't a match.
func (msc *MediaServerCollectionsCache) HasMatchInLibrary(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID string, collectionMovieTMDBIDs []string) bool {
	for _, ranked := range msc.rankCollectionsForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID, collectionMovieTMDBIDs) {
		if ranked.match && ranked.collection.LibraryTitle == libraryTitle {
			return true
		}
	}
	return false
}

// CollectionsForMovie are the media server collections a MediUX collection's images can apply to, for a movie in it.
// They have the movie or the same TMDB ID. In the movie's library, a collection without the movie is used too when it
// matches, like one with the MediUX collection's other movies. The ones that match come first, then the same TMDB ID, then
// the most of the MediUX collection's movies, then in the movie's library, then the fewest other movies.
// They're returned without their movies.
func (msc *MediaServerCollectionsCache) CollectionsForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID string, collectionMovieTMDBIDs []string) []models.CollectionItem {
	ranked := msc.rankCollectionsForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID, collectionMovieTMDBIDs)
	collections := make([]models.CollectionItem, 0, len(ranked))
	for _, r := range ranked {
		collections = append(collections, r.collection)
	}
	return collections
}

type rankedCollection struct {
	collection models.CollectionItem
	match      bool
}

func (msc *MediaServerCollectionsCache) rankCollectionsForMovie(collectionTMDBID, collectionTitle, libraryTitle, movieTMDBID string, collectionMovieTMDBIDs []string) []rankedCollection {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	inMediuxCollection := make(map[string]bool, len(collectionMovieTMDBIDs))
	for _, id := range collectionMovieTMDBIDs {
		inMediuxCollection[id] = true
	}

	type score struct {
		match, sameTMDB, overlap, sameLibrary, others int
	}
	better := func(a, b score) bool {
		if a.match != b.match {
			return a.match > b.match
		}
		if a.sameTMDB != b.sameTMDB {
			return a.sameTMDB > b.sameTMDB
		}
		if a.overlap != b.overlap {
			return a.overlap > b.overlap
		}
		if a.sameLibrary != b.sameLibrary {
			return a.sameLibrary > b.sameLibrary
		}
		return a.others < b.others
	}

	type candidate struct {
		collection *models.CollectionItem
		score      score
	}
	candidates := []candidate{}
	for _, lib := range msc.collections {
		for _, collection := range lib {
			if collection == nil {
				continue
			}
			s := score{}
			hasMovie := false
			for _, member := range collection.MediaItems {
				if member.TMDB_ID == movieTMDBID {
					hasMovie = true
				}
				if inMediuxCollection[member.TMDB_ID] {
					s.overlap++
				} else {
					s.others++
				}
			}
			if collectionTMDBID != "" && collection.TMDB_ID == collectionTMDBID {
				s.sameTMDB = 1
			}
			sameTitle := collectionTitle != "" && strings.EqualFold(strings.TrimSpace(collection.Title), strings.TrimSpace(collectionTitle))
			// A bigger collection like a franchise box set only has a few of the MediUX collection's movies
			if s.sameTMDB == 1 || sameTitle || s.overlap >= s.others {
				s.match = 1
			}
			if collection.LibraryTitle == libraryTitle {
				s.sameLibrary = 1
			}
			// Without the movie, it's a collection in its library with the same title or the MediUX collection's other movies
			if !hasMovie && s.sameTMDB == 0 && (s.sameLibrary == 0 || s.match == 0 || (!sameTitle && s.overlap < 2)) {
				continue
			}
			candidates = append(candidates, candidate{collection, s})
		}
	}
	// Ties go to the lowest rating key, so the same collection is always picked
	slices.SortFunc(candidates, func(a, b candidate) int {
		switch {
		case better(a.score, b.score):
			return -1
		case better(b.score, a.score):
			return 1
		}
		return strings.Compare(a.collection.RatingKey, b.collection.RatingKey)
	})

	ranked := make([]rankedCollection, 0, len(candidates))
	for _, c := range candidates {
		collection := *c.collection
		collection.MediaItems = nil
		ranked = append(ranked, rankedCollection{collection: collection, match: c.score.match == 1})
	}
	return ranked
}

// MissingMovies are the TMDB IDs of the TMDB collection's movies that the collection doesn't have. It's none for a collection
// that isn't the TMDB collection's, like a franchise box set: one without its TMDB ID and with more other movies than its movies.
func (msc *MediaServerCollectionsCache) MissingMovies(ratingKey, collectionTMDBID string, collectionMovieTMDBIDs []string) []string {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	for _, lib := range msc.collections {
		collection, found := lib[ratingKey]
		if !found || collection == nil {
			continue
		}
		has := map[string]bool{}
		for _, member := range collection.MediaItems {
			has[member.TMDB_ID] = true
		}
		overlap := 0
		for _, id := range collectionMovieTMDBIDs {
			if has[id] {
				overlap++
			}
		}
		if (collectionTMDBID == "" || collection.TMDB_ID != collectionTMDBID) && overlap < len(has)-overlap {
			return nil
		}
		missing := []string{}
		for _, id := range collectionMovieTMDBIDs {
			if !has[id] {
				missing = append(missing, id)
			}
		}
		return missing
	}
	return nil
}

// CollectionMatch is how well a media server collection matches a TMDB collection
type CollectionMatch struct {
	Collection models.CollectionItem // Without its movies
	SameTMDB   bool                  // It has the TMDB collection's ID, Plex collections never do
	Overlap    int                   // Its movies that are in the TMDB collection
	Others     int                   // Its movies that aren't
}

// FindSavedCollection returns the media server collection in the library that a saved collection's images apply to.
// It's the one with the TMDB collection's ID, then the most of its movies, then the fewest other movies.
func (msc *MediaServerCollectionsCache) FindSavedCollection(collectionTMDBID, libraryTitle string, collectionMovieTMDBIDs []string) (CollectionMatch, bool) {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	inCollection := make(map[string]bool, len(collectionMovieTMDBIDs))
	for _, id := range collectionMovieTMDBIDs {
		inCollection[id] = true
	}
	better := func(a, b CollectionMatch) bool {
		if a.SameTMDB != b.SameTMDB {
			return a.SameTMDB
		}
		if a.Overlap != b.Overlap {
			return a.Overlap > b.Overlap
		}
		return a.Others < b.Others
	}

	var best *CollectionMatch
	for _, collection := range msc.collections[libraryTitle] {
		if collection == nil {
			continue
		}
		m := CollectionMatch{Collection: *collection, SameTMDB: collectionTMDBID != "" && collection.TMDB_ID == collectionTMDBID}
		for _, member := range collection.MediaItems {
			if inCollection[member.TMDB_ID] {
				m.Overlap++
			} else {
				m.Others++
			}
		}
		if !m.SameTMDB && m.Overlap == 0 {
			continue
		}
		// Ties go to the lowest rating key, so the same collection is always picked
		if best == nil || better(m, *best) || (!better(*best, m) && m.Collection.RatingKey < best.Collection.RatingKey) {
			best = &m
		}
	}
	if best == nil {
		return CollectionMatch{}, false
	}
	best.Collection.MediaItems = nil
	return *best, true
}

// FindLibraryCollection returns the collection in the library with the rating key, then the TMDB ID, then the title, without its movies
func (msc *MediaServerCollectionsCache) FindLibraryCollection(libraryTitle, ratingKey, collectionTMDBID, title string) (models.CollectionItem, bool) {
	msc.mu.RLock()
	defer msc.mu.RUnlock()

	var byTMDB, byTitle *models.CollectionItem
	for _, collection := range msc.collections[libraryTitle] {
		if collection == nil {
			continue
		}
		switch {
		case ratingKey != "" && collection.RatingKey == ratingKey:
			found := *collection
			found.MediaItems = nil
			return found, true
		case collectionTMDBID != "" && collection.TMDB_ID == collectionTMDBID:
			byTMDB = collection
		case byTitle == nil && title != "" && strings.EqualFold(collection.Title, title):
			byTitle = collection
		}
	}
	for _, collection := range []*models.CollectionItem{byTMDB, byTitle} {
		if collection != nil {
			found := *collection
			found.MediaItems = nil
			return found, true
		}
	}
	return models.CollectionItem{}, false
}
