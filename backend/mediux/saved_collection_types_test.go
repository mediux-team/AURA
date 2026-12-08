package mediux

import (
	"aura/database"
	"aura/models"
	"testing"
)

func TestPickSavedCollections(t *testing.T) {
	boxSet := models.CollectionItem{RatingKey: "1", Title: "Marvel Cinematic Universe"}
	antMan := models.CollectionItem{RatingKey: "2", Title: "Ant-Man Collection"}
	newSet := func(id string) models.SetRef {
		set := models.SetRef{CollectionID: "422834", Collection: &antMan, CollectionOptions: []models.CollectionItem{antMan, boxSet}}
		set.ID = id
		return set
	}
	sets := []models.SetRef{newSet("1"), newSet("2"), newSet("3")}
	sets[2].CollectionID = "86311"
	saved := []database.SavedCollection{
		// Set 1's images went to the box set, set 2 is another set for the same TMDB collection
		{SetID: "1", CollectionTMDB_ID: "422834", ServerRatingKey: "1"},
		// A collection that isn't one of the options
		{SetID: "3", CollectionTMDB_ID: "86311", ServerRatingKey: "9"},
	}
	pickSavedCollections(sets, saved)
	if sets[0].Collection.RatingKey != "1" || sets[1].Collection.RatingKey != "1" {
		t.Errorf("got %q and %q, want the box set the images were saved to", sets[0].Collection.RatingKey, sets[1].Collection.RatingKey)
	}
	if sets[2].Collection.RatingKey != "2" {
		t.Errorf("got %q, want the best match kept", sets[2].Collection.RatingKey)
	}
}
