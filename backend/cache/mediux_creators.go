package cache

import (
	"aura/models"
	"sync"
	"time"
)

var MediuxCreators *MediuxCreatorCache

type MediuxCreatorCache struct {
	creators       map[string]*models.MediuxCreatorInfo // Key: Username
	mu             sync.RWMutex
	LastFullUpdate int64
}

func Cache_NewMediuxCreatorCache() *MediuxCreatorCache {
	return &MediuxCreatorCache{
		creators: make(map[string]*models.MediuxCreatorInfo),
	}
}

func init() {
	MediuxCreators = Cache_NewMediuxCreatorCache()
}

// StoreMediuxCreators adds the creators, and updates the ones already kept
func (c *MediuxCreatorCache) StoreMediuxCreators(creators []models.MediuxCreatorInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store(creators)
}

// ReplaceMediuxCreators keeps only these creators, so ones MediUX no longer lists are dropped
func (c *MediuxCreatorCache) ReplaceMediuxCreators(creators []models.MediuxCreatorInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.creators = make(map[string]*models.MediuxCreatorInfo, len(creators))
	c.store(creators)
}

func (c *MediuxCreatorCache) store(creators []models.MediuxCreatorInfo) {
	for i := range creators {
		creator := &creators[i]
		c.creators[creator.Username] = creator
	}
	c.LastFullUpdate = time.Now().Unix()
}

func (c *MediuxCreatorCache) GetMediuxCreators() []models.MediuxCreatorInfo {
	c.mu.RLock()
	defer c.mu.RUnlock()

	creatorList := make([]models.MediuxCreatorInfo, 0, len(c.creators))
	for _, creator := range c.creators {
		creatorList = append(creatorList, *creator)
	}
	return creatorList
}

func (c *MediuxCreatorCache) GetMediuxCreatorByUsername(username string) (*models.MediuxCreatorInfo, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	creator, exists := c.creators[username]
	return creator, exists
}
