package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"maps"
	"sync"
)

// GetMovieAndCollectionSets gets a movie's own sets and its collection's sets at the same time.
// items has the movies of both, with the collection's entry for the movie when both have it.
func GetMovieAndCollectionSets(ctx context.Context, tmdbID, itemLibraryTitle, edition string) (movieSets []models.SetRef, movieErr logging.LogErrorInfo, collectionSets []models.SetRef, collectionErr logging.LogErrorInfo, items map[string]models.IncludedItem) {
	movieItems := map[string]models.IncludedItem{}
	collectionItems := map[string]models.IncludedItem{}

	var wait sync.WaitGroup
	wait.Go(func() {
		movieSets, movieErr = GetMovieItemSets(ctx, tmdbID, itemLibraryTitle, edition, &movieItems)
	})
	wait.Go(func() {
		collectionSets, collectionErr = GetMovieItemCollectionSets(ctx, tmdbID, itemLibraryTitle, edition, &collectionItems)
	})
	wait.Wait()

	items = movieItems
	maps.Copy(items, collectionItems)
	return movieSets, movieErr, collectionSets, collectionErr, items
}
