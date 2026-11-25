package cache

import (
	"aura/models"
	"testing"
)

func movieSection(items ...models.MediaItem) *models.LibrarySection {
	section := &models.LibrarySection{MediaItems: items}
	section.Title = "Movies"
	return section
}

func TestRenamedRatingKey(t *testing.T) {
	c := Cache_NewLibraryCache()
	c.UpdateSection(movieSection(models.MediaItem{Title: "The Mongoose", TMDB_ID: "1294189", LibraryTitle: "Movies", RatingKey: "movie-imdb-tt13611778"}))

	// Silo changed the item's key
	c.UpdateMediaItem("Movies", &models.MediaItem{Title: "The Mongoose", TMDB_ID: "1294189", LibraryTitle: "Movies", RatingKey: "movie-tmdb-1294189"})

	for _, key := range []string{"movie-imdb-tt13611778", "movie-tmdb-1294189"} {
		if item, found := c.GetMediaItemFromSectionByRatingKey("Movies", key); !found || item.RatingKey != "movie-tmdb-1294189" {
			t.Errorf("section lookup of %s: found %v, key %q", key, found, item.RatingKey)
		}
		if item, found := c.GetMediaItemByRatingKey(key); !found || item.RatingKey != "movie-tmdb-1294189" {
			t.Errorf("lookup of %s: found %v, key %q", key, found, item.RatingKey)
		}
	}

	// A library refresh that changes it again still finds it by the first key
	c.UpdateSection(movieSection(models.MediaItem{Title: "The Mongoose", TMDB_ID: "1294189", LibraryTitle: "Movies", RatingKey: "movie-tmdb-1294189-b"}))
	if item, found := c.GetMediaItemByRatingKey("movie-imdb-tt13611778"); !found || item.RatingKey != "movie-tmdb-1294189-b" {
		t.Errorf("after a second change: found %v, key %q", found, item.RatingKey)
	}
}
