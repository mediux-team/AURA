package downloadqueue

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestSaveCollectionImage(t *testing.T) {
	saved := []database.SavedCollection{}
	saveCollection = func(_ context.Context, c database.SavedCollection) logging.LogErrorInfo {
		saved = append(saved, c)
		return logging.LogErrorInfo{}
	}
	t.Cleanup(func() { saveCollection = database.SaveCollectionImage })

	images := &models.QueuedCollectionImages{
		Collection:   models.CollectionItem{RatingKey: "55", Title: "Dune Collection", LibraryTitle: "Movies"},
		Set:          &models.BaseSetInfo{ID: "9", Title: "Dune Collection Set", Creator: "willtong93"},
		CollectionID: "726871",
	}
	saveCollectionImage(context.Background(), images, models.ImageFile{ID: "img", Type: "collection_poster"})
	want := database.SavedCollection{LibraryTitle: "Movies", CollectionTMDB_ID: "726871", CollectionTitle: "Dune Collection", ImageType: "collection_poster",
		SetID: "9", SetTitle: "Dune Collection Set", SetCreator: "willtong93", ImageID: "img", ServerRatingKey: "55"}
	if len(saved) != 1 || saved[0] != want {
		t.Errorf("saved = %+v, want %+v", saved, want)
	}

	// Without the set, there's nothing to save it as
	images.Set = nil
	saveCollectionImage(context.Background(), images, models.ImageFile{ID: "img", Type: "collection_poster"})
	if len(saved) != 1 {
		t.Errorf("saved %d, want still 1", len(saved))
	}
}
