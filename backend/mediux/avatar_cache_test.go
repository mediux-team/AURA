package mediux

import (
	"aura/logging"
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetCachedAvatarImage(t *testing.T) {
	previous := fetchAvatar
	t.Cleanup(func() {
		fetchAvatar = previous
		avatarCacheMu.Lock()
		avatarCache = map[string]cachedAvatar{}
		avatarCacheMu.Unlock()
	})
	var fetches atomic.Int32
	release := make(chan struct{})
	fetchAvatar = func(ctx context.Context, avatarID string) ([]byte, string, logging.LogErrorInfo) {
		fetches.Add(1)
		<-release
		return []byte("image-" + avatarID), "image/png", logging.LogErrorInfo{}
	}

	// A page asking for the same avatar many times at once sends one request
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if data, imageType, Err := GetCachedAvatarImage(context.Background(), "a"); Err.Message != "" || string(data) != "image-a" || imageType != "image/png" {
				t.Errorf("got %q %q %s", data, imageType, Err.Message)
			}
		})
	}
	time.Sleep(20 * time.Millisecond)
	close(release)
	wg.Wait()
	if n := fetches.Load(); n != 1 {
		t.Errorf("fetched %d times, want 1", n)
	}

	// Later it comes from the cache
	GetCachedAvatarImage(context.Background(), "a")
	if n := fetches.Load(); n != 1 {
		t.Errorf("fetched %d times, want 1", n)
	}

	// A day later it's fetched again
	avatarCacheMu.Lock()
	cached := avatarCache["a"]
	cached.fetchedAt = time.Now().Add(-AvatarCacheDuration)
	avatarCache["a"] = cached
	avatarCacheMu.Unlock()
	GetCachedAvatarImage(context.Background(), "a")
	if n := fetches.Load(); n != 2 {
		t.Errorf("fetched %d times, want 2", n)
	}
}
