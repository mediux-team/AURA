package cache

import (
	"aura/models"
	"sync"
)

var MediuxItems *MediuxItemCache

// MediuxItemCache is the movies and shows that have sets on MediUX
type MediuxItemCache struct {
	items map[string]map[string]struct{} // Key: ItemType, Value: the TMDB IDs
	mu    sync.RWMutex
}

func NewMediuxItemCache() *MediuxItemCache {
	return &MediuxItemCache{
		items: make(map[string]map[string]struct{}),
	}
}

func init() {
	MediuxItems = NewMediuxItemCache()
}

// StoreMediuxItems replaces the movies and shows that have sets
func (c *MediuxItemCache) StoreMediuxItems(movies, shows []models.MediuxContentID) {
	items := map[string]map[string]struct{}{"movie": {}, "show": {}}
	for itemType, list := range map[string][]models.MediuxContentID{"movie": movies, "show": shows} {
		for _, value := range list {
			if value.ID != "" {
				items[itemType][value.ID] = struct{}{}
			}
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = items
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
