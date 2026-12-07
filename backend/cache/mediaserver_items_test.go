package cache

import (
	"aura/models"
	"testing"
)

func TestServerLibraryStores(t *testing.T) {
	t.Cleanup(func() { KeepServerLibraryStores(nil) })

	silo := ServerLibraryStore("silo")
	if ServerLibraryStore("silo") != silo {
		t.Error("the same media server should get the same cache")
	}
	if silo == LibraryStore || ServerLibraryStore("jellyfin") == silo {
		t.Error("each media server should have its own cache")
	}

	silo.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies"},
		MediaItems:         []models.MediaItem{{TMDB_ID: "1", Title: "Movie", RatingKey: "movie-tmdb-1"}},
	})
	if silo.GetItemsCount() != 1 || LibraryStore.GetItemsCount() != 0 {
		t.Errorf("items: silo %d, main %d, want 1 and 0", silo.GetItemsCount(), LibraryStore.GetItemsCount())
	}

	// Caches of media servers that are no longer used are removed
	KeepServerLibraryStores([]string{"jellyfin"})
	if ServerLibraryStore("silo").GetItemsCount() != 0 {
		t.Error("the removed media server's cache should be empty when it is used again")
	}
}

func TestRemoveItemsNotSeen(t *testing.T) {
	store := Cache_NewLibraryCache()
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies"},
		MediaItems:         []models.MediaItem{{TMDB_ID: "1"}, {TMDB_ID: "2"}, {TMDB_ID: "2", Edition: "4K"}},
	})
	seen := map[string]bool{MediaItemCacheKey(&models.MediaItem{TMDB_ID: "2", Edition: "4K"}): true}
	if removed := store.RemoveItemsNotSeen("Movies", seen); removed != 2 || store.GetItemsCount() != 1 {
		t.Errorf("removed %d, %d left, want 2 removed and 1 left", removed, store.GetItemsCount())
	}
	if removed := store.RemoveItemsNotSeen("Series", seen); removed != 0 {
		t.Errorf("a library that isn't cached removed %d", removed)
	}
}

func TestSectionSummaries(t *testing.T) {
	store := Cache_NewLibraryCache()
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{ID: "2", Title: "Series", Type: "show", Paths: []string{"/tv"}},
		MediaItems:         []models.MediaItem{{TMDB_ID: "1"}},
	})
	store.UpdateSection(&models.LibrarySection{LibrarySectionBase: models.LibrarySectionBase{ID: "1", Title: "Movies", Type: "movie"}})

	summaries := store.SectionSummaries()
	if len(summaries) != 2 || summaries[0].Title != "Movies" || summaries[1].Type != "show" || summaries[1].Paths != nil {
		t.Errorf("summaries = %+v, want Movies then Series, without paths", summaries)
	}
}

func TestMediaItemEditions(t *testing.T) {
	store := Cache_NewLibraryCache()
	store.UpdateSection(&models.LibrarySection{
		LibrarySectionBase: models.LibrarySectionBase{Title: "Movies"},
		MediaItems:         []models.MediaItem{{TMDB_ID: "1"}, {TMDB_ID: "1", Edition: "Directors Cut"}, {TMDB_ID: "2"}},
	})
	if editions := store.GetMediaItemEditionsFromSection("Movies", "1"); len(editions) != 2 {
		t.Fatalf("editions = %d, want 2", len(editions))
	}

	store.RemoveMediaItem("Movies", "1", "")
	editions := store.GetMediaItemEditionsFromSection("Movies", "1")
	if len(editions) != 1 || editions[0].Edition != "Directors Cut" || store.GetItemsCount() != 2 {
		t.Errorf("editions = %+v with %d items, want only the Directors Cut left", editions, store.GetItemsCount())
	}
	if editions := store.GetMediaItemEditionsFromSection("Series", "1"); len(editions) != 0 {
		t.Errorf("a library that isn't cached has %d editions", len(editions))
	}
}
