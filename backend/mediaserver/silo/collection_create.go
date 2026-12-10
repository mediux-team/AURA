package silo

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
)

// CreateMovieCollection creates a manual collection in a library and adds the movies to it
func (s *Silo) CreateMovieCollection(ctx context.Context, library models.LibrarySection, title string, tmdbID string, overview string, items []models.MediaItem) (collection models.CollectionItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Silo: Creating Collection '%s' in '%s' with %d Movies", title, library.Title, len(items)), logging.LevelInfo)
	defer logAction.Complete()

	if len(items) == 0 {
		logAction.SetError("A collection needs at least one movie", "Choose a set with a movie in this library", nil)
		return collection, *logAction.Error
	}
	libraryID := library.ID
	if libraryID == "" {
		if libraryID, Err = s.libraryID(ctx, library.Title); Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return collection, *logAction.Error
		}
	}

	u, err := apiURL(s.Config.URL, "admin", "collections")
	if err != nil {
		logAction.SetError(logging.Error_BaseUrlParsing(err))
		return collection, *logAction.Error
	}
	create := map[string]string{"title": title, "library_id": libraryID, "collection_type": "manual"}
	if overview != "" {
		create["description"] = overview
	}
	body, _ := json.Marshal(create)
	_, respBody, Err := makeRequestWithHeaders(ctx, s.Config, u.String(), "POST", body, map[string]string{"Content-Type": "application/json"})
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	var created SiloCollection
	if Err = httpx.DecodeResponseToJSON(ctx, respBody, &created, "Silo Create Collection Response"); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	if created.ID == "" {
		logAction.SetError("Silo didn't return the new collection", "Check the collection in Silo", nil)
		return collection, *logAction.Error
	}

	collection = models.CollectionItem{
		RatingKey:    created.ID,
		Index:        created.ID,
		TMDB_ID:      tmdbID,
		Title:        title,
		Summary:      overview,
		LibraryTitle: library.Title,
	}
	logAction.AppendResult("id", created.ID)

	// The collection is kept when a movie can't be added, the rest are added
	added, Err := s.addItems(ctx, collection, items)
	if Err.Message != "" {
		logAction.AppendWarning("add_movies", Err.Message)
	}
	collection.ChildCount = len(added)
	collection.MediaItems = added
	cache.CollectionsStore.UpsertCollection(&collection)
	return collection, logging.LogErrorInfo{}
}

// AddToMovieCollection adds movies to the end of a collection, ChildCount is how many it has now
func (s *Silo) AddToMovieCollection(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) (Err logging.LogErrorInfo) {
	_, Err = s.addItems(ctx, collection, items)
	return Err
}

// addItems adds movies one at a time, as Silo adds one item per request, and returns the ones added
func (s *Silo) addItems(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) (added []models.MediaItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Silo: Adding %d Movies to Collection '%s'", len(items), collection.Title), logging.LevelInfo)
	defer logAction.Complete()

	added = []models.MediaItem{}
	failed := 0
	for _, item := range items {
		if item.RatingKey == "" {
			continue
		}
		u, err := apiURL(s.Config.URL, "admin", "collections", collection.RatingKey, "items", item.RatingKey)
		if err != nil {
			logAction.SetError(logging.Error_BaseUrlParsing(err))
			return added, *logAction.Error
		}
		// Silo needs the movie's place in the collection, after the ones there
		body, _ := json.Marshal(map[string]int{"position": collection.ChildCount + len(added)})
		if _, _, Err := makeRequestWithHeaders(ctx, s.Config, u.String(), "PUT", body, map[string]string{"Content-Type": "application/json"}); Err.Message != "" {
			failed++
			logAction.AppendWarning(item.Title, Err.Message)
			continue
		}
		added = append(added, item)
	}
	if failed > 0 {
		logAction.SetError(fmt.Sprintf("%d of %d movies couldn't be added to the collection", failed, len(items)), "Check the warnings for each movie", nil)
		return added, *logAction.Error
	}
	return added, logging.LogErrorInfo{}
}

// SetCollectionSummary sets a collection's description. Silo needs the collection's current ETag with the change.
func (s *Silo) SetCollectionSummary(ctx context.Context, collection models.CollectionItem, summary string) logging.LogErrorInfo {
	u, err := apiURL(s.Config.URL, "admin", "collections", collection.RatingKey)
	if err != nil {
		message, help, detail := logging.Error_BaseUrlParsing(err)
		return logging.LogErrorInfo{Message: message, Help: help, Detail: detail}
	}
	resp, _, Err := makeRequest(ctx, s.Config, u.String(), "GET", nil)
	if Err.Message != "" {
		return Err
	}
	etag := resp.Header.Get("ETag")
	if etag == "" {
		return logging.LogErrorInfo{Message: "Silo didn't send the collection's ETag", Help: "Silo needs it to change the collection"}
	}
	body, _ := json.Marshal(map[string]string{"description": summary})
	_, _, Err = makeRequestWithHeaders(ctx, s.Config, u.String(), "PATCH", body, map[string]string{"Content-Type": "application/json", "If-Match": etag})
	return Err
}
