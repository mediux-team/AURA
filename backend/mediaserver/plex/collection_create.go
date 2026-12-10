package plex

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/url"
	"path"
	"strconv"
	"strings"
)

// CreateMovieCollection creates a collection in a movie library with the movies
func (p *Plex) CreateMovieCollection(ctx context.Context, library models.LibrarySection, title string, tmdbID string, overview string, items []models.MediaItem) (collection models.CollectionItem, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Plex: Creating Collection '%s' in '%s' with %d Movies", title, library.Title, len(items)), logging.LevelInfo)
	defer logAction.Complete()

	if len(items) == 0 {
		logAction.SetError("A collection needs at least one movie", "Choose a set with a movie in this library", nil)
		return collection, *logAction.Error
	}
	itemsURI, Err := p.itemsURI(ctx, items)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}

	u, err := url.Parse(p.Config.URL)
	if err != nil {
		logAction.SetError(logging.Error_BaseUrlParsing(err))
		return collection, *logAction.Error
	}
	u.Path = path.Join(u.Path, "library", "collections")
	query := u.Query()
	query.Set("type", "1") // Movies
	query.Set("title", title)
	query.Set("smart", "0")
	query.Set("sectionId", library.ID)
	query.Set("uri", itemsURI)
	u.RawQuery = query.Encode()

	_, respBody, Err := makeRequest(ctx, p.Config, u.String(), "POST", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	var plexResp PlexLibraryItemsWrapper
	if Err = httpx.DecodeResponseToJSON(ctx, respBody, &plexResp, "Plex Create Collection Response"); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return collection, *logAction.Error
	}
	if len(plexResp.MediaContainer.Metadata) == 0 || plexResp.MediaContainer.Metadata[0].RatingKey == "" {
		logAction.SetError("Plex didn't return the new collection", "Check the collection in Plex", nil)
		return collection, *logAction.Error
	}

	created := plexResp.MediaContainer.Metadata[0]
	collection = models.CollectionItem{
		RatingKey:    created.RatingKey,
		Index:        strconv.Itoa(created.Index),
		TMDB_ID:      tmdbID,
		Title:        created.Title,
		ChildCount:   len(items),
		MediaItems:   items,
		LibraryTitle: library.Title,
	}
	if collection.Title == "" {
		collection.Title = title
	}

	// The collection is kept when its summary can't be set
	if overview != "" {
		if Err := p.setCollectionSummary(ctx, library.ID, collection.RatingKey, overview); Err.Message != "" {
			logAction.AppendWarning("summary", Err.Message)
		} else {
			collection.Summary = overview
		}
	}
	cache.CollectionsStore.UpsertCollection(&collection)
	logAction.AppendResult("rating_key", collection.RatingKey)
	return collection, logging.LogErrorInfo{}
}

// setCollectionSummary sets a collection's summary, the same edit as in Plex Web
func (p *Plex) setCollectionSummary(ctx context.Context, sectionID, ratingKey, summary string) logging.LogErrorInfo {
	u, err := url.Parse(p.Config.URL)
	if err != nil {
		message, help, detail := logging.Error_BaseUrlParsing(err)
		return logging.LogErrorInfo{Message: message, Help: help, Detail: detail}
	}
	u.Path = path.Join(u.Path, "library", "sections", sectionID, "all")
	query := u.Query()
	query.Set("type", "18") // Collections
	query.Set("id", ratingKey)
	query.Set("summary.value", summary)
	u.RawQuery = query.Encode()
	_, _, Err := makeRequest(ctx, p.Config, u.String(), "PUT", nil)
	return Err
}

// AddToMovieCollection adds movies to a collection
func (p *Plex) AddToMovieCollection(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Plex: Adding %d Movies to Collection '%s'", len(items), collection.Title), logging.LevelInfo)
	defer logAction.Complete()

	if len(items) == 0 {
		return logging.LogErrorInfo{}
	}
	itemsURI, Err := p.itemsURI(ctx, items)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return *logAction.Error
	}

	u, err := url.Parse(p.Config.URL)
	if err != nil {
		logAction.SetError(logging.Error_BaseUrlParsing(err))
		return *logAction.Error
	}
	u.Path = path.Join(u.Path, "library", "collections", collection.RatingKey, "items")
	query := u.Query()
	query.Set("uri", itemsURI)
	u.RawQuery = query.Encode()

	if _, _, Err = makeRequest(ctx, p.Config, u.String(), "PUT", nil); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// itemsURI is how Plex refers to items of this server, like server://<id>/com.plexapp.plugins.library/library/metadata/1,2
func (p *Plex) itemsURI(ctx context.Context, items []models.MediaItem) (string, logging.LogErrorInfo) {
	machineID, Err := p.machineIdentifier(ctx)
	if Err.Message != "" {
		return "", Err
	}
	keys := make([]string, 0, len(items))
	for _, item := range items {
		if item.RatingKey != "" {
			keys = append(keys, item.RatingKey)
		}
	}
	return "server://" + machineID + "/com.plexapp.plugins.library/library/metadata/" + strings.Join(keys, ","), logging.LogErrorInfo{}
}

// machineIdentifier is the Plex server's ID
func (p *Plex) machineIdentifier(ctx context.Context) (string, logging.LogErrorInfo) {
	u, err := url.Parse(p.Config.URL)
	if err != nil {
		message, help, detail := logging.Error_BaseUrlParsing(err)
		return "", logging.LogErrorInfo{Message: message, Help: help, Detail: detail}
	}
	u.Path = path.Join(u.Path, "/")
	_, respBody, Err := makeRequest(ctx, p.Config, u.String(), "GET", nil)
	if Err.Message != "" {
		return "", Err
	}
	var plexResp PlexConnectionInfoWrapper
	if Err = httpx.DecodeResponseToJSON(ctx, respBody, &plexResp, "Plex Server Info"); Err.Message != "" {
		return "", Err
	}
	if plexResp.MediaContainer.MachineIdentifier == "" {
		return "", logging.LogErrorInfo{Message: "Plex didn't say its server ID", Help: "Check the Plex server is reachable"}
	}
	return plexResp.MediaContainer.MachineIdentifier, logging.LogErrorInfo{}
}

// SetCollectionSummary sets a collection's summary, in its library
func (p *Plex) SetCollectionSummary(ctx context.Context, collection models.CollectionItem, summary string) logging.LogErrorInfo {
	section, found := cache.LibraryStore.GetSectionByTitle(collection.LibraryTitle)
	if !found || section.ID == "" {
		return logging.LogErrorInfo{Message: fmt.Sprintf("Library '%s' isn't in aura's libraries", collection.LibraryTitle)}
	}
	return p.setCollectionSummary(ctx, section.ID, collection.RatingKey, summary)
}
