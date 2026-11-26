package creator

import (
	"aura/cache"
	"aura/mediux"
	"aura/models"
	"context"
	"slices"
	"sync"
)

// How many TMDB collections are asked for at once
const collectionLookupsAtOnce = 4

// Replaced in tests
var collectionInfo = mediux.CollectionInfo

// withCollections gives the collection sets with their own images the media server collection the images apply to,
// or the one aura can create when the library doesn't have it
func withCollections(ctx context.Context, sets []models.SetRef, lib library) {
	slots := make(chan struct{}, collectionLookupsAtOnce)
	var wg sync.WaitGroup
	for i := range sets {
		set := &sets[i]
		if set.Type != "collection" || set.CollectionID == "" || !hasCollectionImages(*set) {
			continue
		}
		// The set's first movie in the library
		movieID := ""
		for _, id := range set.ItemIDs {
			if _, ok := lib.movies[id]; ok {
				movieID = id
				break
			}
		}
		if movieID == "" {
			continue
		}
		if match, found := cache.CollectionsStore.FindCollectionForMovie(set.CollectionID, lib.title, movieID, set.ItemIDs); found {
			set.Collection = &match
			continue
		}

		// The TMDB collection can have movies the set doesn't
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			title, movieIDs, Err := collectionInfo(ctx, set.CollectionID)
			if Err.Message != "" || title == "" {
				return
			}
			if match, found := cache.CollectionsStore.FindCollectionForMovie(set.CollectionID, lib.title, movieID, movieIDs); found {
				set.Collection = &match
				return
			}
			movies := []models.NewCollectionMovie{}
			for _, id := range movieIDs {
				if item, ok := lib.movies[id]; ok && item.RatingKey != "" {
					movies = append(movies, models.NewCollectionMovie{TMDB_ID: id, RatingKey: item.RatingKey, Title: item.Title, Year: item.Year})
				}
			}
			if len(movies) > 0 {
				set.NewCollection = &models.NewCollection{TMDB_ID: set.CollectionID, Title: title, LibraryTitle: lib.title, Movies: movies}
			}
		}()
	}
	wg.Wait()
}

// hasCollectionImages is whether the set has the collection's own poster or backdrop
func hasCollectionImages(set models.SetRef) bool {
	return slices.ContainsFunc(set.Images, func(image models.ImageFile) bool {
		return image.Type == "collection_poster" || image.Type == "collection_backdrop"
	})
}
