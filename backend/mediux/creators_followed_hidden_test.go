package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
	"time"
)

func TestFollowedAndHiddenCreatorsAreKept(t *testing.T) {
	calls := 0
	previousFetch, previousToken := fetchFollowingHide, config.Current.Mediux.ApiToken
	t.Cleanup(func() {
		fetchFollowingHide, config.Current.Mediux.ApiToken = previousFetch, previousToken
		followHideCreators, followHideToken, followHideFetched = nil, "", time.Time{}
	})
	fetchFollowingHide = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		calls++
		return []models.MediuxCreatorInfo{{Username: "creator", Follow: true}}, logging.LogErrorInfo{}
	}
	config.Current.Mediux.ApiToken = "token"
	ctx := context.Background()

	for range 3 {
		if creators, Err := GetFollowedAndHiddenCreators(ctx); Err.Message != "" || len(creators) != 1 {
			t.Fatalf("creators = %+v, %s", creators, Err.Message)
		}
	}
	if calls != 1 {
		t.Errorf("MediUX was asked %d times, want once", calls)
	}

	// A new token gets the list again
	config.Current.Mediux.ApiToken = "new token"
	_, _ = GetFollowedAndHiddenCreators(ctx)
	if calls != 2 {
		t.Errorf("after a new token MediUX was asked %d times, want twice", calls)
	}

	// An old list is got again
	followHideFetched = time.Now().Add(-followHideMaxAge - time.Second)
	_, _ = GetFollowedAndHiddenCreators(ctx)
	if calls != 3 {
		t.Errorf("after the list got old MediUX was asked %d times, want 3", calls)
	}
}
