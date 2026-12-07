package cache

import (
	"sync"
)

var MediuxItems *MediuxItemCache

// MediuxTitle is a title with sets in MediUX's title index, with when it last changed
type MediuxTitle struct {
	UpdatedAt        string // Its details
	ArtworkUpdatedAt string // Its sets and their images
}

// MediuxItemCache is the movies, shows and collections that have sets on MediUX
type MediuxItemCache struct {
	items    map[string]map[string]MediuxTitle // Key: ItemType, then TMDB ID
	complete bool                              // Every chunk of the index was read, so a title that isn't here has no sets
	mu       sync.RWMutex
}

func NewMediuxItemCache() *MediuxItemCache {
	return &MediuxItemCache{
		items: make(map[string]map[string]MediuxTitle),
	}
}

func init() {
	MediuxItems = NewMediuxItemCache()
}

// StoreMediuxItems replaces the titles that have sets, by item type (movie, show or collection) and TMDB ID
func (c *MediuxItemCache) StoreMediuxItems(withSets map[string]map[string]MediuxTitle, complete bool) {
	items := map[string]map[string]MediuxTitle{}
	for itemType, titles := range withSets {
		items[itemType] = map[string]MediuxTitle{}
		for id, title := range titles {
			if id != "" {
				items[itemType][id] = title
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

// Title is a title with sets, with when it last changed
func (c *MediuxItemCache) Title(itemType string, tmdbID string) (MediuxTitle, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	title, found := c.items[itemType][tmdbID]
	return title, found
}
