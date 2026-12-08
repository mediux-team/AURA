package collectionsuggest

import (
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
)

// Replaced in tests
var (
	createCollection = mediaserver.CreateCollectionForMovie
	queueImages      = autodownload.QueueCollectionImages
)

// Pick is a suggestion to create
type Pick struct {
	TMDB_ID      string `json:"tmdb_id"` // The TMDB collection
	LibraryTitle string `json:"library_title"`
}

// CreateResult is what creating the picked collections did
type CreateResult struct {
	Created  int `json:"created"`  // Collections created
	Existing int `json:"existing"` // Collections the library already had
	Images   int `json:"images"`   // Collections their favorite creator images were queued for
}

// StartCreate creates the picked collections on the main media server as a background task, with the library's movies
// from each. New movies from the collections are added to them as they arrive. With downloadImages, each created
// collection's poster and backdrop from your favorite creators are added to the Download Queue.
// The task's result is a CreateResult.
func StartCreate(picks []Pick, downloadImages bool) (tasks.Task, error) {
	if len(picks) == 0 {
		return tasks.Task{}, errors.New("no collections were picked")
	}
	noun := "collections"
	if len(picks) == 1 {
		noun = "collection"
	}
	return tasks.Start(tasks.KindCreateCollections, fmt.Sprintf("Create %d %s", len(picks), noun), len(picks), func(task *tasks.Handle) {
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Create Collections")
		logAction := ld.AddAction(fmt.Sprintf("Creating %d Collections", len(picks)), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		result := create(ctx, picks, downloadImages, task)
		logAction.AppendResult("created", result.Created)
		logAction.AppendResult("existing", result.Existing)
		logAction.AppendResult("images", result.Images)
		logAction.Complete()
		task.Finish(result)
	}), nil
}

func create(ctx context.Context, picks []Pick, downloadImages bool, task *tasks.Handle) CreateResult {
	result := CreateResult{}
	for i, pick := range picks {
		s, found := find(pick.TMDB_ID, pick.LibraryTitle)
		if !found || len(s.Movies) == 0 {
			task.Progress(i, pick.TMDB_ID)
			task.AddError(fmt.Sprintf("%s (%s) isn't suggested anymore, scan again", pick.TMDB_ID, pick.LibraryTitle))
			continue
		}
		task.Progress(i, s.Title)
		collection, created, Err := createCollection(ctx, s.Movies[0].TMDB_ID, s.LibraryTitle, s.Title)
		if Err.Message != "" {
			task.AddError(fmt.Sprintf("%s: %s", s.Title, Err.Message))
			continue
		}
		if created {
			result.Created++
		} else {
			result.Existing++
		}
		remove(s.TMDB_ID, s.LibraryTitle)
		// Only a collection created now, one the library had keeps its images
		if downloadImages && created && queueFavoriteImages(ctx, collection, s, task) {
			result.Images++
		}
	}
	task.Progress(len(picks), "")
	return result
}

// queueFavoriteImages adds the created collection's poster and backdrop from your favorite creators to the Download Queue
func queueFavoriteImages(ctx context.Context, collection models.CollectionItem, s Suggestion, task *tasks.Handle) bool {
	picks, Err := favoriteImages(ctx, s.TMDB_ID, s.LibraryTitle)
	if Err.Message == "" && len(picks) > 0 {
		var queued int
		queued, Err = queueImages(ctx, collection, s.TMDB_ID, picks, models.SourceFavoriteCreatorsNewCollection)
		if Err.Message == "" {
			return queued > 0
		}
	}
	if Err.Message != "" {
		task.AddError(fmt.Sprintf("%s was created, but its images couldn't be queued: %s", s.Title, Err.Message))
	}
	return false
}
