package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"testing"
	"time"
)

func TestFollowedAndHiddenCreatorsAreKept(t *testing.T) {
	calls := 0
	previousFetch := fetchFollowingHide
	t.Cleanup(func() {
		fetchFollowingHide = previousFetch
		clearFollowedAndHidden()
	})
	fetchFollowingHide = func(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		calls++
		return []models.MediuxCreatorInfo{{Username: "creator", Follow: true}}, logging.LogErrorInfo{}
	}
	ctx := context.Background()

	for range 3 {
		if creators, Err := GetFollowedAndHiddenCreators(ctx); Err.Message != "" || len(creators) != 1 {
			t.Fatalf("creators = %+v, %s", creators, Err.Message)
		}
	}
	if calls != 1 {
		t.Errorf("MediUX was asked %d times, want once", calls)
	}

	// Signing in or out gets the list again
	clearFollowedAndHidden()
	_, _ = GetFollowedAndHiddenCreators(ctx)
	if calls != 2 {
		t.Errorf("after signing in MediUX was asked %d times, want twice", calls)
	}

	// An old list is got again
	followHideFetched = time.Now().Add(-followHideMaxAge - time.Second)
	_, _ = GetFollowedAndHiddenCreators(ctx)
	if calls != 3 {
		t.Errorf("after the list got old MediUX was asked %d times, want 3", calls)
	}
}
