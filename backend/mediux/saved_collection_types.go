package mediux

import (
	"aura/database"
	"aura/models"
	"context"
	"slices"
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

// PickSavedCollections gives the collection sets the media server collection their images were saved to, when it's still
// one they can apply to. The set's own saved images come first, then the ones saved for its TMDB collection.
func PickSavedCollections(ctx context.Context, sets []models.SetRef) {
	if !slices.ContainsFunc(sets, func(set models.SetRef) bool { return len(set.CollectionOptions) > 0 }) {
		return
	}
	saved, Err := database.ListSavedCollections(ctx)
	if Err.Message != "" {
		return
	}
	pickSavedCollections(sets, saved)
}

func pickSavedCollections(sets []models.SetRef, saved []database.SavedCollection) {
	for i := range sets {
		set := &sets[i]
		if len(set.CollectionOptions) == 0 {
			continue
		}
		for _, sameSet := range []bool{true, false} {
			if pickSavedCollection(set, saved, sameSet) {
				break
			}
		}
	}
}

func pickSavedCollection(set *models.SetRef, saved []database.SavedCollection, sameSet bool) bool {
	for _, c := range saved {
		if c.ServerRatingKey == "" || (sameSet && c.SetID != set.ID) || (!sameSet && (set.CollectionID == "" || c.CollectionTMDB_ID != set.CollectionID)) {
			continue
		}
		for _, option := range set.CollectionOptions {
			if option.RatingKey == c.ServerRatingKey {
				picked := option
				set.Collection = &picked
				return true
			}
		}
	}
	return false
}
