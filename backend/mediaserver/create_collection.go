package mediaserver

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
)

// Replaced in tests
var (
	movieCollection       = mediux.MovieCollection
	collectionOverview    = mediux.CollectionOverview
	createMovieCollection = CreateMovieCollection
	addToMovieCollection  = AddToMovieCollection
	loadCollectionMembers = MovieCollectionMembers
	getCreatedCollection  = database.GetCreatedCollection
)

// MovieCollectionMembers loads a collection's movies from the main media server into collection.MediaItems
func MovieCollectionMembers(ctx context.Context, collection *models.CollectionItem) logging.LogErrorInfo {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.GetMovieCollectionChildrenItems(ctx, collection)
}

// createCollectionMu makes sure two downloads at once don't create the same collection twice
var createCollectionMu sync.Mutex

// CreateCollectionForMovie creates a collection on the main media server for the TMDB collection a movie is in,
// with the library's movies from it. When the library already has a collection with the movie, for the TMDB
// collection or with the same title, that one is returned and none is created.
func CreateCollectionForMovie(ctx context.Context, movieTMDBID, libraryTitle, title string) (collection models.CollectionItem, created bool, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Creating the Collection '%s' in '%s'", title, libraryTitle), logging.LevelInfo)
	defer logAction.Complete()

	createCollectionMu.Lock()
	defer createCollectionMu.Unlock()

	collectionID, movieIDs, Err := movieCollection(ctx, movieTMDBID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, false, *logAction.Error
	}
	if collectionID == "" {
		logAction.SetError("The movie isn't in a TMDB collection", "Only a movie in a collection on TMDB can have one created", nil)
		return collection, false, *logAction.Error
	}

	// The collection aura created before is asked for on the media server, as an empty one isn't always in aura's
	// collections. When it's there it's used, with the library's movies it's missing added.
	serverID := config.Current.MediaServer.ID
	if ours, isOurs, _ := getCreatedCollection(ctx, serverID, libraryTitle, collectionID); isOurs {
		existing := models.CollectionItem{RatingKey: ours.RatingKey, Index: ours.RatingKey, Title: ours.Title, LibraryTitle: libraryTitle, TMDB_ID: collectionID}
		if cached, found := cache.CollectionsStore.GetCollectionByRatingKey(ours.RatingKey); found {
			existing.Index = cached.Index
		}
		if loadErr := mayBeDeleted(ctx, ours.Title, func(ctx context.Context) logging.LogErrorInfo {
			return loadCollectionMembers(ctx, &existing)
		}); loadErr.Message == "" {
			logAction.AppendResult("existing", existing.Title)
			if added := addMissingMovies(ctx, &existing, libraryMovies(libraryTitle, movieIDs)); added > 0 {
				logAction.AppendResult("added_missing_movies", added)
			}
			stored := existing
			cache.CollectionsStore.UpsertCollection(&stored)
			existing.MediaItems = nil
			return existing, false, logging.LogErrorInfo{}
		} else if !isNotFound(loadErr) {
			// It may be there but couldn't be reached, so none is created
			logAction.SetError("Couldn't check the collection aura created before", loadErr.Message, nil)
			return collection, false, *logAction.Error
		}
		// Deleted on the media server, so it's forgotten and a new one is created
		_ = forgetCreatedCollection(ctx, serverID, ours.RatingKey)
		cache.CollectionsStore.RemoveCollection(ours.RatingKey)
		logAction.AppendResult("forgot", ours.Title)
	}

	// A collection you have is used as it is
	if existing, found := existingCollection(collectionID, libraryTitle, movieTMDBID, movieIDs, title); found {
		logAction.AppendResult("existing", existing.Title)
		return existing, false, logging.LogErrorInfo{}
	}

	section, found := cache.LibraryStore.GetSectionByTitle(libraryTitle)
	if !found {
		logAction.SetError(fmt.Sprintf("Library '%s' isn't in aura's libraries", libraryTitle), "Refresh the libraries on the Media Items page", nil)
		return collection, false, *logAction.Error
	}
	items := libraryMovies(libraryTitle, movieIDs)
	if len(items) == 0 {
		logAction.SetError(fmt.Sprintf("'%s' has none of the collection's movies", libraryTitle), "", nil)
		return collection, false, *logAction.Error
	}
	if strings.TrimSpace(title) == "" {
		logAction.SetError("The collection needs a title", "", nil)
		return collection, false, *logAction.Error
	}

	// The TMDB collection's overview is its description, it's created without one when MediUX can't say
	overview, overviewErr := collectionOverview(ctx, collectionID)
	if overviewErr.Message != "" {
		logAction.AppendWarning("overview", overviewErr.Message)
	}

	library := models.LibrarySection{LibrarySectionBase: section.LibrarySectionBase}
	collection, Err = createMovieCollection(ctx, library, strings.TrimSpace(title), collectionID, overview, items)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, false, *logAction.Error
	}

	// Kept so new movies from the TMDB collection are added to it
	if saveErr := database.SaveCreatedCollection(ctx, database.CreatedCollection{
		ServerID: config.Current.MediaServer.ID, LibraryTitle: libraryTitle, TMDB_ID: collectionID,
		RatingKey: collection.RatingKey, Title: collection.Title,
	}); saveErr.Message != "" {
		logAction.AppendWarning("save_created_collection", saveErr.Message)
	}
	logAction.AppendResult("created", map[string]any{"rating_key": collection.RatingKey, "movies": len(items)})
	return collection, true, logging.LogErrorInfo{}
}

// mayBeDeleted checks a collection aura created, in a step where its failures are warnings. It may have been deleted on
// the media server, and that isn't an error.
func mayBeDeleted(ctx context.Context, title string, check func(ctx context.Context) logging.LogErrorInfo) logging.LogErrorInfo {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Checking the Collection '%s'", title), logging.LevelDebug)
	defer logAction.Complete()
	logAction.FailuresAsWarnings()
	Err := check(ctx)
	if isNotFound(Err) {
		logAction.SetOutcome("deleted on the media server")
	}
	return Err
}

// isNotFound is whether the media server said the thing asked for isn't there
func isNotFound(Err logging.LogErrorInfo) bool {
	statusCode, _ := Err.Detail["status_code"].(int)
	return statusCode == http.StatusNotFound
}

// addMissingMovies adds the movies a collection doesn't have yet, its movies are the ones the media server has now
func addMissingMovies(ctx context.Context, collection *models.CollectionItem, movies []models.MediaItem) (added int) {
	missing := []models.MediaItem{}
	for _, movie := range movies {
		if !slices.ContainsFunc(collection.MediaItems, func(m models.MediaItem) bool { return m.TMDB_ID == movie.TMDB_ID }) {
			missing = append(missing, movie)
		}
	}
	if len(missing) == 0 {
		return 0
	}
	collection.ChildCount = len(collection.MediaItems)
	if Err := addToMovieCollection(ctx, *collection, missing); Err.Message != "" {
		return 0
	}
	collection.MediaItems = append(slices.Clone(collection.MediaItems), missing...)
	collection.ChildCount = len(collection.MediaItems)
	return len(missing)
}

// existingCollection is a collection the library already has for the movie, its TMDB collection or with the same title
func existingCollection(collectionID, libraryTitle, movieTMDBID string, movieIDs []string, title string) (models.CollectionItem, bool) {
	if match, found := cache.CollectionsStore.FindCollectionForMovie(collectionID, title, libraryTitle, movieTMDBID, movieIDs); found {
		return match, true
	}
	for _, collection := range cache.CollectionsStore.GetAllCollections() {
		if collection.LibraryTitle == libraryTitle && strings.EqualFold(strings.TrimSpace(collection.Title), strings.TrimSpace(title)) {
			collection.MediaItems = nil
			return collection, true
		}
	}
	return models.CollectionItem{}, false
}

// libraryMovies are the movies of the library with these TMDB IDs
func libraryMovies(libraryTitle string, movieIDs []string) []models.MediaItem {
	items := []models.MediaItem{}
	for _, movieID := range movieIDs {
		if item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBID(libraryTitle, movieID); found && item.RatingKey != "" {
			items = append(items, *item)
		}
	}
	return items
}
