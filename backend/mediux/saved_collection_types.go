package mediux

import (
	"aura/database"
	"aura/models"
	"context"
)

// markSavedCollectionTypes gives the collection sets their saved collection images, for the Saved badge
func markSavedCollectionTypes(ctx context.Context, sets []models.SetRef) {
	if !hasCollectionSet(sets) {
		return
	}
	types, Err := database.SavedCollectionImageTypes(ctx)
	if Err.Message != "" {
		return
	}
	for i := range sets {
		if sets[i].Type == "collection" {
			sets[i].SavedCollectionTypes = types[sets[i].ID]
		}
	}
}

func hasCollectionSet(sets []models.SetRef) bool {
	for _, set := range sets {
		if set.Type == "collection" {
			return true
		}
	}
	return false
}
