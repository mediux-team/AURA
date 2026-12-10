package cache

import (
	"aura/models"
	"context"
	"slices"
	"sync"
)

// ItemsWithoutTMDBStore is the main media server's items that have no TMDB ID, by library.
// The rest of aura needs a TMDB ID, so they're kept apart, only for the Media Items page to list them.
var ItemsWithoutTMDBStore = &itemsWithoutTMDB{byLibrary: map[string][]models.MediaItem{}}

type itemsWithoutTMDB struct {
	mu        sync.RWMutex
	byLibrary map[string][]models.MediaItem
}

// SetLibrary replaces a library's items without a TMDB ID with the ones its last load found
func (s *itemsWithoutTMDB) SetLibrary(libraryTitle string, items []models.MediaItem) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(items) == 0 {
		delete(s.byLibrary, libraryTitle)
		return
	}
	s.byLibrary[libraryTitle] = slices.Clone(items)
}

// KeepLibraries removes the libraries that aren't used any more
func (s *itemsWithoutTMDB) KeepLibraries(libraryTitles []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for title := range s.byLibrary {
		if !slices.Contains(libraryTitles, title) {
			delete(s.byLibrary, title)
		}
	}
}

// ForEach calls fn with a copy of each item without a TMDB ID
func (s *itemsWithoutTMDB) ForEach(fn func(item models.MediaItem)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, items := range s.byLibrary {
		for _, item := range items {
			fn(item)
		}
	}
}

// Get returns the item without a TMDB ID with this rating key in the library
func (s *itemsWithoutTMDB) Get(libraryTitle, ratingKey string) (models.MediaItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, item := range s.byLibrary[libraryTitle] {
		if item.RatingKey == ratingKey {
			return item, true
		}
	}
	return models.MediaItem{}, false
}

// GetByRatingKey returns the item without a TMDB ID with this rating key in any library
func (s *itemsWithoutTMDB) GetByRatingKey(ratingKey string) (models.MediaItem, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, items := range s.byLibrary {
		for _, item := range items {
			if item.RatingKey == ratingKey {
				return item, true
			}
		}
	}
	return models.MediaItem{}, false
}

// SkippedItems collects the items a library load skipped for having no TMDB ID
type SkippedItems struct {
	mu    sync.Mutex
	items []models.MediaItem
}

// Items returns the items collected so far
func (s *SkippedItems) Items() []models.MediaItem {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.items)
}

type skippedItemsKey struct{}

// WithSkippedItems has the media server add the items it skips for having no TMDB ID to skipped
func WithSkippedItems(ctx context.Context, skipped *SkippedItems) context.Context {
	return context.WithValue(ctx, skippedItemsKey{}, skipped)
}

// AddSkippedItem keeps an item skipped for having no TMDB ID, when the load collects them
func AddSkippedItem(ctx context.Context, item models.MediaItem) {
	skipped, _ := ctx.Value(skippedItemsKey{}).(*SkippedItems)
	if skipped == nil {
		return
	}
	skipped.mu.Lock()
	defer skipped.mu.Unlock()
	skipped.items = append(skipped.items, item)
}
