package collectionsuggest

import (
	"aura/cache"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

// How many MediUX lookups run at once
const lookupsAtOnce = 4

// Replaced in tests
var (
	movieCollection    = mediux.MovieCollection
	collectionInfo     = mediux.CollectionInfo
	collectionSetCount = mediux.CollectionSetCount
	refreshTitleIndex  = mediux.RefreshTitleIndex
	favoriteImages     = autodownload.FavoriteCollectionImages
)

// ScanResult is what a scan found
type ScanResult struct {
	MoviesChecked int `json:"movies_checked"`
	Suggestions   int `json:"suggestions"`
}

// CancelScan stops the running scan. The last scan's suggestions are kept.
func CancelScan() (tasks.Task, bool) {
	task, running := tasks.Running(tasks.KindCollectionSuggestions)
	if !running || !tasks.Cancel(task.ID) {
		return tasks.Task{}, false
	}
	task, _ = tasks.Get(task.ID)
	return task, true
}

// StartScan looks for collections to create as a background task, or returns the scan that's already running.
// The task's result is a ScanResult, the suggestions are got with Get.
func StartScan() tasks.Task {
	if task, running := tasks.Running(tasks.KindCollectionSuggestions); running {
		return task
	}
	return tasks.Start(tasks.KindCollectionSuggestions, "Find collections to create", 0, func(task *tasks.Handle) {
		ctx, ld := logging.CreateLoggingContext(task.Context(), "Find Collections to Create")
		logAction := ld.AddAction("Finding Collections to Create", logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()

		// Titles that haven't changed on MediUX are read from the kept copies
		result, err := scan(mediux.ReuseUnchanged(ctx), task)
		if errors.Is(err, context.Canceled) {
			logAction.AppendResult("cancelled", true)
			logAction.Complete()
			task.Fail(err)
			return
		}
		if err != nil {
			logAction.SetError("Could not find collections to create", err.Error(), nil)
			task.Fail(err)
			return
		}
		logAction.AppendResult("movies_checked", result.MoviesChecked)
		logAction.AppendResult("suggestions", result.Suggestions)
		logAction.Complete()
		task.Finish(result)
	})
}

// libraryMovies are the movies of the main media server's movie libraries, by library then TMDB ID, and every TMDB ID once
func libraryMovies() (byLibrary map[string]map[string]models.MediaItem, movieIDs []string) {
	byLibrary = map[string]map[string]models.MediaItem{}
	seen := map[string]bool{}
	cache.LibraryStore.ForEachMediaItem(func(section models.LibrarySectionBase, item *models.MediaItem) {
		if section.Type != "movie" || item.TMDB_ID == "" || item.RatingKey == "" {
			return
		}
		if byLibrary[section.Title] == nil {
			byLibrary[section.Title] = map[string]models.MediaItem{}
		}
		if _, found := byLibrary[section.Title][item.TMDB_ID]; !found {
			byLibrary[section.Title][item.TMDB_ID] = *item
		}
		if !seen[item.TMDB_ID] {
			seen[item.TMDB_ID] = true
			movieIDs = append(movieIDs, item.TMDB_ID)
		}
	})
	return byLibrary, movieIDs
}

func scan(ctx context.Context, task *tasks.Handle) (ScanResult, error) {
	if Err := refreshTitleIndex(ctx); Err.Message != "" {
		logging.Event(ctx, logging.LevelWarn, "Couldn't refresh the MediUX title index, every collection's sets are looked up", map[string]any{"error": Err.Message})
	}
	byLibrary, movieIDs := libraryMovies()
	if len(movieIDs) == 0 {
		return ScanResult{}, errors.New("the media server has no movies, refresh the libraries on the Media Items page")
	}

	// The TMDB collection each movie is in. A collection's other movies don't need looking up.
	task.Step("Checking movies", 0, len(movieIDs))
	var mu sync.Mutex
	inCollection := map[string]bool{}
	collections := map[string][]string{}
	var done, failed atomic.Int64
	var firstErr logging.LogErrorInfo
	next := make(chan string)
	var wg sync.WaitGroup
	for range lookupsAtOnce {
		wg.Go(func() {
			for movieID := range next {
				mu.Lock()
				known := inCollection[movieID]
				mu.Unlock()
				if !known && ctx.Err() == nil {
					collectionID, ids, Err := movieCollection(ctx, movieID)
					mu.Lock()
					if Err.Message != "" {
						failed.Add(1)
						if firstErr.Message == "" {
							firstErr = Err
						}
					} else if collectionID != "" {
						collections[collectionID] = ids
						for _, id := range ids {
							inCollection[id] = true
						}
					}
					mu.Unlock()
				}
				task.Progress(int(done.Add(1)), "")
			}
		})
	}
	for _, movieID := range movieIDs {
		if ctx.Err() != nil {
			break
		}
		next <- movieID
	}
	close(next)
	wg.Wait()
	if ctx.Err() != nil {
		return ScanResult{}, ctx.Err()
	}
	if failed.Load() == int64(len(movieIDs)) {
		return ScanResult{}, fmt.Errorf("couldn't look up any movie on MediUX: %s", firstErr.Message)
	}
	if failed.Load() > 0 {
		logging.Event(ctx, logging.LevelDebug, "Some movies couldn't be looked up on MediUX", map[string]any{"movies": failed.Load(), "first_error": firstErr.Message})
	}

	// The collections with enough of a library's movies, and sets on MediUX
	type candidate struct {
		collectionID string
		movieIDs     []string
	}
	candidates := []candidate{}
	for collectionID, ids := range collections {
		for _, movies := range byLibrary {
			if countIn(movies, ids) >= MinMovies {
				candidates = append(candidates, candidate{collectionID, ids})
				break
			}
		}
	}
	task.Step("Checking collections", 0, len(candidates))
	suggestions := []Suggestion{}
	for i, c := range candidates {
		if ctx.Err() != nil {
			return ScanResult{}, ctx.Err()
		}
		task.Progress(i, "")
		sets, Err := collectionSetCount(ctx, c.collectionID)
		if Err.Message != "" || sets == 0 {
			continue
		}
		title, _, Err := collectionInfo(ctx, c.collectionID)
		if Err.Message != "" || title == "" {
			continue
		}
		task.Progress(i, title)
		for libraryTitle, movies := range byLibrary {
			s := Suggestion{TMDB_ID: c.collectionID, Title: title, LibraryTitle: libraryTitle, MovieCount: len(c.movieIDs), SetCount: sets, movieIDs: c.movieIDs}
			for _, id := range c.movieIDs {
				if item, found := movies[id]; found {
					s.Movies = append(s.Movies, models.NewCollectionMovie{TMDB_ID: id, RatingKey: item.RatingKey, Title: item.Title, Year: item.Year})
				}
			}
			if len(s.Movies) >= MinMovies && stillMissing(s) {
				s.Images, s.Poster = imagesFor(ctx, s)
				suggestions = append(suggestions, s)
			}
		}
	}
	task.Progress(len(candidates), "")

	keep(suggestions, len(movieIDs))
	return ScanResult{MoviesChecked: len(movieIDs), Suggestions: len(suggestions)}, nil
}

// imagesFor are the collection images your favorite creators have for the suggestion, and the poster from them
func imagesFor(ctx context.Context, s Suggestion) (images []FavoriteImages, poster *models.ImageFile) {
	picks, Err := favoriteImages(ctx, s.TMDB_ID, s.LibraryTitle)
	if Err.Message != "" {
		return nil, nil
	}
	for _, pick := range picks {
		f := FavoriteImages{Creator: pick.Set.Creator, SetID: pick.Set.ID, SetTitle: pick.Set.Title}
		for _, image := range pick.Images {
			f.Types = append(f.Types, image.Type)
			if image.Type == "collection_poster" {
				poster = &image
			}
		}
		images = append(images, f)
	}
	return images, poster
}

// countIn is how many of the movies are in the library
func countIn(movies map[string]models.MediaItem, movieIDs []string) int {
	n := 0
	for _, id := range movieIDs {
		if _, found := movies[id]; found {
			n++
		}
	}
	return n
}
