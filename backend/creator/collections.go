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
// the others they can apply to, and the one aura can create when the library doesn't have a match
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
		set.CollectionOptions = cache.CollectionsStore.CollectionsForMovie(set.CollectionID, "", lib.title, movieID, set.ItemIDs)
		set.CollectionMissingMovies = missingMovies(*set, lib, set.ItemIDs)
		if match, found := cache.CollectionsStore.FindCollectionForMovie(set.CollectionID, "", lib.title, movieID, set.ItemIDs); found {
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
			set.CollectionOptions = cache.CollectionsStore.CollectionsForMovie(set.CollectionID, title, lib.title, movieID, movieIDs)
			set.CollectionMissingMovies = missingMovies(*set, lib, movieIDs)
			if match, found := cache.CollectionsStore.FindCollectionForMovie(set.CollectionID, title, lib.title, movieID, movieIDs); found {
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
	mediux.PickSavedCollections(ctx, sets)
}

// missingMovies are the library's movies each of the set's collections in the library doesn't have, by rating key
func missingMovies(set models.SetRef, lib library, movieIDs []string) map[string][]models.NewCollectionMovie {
	missing := map[string][]models.NewCollectionMovie{}
	for _, option := range set.CollectionOptions {
		if option.LibraryTitle != lib.title {
			continue
		}
		for _, id := range cache.CollectionsStore.MissingMovies(option.RatingKey, set.CollectionID, movieIDs) {
			if item, ok := lib.movies[id]; ok && item.RatingKey != "" {
				missing[option.RatingKey] = append(missing[option.RatingKey], models.NewCollectionMovie{TMDB_ID: id, RatingKey: item.RatingKey, Title: item.Title, Year: item.Year})
			}
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return missing
}

// hasCollectionImages is whether the set has the collection's own poster or backdrop
func hasCollectionImages(set models.SetRef) bool {
	return slices.ContainsFunc(set.Images, func(image models.ImageFile) bool {
		return image.Type == "collection_poster" || image.Type == "collection_backdrop"
	})
}
