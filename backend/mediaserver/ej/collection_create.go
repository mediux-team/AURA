package ej

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strings"
)

// CreateMovieCollection creates a box set with the movies. Its TMDB collection ID is set, as aura only lists box sets with one.
func (e *EJ) CreateMovieCollection(ctx context.Context, library models.LibrarySection, title string, tmdbID string, overview string, items []models.MediaItem) (collection models.CollectionItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("%s: Creating Collection '%s' in '%s' with %d Movies", e.Config.Type, title, library.Title, len(items)), logging.LevelInfo)
	defer logAction.Complete()

	ids := itemIDs(items)
	if len(ids) == 0 {
		logAction.SetError("A collection needs at least one movie", "Choose a set with a movie in this library", nil)
		return collection, *logAction.Error
	}

	u, err := url.Parse(e.Config.URL)
	if err != nil {
		logAction.SetError(logging.Error_BaseUrlParsing(err))
		return collection, *logAction.Error
	}
	u.Path = path.Join(u.Path, "Collections")
	query := u.Query()
	query.Set("Name", title)
	query.Set("Ids", strings.Join(ids, ","))
	u.RawQuery = query.Encode()

	_, respBody, Err := makeRequest(ctx, e.Config, u.String(), "POST", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	var created struct {
		ID string `json:"Id"`
	}
	if Err = httpx.DecodeResponseToJSON(ctx, respBody, &created, "Emby/Jellyfin Create Collection Response"); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	if created.ID == "" {
		logAction.SetError(fmt.Sprintf("%s didn't return the new collection", e.Config.Type), "Check the collection on the media server", nil)
		return collection, *logAction.Error
	}

	// Without a TMDB ID the box set isn't listed again, so it's kept even when setting it or the overview fails
	if tmdbID != "" || overview != "" {
		if Err := e.setDetails(ctx, created.ID, tmdbID, overview); Err.Message != "" {
			logAction.AppendWarning("tmdb_id_and_overview", Err.Message)
		}
	}

	collection = models.CollectionItem{
		RatingKey:    created.ID,
		Index:        created.ID, // Emby/Jellyfin have no index, so the ID is used
		TMDB_ID:      tmdbID,
		Title:        title,
		Summary:      overview,
		ChildCount:   len(ids),
		MediaItems:   items,
		LibraryTitle: library.Title,
	}
	cache.CollectionsStore.UpsertCollection(&collection)
	logAction.AppendResult("id", created.ID)
	return collection, logging.LogErrorInfo{}
}

// AddToMovieCollection adds movies to a box set
func (e *EJ) AddToMovieCollection(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("%s: Adding %d Movies to Collection '%s'", e.Config.Type, len(items), collection.Title), logging.LevelInfo)
	defer logAction.Complete()

	ids := itemIDs(items)
	if len(ids) == 0 {
		return logging.LogErrorInfo{}
	}
	u, err := url.Parse(e.Config.URL)
	if err != nil {
		logAction.SetError(logging.Error_BaseUrlParsing(err))
		return *logAction.Error
	}
	u.Path = path.Join(u.Path, "Collections", collection.RatingKey, "Items")
	query := u.Query()
	query.Set("Ids", strings.Join(ids, ","))
	u.RawQuery = query.Encode()

	if _, _, Err = makeRequest(ctx, e.Config, u.String(), "POST", nil); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// setDetails sets the box set's TMDB collection ID and overview, each when it's given: the item is read, changed and sent back
func (e *EJ) setDetails(ctx context.Context, itemID, tmdbID, overview string) logging.LogErrorInfo {
	u, err := url.Parse(e.Config.URL)
	if err != nil {
		message, help, detail := logging.Error_BaseUrlParsing(err)
		return logging.LogErrorInfo{Message: message, Help: help, Detail: detail}
	}
	itemURL := *u
	itemURL.Path = path.Join(u.Path, "Users", e.Config.UserID, "Items", itemID)
	_, respBody, Err := makeRequest(ctx, e.Config, itemURL.String(), "GET", nil)
	if Err.Message != "" {
		return Err
	}

	// The whole item is sent back, so fields aura doesn't know are kept
	var item map[string]any
	if err := json.Unmarshal(respBody, &item); err != nil {
		return logging.LogErrorInfo{Message: "Couldn't read the collection", Detail: map[string]any{"error": err.Error()}}
	}
	if tmdbID != "" {
		providerIDs, _ := item["ProviderIds"].(map[string]any)
		if providerIDs == nil {
			providerIDs = map[string]any{}
		}
		providerIDs["Tmdb"] = tmdbID
		item["ProviderIds"] = providerIDs
	}
	if overview != "" {
		item["Overview"] = overview
	}
	body, err := json.Marshal(item)
	if err != nil {
		return logging.LogErrorInfo{Message: "Couldn't write the collection", Detail: map[string]any{"error": err.Error()}}
	}

	updateURL := *u
	updateURL.Path = path.Join(u.Path, "Items", itemID)
	_, _, Err = makeRequest(ctx, e.Config, updateURL.String(), "POST", body, "application/json")
	return Err
}

// itemIDs are the items' IDs on the media server
func itemIDs(items []models.MediaItem) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		if item.RatingKey != "" {
			ids = append(ids, item.RatingKey)
		}
	}
	return ids
}

// SetCollectionSummary sets a box set's overview
func (e *EJ) SetCollectionSummary(ctx context.Context, collection models.CollectionItem, summary string) logging.LogErrorInfo {
	return e.setDetails(ctx, collection.RatingKey, "", summary)
}
