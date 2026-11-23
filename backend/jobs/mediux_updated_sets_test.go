package jobs

import (
	"aura/logging"
	"aura/mediux"
	"context"
	"maps"
	"slices"
	"testing"
	"time"
)

func TestCheckUpdatedSets(t *testing.T) {
	previousGet, previousCheck := getChangedSets, checkItemsWithSets
	t.Cleanup(func() {
		getChangedSets, checkItemsWithSets = previousGet, previousCheck
		updatedSets.lastCheck = time.Time{}
		updatedSets.checked = map[string]time.Time{}
	})
	updatedSets.lastCheck = time.Time{}
	updatedSets.checked = map[string]time.Time{}

	start := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	var feed []mediux.ChangedSet
	var askedSince time.Time
	getChangedSets = func(ctx context.Context, since time.Time) ([]mediux.ChangedSet, bool, logging.LogErrorInfo) {
		askedSince = since
		return feed, false, logging.LogErrorInfo{}
	}
	var checked [][]string
	checkItemsWithSets = func(ctx context.Context, setIDs map[string]bool) (int, logging.LogErrorInfo) {
		ids := slices.Sorted(maps.Keys(setIDs))
		checked = append(checked, ids)
		return len(ids), logging.LogErrorInfo{}
	}

	// The first check looks at the last day
	feed = []mediux.ChangedSet{
		{ID: "1", UpdatedAt: start.Add(-10 * time.Minute)},
		{ID: "2", UpdatedAt: start.Add(-5 * time.Hour)},
	}
	if _, Err := checkUpdatedSets(context.Background(), start); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if !askedSince.Equal(start.Add(-24 * time.Hour)) {
		t.Errorf("first check since = %v, want a day before", askedSince)
	}

	// The next check looks back to an hour before the last one, and skips sets already checked
	next := start.Add(time.Hour)
	feed = []mediux.ChangedSet{
		{ID: "3", UpdatedAt: next.Add(-time.Minute)},
		{ID: "1", UpdatedAt: start.Add(-10 * time.Minute)},
	}
	if _, Err := checkUpdatedSets(context.Background(), next); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if !askedSince.Equal(start.Add(-time.Hour)) {
		t.Errorf("next check since = %v, want an hour before the last check", askedSince)
	}

	// A set updated again is checked again
	last := next.Add(time.Hour)
	feed = []mediux.ChangedSet{{ID: "3", UpdatedAt: last.Add(-time.Minute)}}
	if _, Err := checkUpdatedSets(context.Background(), last); Err.Message != "" {
		t.Fatal(Err.Message)
	}

	want := [][]string{{"1", "2"}, {"3"}, {"3"}}
	if !slices.EqualFunc(checked, want, slices.Equal[[]string]) {
		t.Errorf("checked = %v, want %v", checked, want)
	}
}

func TestCheckUpdatedSetsKeepsTheLastCheckOnAnError(t *testing.T) {
	previousGet := getChangedSets
	t.Cleanup(func() {
		getChangedSets = previousGet
		updatedSets.lastCheck = time.Time{}
	})
	last := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	updatedSets.lastCheck = last
	getChangedSets = func(ctx context.Context, since time.Time) ([]mediux.ChangedSet, bool, logging.LogErrorInfo) {
		return nil, false, logging.LogErrorInfo{Message: "MediUX is down"}
	}
	if _, Err := checkUpdatedSets(context.Background(), last.Add(time.Hour)); Err.Message == "" {
		t.Fatal("checkUpdatedSets() error = none, want MediUX is down")
	}
	if !updatedSets.lastCheck.Equal(last) {
		t.Errorf("lastCheck = %v, want %v", updatedSets.lastCheck, last)
	}
}
