package cache

import (
	"aura/models"
	"sync"
)

var MediuxItems *MediuxItemCache

// MediuxItemCache is the movies, shows and collections that have sets on MediUX
type MediuxItemCache struct {
	items    map[string]map[string]struct{} // Key: ItemType, Value: the TMDB IDs
	complete bool                           // Every chunk of the index was read, so a title that isn't here has no sets
	mu       sync.RWMutex
}

func NewMediuxItemCache() *MediuxItemCache {
	return &MediuxItemCache{
		items: make(map[string]map[string]struct{}),
	}
}

func init() {
	MediuxItems = NewMediuxItemCache()
}

// StoreMediuxItems replaces the titles that have sets, by item type (movie, show or collection)
func (c *MediuxItemCache) StoreMediuxItems(withSets map[string][]models.MediuxContentID, complete bool) {
	items := map[string]map[string]struct{}{}
	for itemType, list := range withSets {
		items[itemType] = map[string]struct{}{}
		for _, value := range list {
			if value.ID != "" {
				items[itemType][value.ID] = struct{}{}
			}
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = items
	c.complete = complete
}

func (c *MediuxItemCache) GetCountMediuxItems() (movieCount int, showsCount int) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items["movie"]), len(c.items["show"])
}

func (c *MediuxItemCache) CheckItemExists(itemType string, tmdbID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, found := c.items[itemType][tmdbID]
	return found
}

// HasNoSets is whether the whole index was read and the title isn't in it
func (c *MediuxItemCache) HasNoSets(itemType string, tmdbID string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ids, loaded := c.items[itemType]
	if !c.complete || !loaded {
		return false
	}
	_, found := ids[tmdbID]
	return !found
}
