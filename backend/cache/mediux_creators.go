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

func (c *MediuxCreatorCache) StoreMediuxCreators(creators []models.MediuxCreatorInfo) {
	c.mu.Lock()
	defer c.mu.Unlock()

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
