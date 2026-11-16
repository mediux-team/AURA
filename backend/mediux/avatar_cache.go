package mediux

import (
	"aura/logging"
	"context"
	"sync"
	"time"
)

// AvatarCacheDuration is how long a creator's avatar is kept, here and in the browser
const AvatarCacheDuration = 24 * time.Hour

type cachedAvatar struct {
	imageData []byte
	imageType string
	fetchedAt time.Time
}

// avatarFetch is a request to MediUX for an avatar, shared by everyone asking for it at the same time
type avatarFetch struct {
	done      chan struct{}
	imageData []byte
	imageType string
	Err       logging.LogErrorInfo
}

// Set in tests
var fetchAvatar = GetAvatarImage

var (
	avatarCacheMu  sync.Mutex
	avatarCache    = map[string]cachedAvatar{}
	avatarFetching = map[string]*avatarFetch{}
)

// GetCachedAvatarImage gets a creator's avatar from memory, or from MediUX when it isn't there or is a day old.
// A page shows the same creator many times, so only one request goes to MediUX for them.
func GetCachedAvatarImage(ctx context.Context, avatarID string) (imageData []byte, imageType string, Err logging.LogErrorInfo) {
	avatarCacheMu.Lock()
	if cached, found := avatarCache[avatarID]; found && time.Since(cached.fetchedAt) < AvatarCacheDuration {
		avatarCacheMu.Unlock()
		return cached.imageData, cached.imageType, logging.LogErrorInfo{}
	}
	if fetch, found := avatarFetching[avatarID]; found {
		avatarCacheMu.Unlock()
		select {
		case <-fetch.done:
			return fetch.imageData, fetch.imageType, fetch.Err
		case <-ctx.Done():
			return nil, "", logging.LogErrorInfo{Message: "The request was cancelled while waiting for the avatar"}
		}
	}
	fetch := &avatarFetch{done: make(chan struct{})}
	avatarFetching[avatarID] = fetch
	avatarCacheMu.Unlock()

	// Not cancelled with this request, since others may be waiting for it
	fetch.imageData, fetch.imageType, fetch.Err = fetchAvatar(context.WithoutCancel(ctx), avatarID)

	avatarCacheMu.Lock()
	delete(avatarFetching, avatarID)
	// Only avatars that loaded are kept, so a failed one is tried again next time
	if fetch.Err.Message == "" && len(fetch.imageData) > 0 {
		avatarCache[avatarID] = cachedAvatar{imageData: fetch.imageData, imageType: fetch.imageType, fetchedAt: time.Now()}
	}
	// Drop the avatars that are a day old
	for id, cached := range avatarCache {
		if time.Since(cached.fetchedAt) >= AvatarCacheDuration {
			delete(avatarCache, id)
		}
	}
	avatarCacheMu.Unlock()
	close(fetch.done)

	return fetch.imageData, fetch.imageType, fetch.Err
}
