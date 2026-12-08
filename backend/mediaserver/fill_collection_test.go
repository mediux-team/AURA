package mediaserver

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestFillCollectionForMovie(t *testing.T) {
	previousCollection, previousAdd, previousMembers := movieCollection, addToMovieCollection, loadCollectionMembers
	t.Cleanup(func() {
		movieCollection, addToMovieCollection, loadCollectionMembers = previousCollection, previousAdd, previousMembers
	})
	t.Cleanup(cache.LibraryStore.ClearAllSections)
	t.Cleanup(cache.CollectionsStore.ClearAllCollections)

	movieCollection = func(ctx context.Context, movieTMDBID string) (string, []string, logging.LogErrorInfo) {
		return "422834", []string{"102899", "363088", "640146"}, logging.LogErrorInfo{}
	}
	// The Ant-Man Collection has the other two movies, the box set has them all and many others
	members := map[string][]string{"ant-man": {"363088", "640146"}, "mcu": {"102899", "363088", "640146", "1726", "10138", "1724", "10195"}}
	loadCollectionMembers = func(ctx context.Context, collection *models.CollectionItem) logging.LogErrorInfo {
		collection.MediaItems = nil
		for _, id := range members[collection.RatingKey] {
			collection.MediaItems = append(collection.MediaItems, models.MediaItem{TMDB_ID: id})
		}
		return logging.LogErrorInfo{}
	}
	var added []models.MediaItem
	addToMovieCollection = func(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) logging.LogErrorInfo {
		added = items
		return logging.LogErrorInfo{}
	}
	section := &models.LibrarySection{MediaItems: []models.MediaItem{
		{TMDB_ID: "102899", LibraryTitle: "Movies", RatingKey: "r1"},
		{TMDB_ID: "363088", LibraryTitle: "Movies", RatingKey: "r2"},
		{TMDB_ID: "640146", LibraryTitle: "Movies", RatingKey: "r3"},
	}}
	section.ID, section.Title, section.Type = "2", "Movies", "movie"
	cache.LibraryStore.UpdateSection(section)
	ctx := context.Background()

	n, Err := FillCollectionForMovie(ctx, "102899", models.CollectionItem{RatingKey: "ant-man", Title: "Ant-Man Collection", LibraryTitle: "Movies"})
	if Err.Message != "" || n != 1 || len(added) != 1 || added[0].TMDB_ID != "102899" {
		t.Errorf("got %d, %v, added %+v, want Ant-Man added", n, Err.Message, added)
	}

	// The box set is left as it is
	members["mcu"] = members["mcu"][1:]
	added = nil
	if n, _ := FillCollectionForMovie(ctx, "102899", models.CollectionItem{RatingKey: "mcu", Title: "MCU Collection", LibraryTitle: "Movies"}); n != 0 || added != nil {
		t.Errorf("box set: added %d, %+v, want none", n, added)
	}
}
