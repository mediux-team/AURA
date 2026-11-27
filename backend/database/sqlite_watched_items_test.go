package database

import (
	"slices"
	"testing"
)

func TestWatchedItems(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	ctx := testContext()

	if watching, Err := IsItemWatched(ctx, "1399", "Series", ""); Err.Message != "" || watching {
		t.Fatalf("watching = %v, %s, want not", watching, Err.Message)
	}
	if Err := WatchItem(ctx, WatchedItem{TMDB_ID: "1399", LibraryTitle: "Series", KnownSets: []string{"1", "2"}}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if watching, _ := IsItemWatched(ctx, "1399", "Series", ""); !watching {
		t.Error("want watching")
	}
	// Another library is another item
	if watching, _ := IsItemWatched(ctx, "1399", "4K Series", ""); watching {
		t.Error("want another library not watched")
	}

	if Err := SetWatchedItemKnownSets(ctx, "1399", "Series", "", []string{"1", "2", "3"}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	list, Err := ListWatchedItems(ctx)
	if Err.Message != "" || len(list) != 1 || !slices.Equal(list[0].KnownSets, []string{"1", "2", "3"}) || list[0].CreatedAt.IsZero() {
		t.Fatalf("list = %+v %q", list, Err.Message)
	}

	if Err := StopWatchingItem(ctx, "1399", "Series", ""); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if list, _ := ListWatchedItems(ctx); len(list) != 0 {
		t.Errorf("list = %+v, want none", list)
	}
}
