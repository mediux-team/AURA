package mediaserver

import (
	"aura/logging"
	"aura/models"
	"context"
	"testing"
)

func TestRefreshMetadataTask(t *testing.T) {
	previousRefresh, previousCached := refreshMetadata, cachedMediaItem
	t.Cleanup(func() { refreshMetadata, cachedMediaItem = previousRefresh, previousCached })
	cachedMediaItem = func(ratingKey string) (*models.MediaItem, bool) {
		if ratingKey != "show" {
			return nil, false
		}
		return &models.MediaItem{Title: "Game of Thrones", RatingKey: "show"}, true
	}
	refreshed := []string{}
	refreshMetadata = func(ctx context.Context, item *models.MediaItem, key string, updateImage bool) logging.LogErrorInfo {
		refreshed = append(refreshed, key)
		if key == "s2" {
			return logging.LogErrorInfo{Message: "Plex is down"}
		}
		return logging.LogErrorInfo{}
	}

	started, err := StartRefreshMetadata("show", []RefreshTarget{
		{RatingKey: "show", Label: "Game of Thrones"}, {RatingKey: "s2", Label: "Season 2"}, {Label: "Season 3"},
	})
	if err != nil {
		t.Fatal(err)
	}
	task := waitForTask(t, started.ID)
	results, _ := task.Result.([]ItemTaskResult)
	if len(refreshed) != 2 || len(results) != 3 || task.Done != 3 || task.Failed != 1 {
		t.Fatalf("refreshed = %v, task = %+v", refreshed, task)
	}
	if results[0].Status != "completed" || results[1].Status != "failed" || results[1].Message != "Plex is down" || results[2].Status != "skipped" {
		t.Errorf("results = %+v", results)
	}
	if _, err := StartRefreshMetadata("missing", []RefreshTarget{{RatingKey: "x"}}); err == nil {
		t.Error("an item that isn't cached should be refused")
	}
}

func TestApplyImagesTask(t *testing.T) {
	previous := applyItemImage
	t.Cleanup(func() { applyItemImage = previous })
	applied := []string{}
	applyItemImage = func(ctx context.Context, item *models.MediaItem, image models.ImageFile) logging.LogErrorInfo {
		applied = append(applied, image.ID)
		return logging.LogErrorInfo{}
	}

	item := models.MediaItem{Title: "Fight Club", RatingKey: "fc", LibraryTitle: "Movies"}
	started, err := StartApplyImages(item, []models.ImageFile{{ID: "p", Type: "poster"}, {ID: "b", Type: "backdrop"}})
	if err != nil {
		t.Fatal(err)
	}
	task := waitForTask(t, started.ID)
	if len(applied) != 2 || task.Done != 2 || task.Failed != 0 || task.Error != "" {
		t.Errorf("applied = %v, task = %+v", applied, task)
	}
	if _, err := StartApplyImages(item, []models.ImageFile{{ID: "p"}}); err == nil {
		t.Error("an image without a type should be refused")
	}
	if _, err := StartApplyImages(models.MediaItem{}, []models.ImageFile{{ID: "p", Type: "poster"}}); err == nil {
		t.Error("an item without a rating key should be refused")
	}
}
