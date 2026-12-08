package routes_db

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
	"time"
)

// SavedCollectionGroup is a saved collection, with its saved images
type SavedCollectionGroup struct {
	LibraryTitle      string                     `json:"library_title"`
	CollectionTMDB_ID string                     `json:"collection_tmdb_id"`
	CollectionTitle   string                     `json:"collection_title"`
	AutoDownload      bool                       `json:"auto_download"`
	LastDownloaded    time.Time                  `json:"last_downloaded"`
	Images            []database.SavedCollection `json:"images"`               // Its poster and backdrop, each from its set
	Collection        *models.CollectionItem     `json:"collection,omitempty"` // The collection on the media server, when it's found
}

type savedCollectionsResponse struct {
	Collections []SavedCollectionGroup `json:"collections"`
}

// groupSavedCollections groups the saved images by collection
func groupSavedCollections(saved []database.SavedCollection) []SavedCollectionGroup {
	groups := []SavedCollectionGroup{}
	index := map[string]int{}
	for _, c := range saved {
		key := c.LibraryTitle + "|" + c.CollectionTitle
		if c.CollectionTMDB_ID != "" {
			key = c.LibraryTitle + "|tmdb:" + c.CollectionTMDB_ID
		}
		i, found := index[key]
		if !found {
			groups = append(groups, SavedCollectionGroup{LibraryTitle: c.LibraryTitle, CollectionTMDB_ID: c.CollectionTMDB_ID, CollectionTitle: c.CollectionTitle})
			i = len(groups) - 1
			index[key] = i
		}
		g := &groups[i]
		g.Images = append(g.Images, c)
		g.AutoDownload = g.AutoDownload || c.AutoDownload
		if c.LastDownloaded.After(g.LastDownloaded) {
			g.LastDownloaded = c.LastDownloaded
		}
	}
	return groups
}

// findServerCollection is the saved collection's collection on the media server
func findServerCollection(group SavedCollectionGroup) *models.CollectionItem {
	ratingKey := ""
	for _, image := range group.Images {
		if image.ServerRatingKey != "" {
			ratingKey = image.ServerRatingKey
		}
	}
	collection, found := cache.CollectionsStore.FindLibraryCollection(group.LibraryTitle, ratingKey, group.CollectionTMDB_ID, group.CollectionTitle)
	if !found {
		return nil
	}
	return &collection
}

// GetSavedCollections godoc
// @Summary      Get Saved Collections
// @Description  Every saved collection, with the poster and backdrop saved from its collection sets. A collection's images are saved when the Download Queue applies them, and Auto Download keeps them up to date.
// @Tags         Database
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=savedCollectionsResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/collections [get]
func GetSavedCollections(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Saved Collections", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)
	response := savedCollectionsResponse{Collections: []SavedCollectionGroup{}}

	saved, Err := database.ListSavedCollections(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Collections = groupSavedCollections(saved)
	for i := range response.Collections {
		response.Collections[i].Collection = findServerCollection(response.Collections[i])
	}
	httpx.SendResponse(w, ld, response)
}

// savedCollectionRequest is a saved collection, and its Auto Download setting for a change
type savedCollectionRequest struct {
	LibraryTitle      string `json:"library_title"`
	CollectionTMDB_ID string `json:"collection_tmdb_id"`
	CollectionTitle   string `json:"collection_title"`
	AutoDownload      bool   `json:"auto_download"`
}

// decodeSavedCollection reads the collection of a change, it needs a library and a title
func decodeSavedCollection(r *http.Request, logAction *logging.LogAction) (req savedCollectionRequest, ok bool) {
	ctx := logging.WithCurrentAction(r.Context(), logAction)
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Saved Collection"); Err.Message != "" {
		return req, false
	}
	if req.LibraryTitle == "" || req.CollectionTitle == "" {
		logAction.SetError("Missing the collection", "The library title and collection title are required", nil)
		return req, false
	}
	return req, true
}

// UpdateSavedCollection godoc
// @Summary      Update Saved Collection
// @Description  Turns Auto Download on or off for a saved collection's images.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        collection body savedCollectionRequest true "The saved collection and its Auto Download setting"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=savedCollectionRequest}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/collections [patch]
func UpdateSavedCollection(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Update Saved Collection", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	req, ok := decodeSavedCollection(r.WithContext(ctx), logAction)
	if !ok {
		httpx.SendResponse(w, ld, req)
		return
	}
	if Err := database.SetSavedCollectionAutoDownload(ctx, req.LibraryTitle, req.CollectionTMDB_ID, req.CollectionTitle, req.AutoDownload); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
	}
	httpx.SendResponse(w, ld, req)
}

type deleteSavedCollectionsRequest struct {
	Collections []database.SavedCollectionKey `json:"collections"`
}

type deleteSavedCollectionsResponse struct {
	Collections int   `json:"collections"` // Collections deleted
	Images      int64 `json:"images"`      // Saved images removed
}

// DeleteSavedCollections godoc
// @Summary      Delete Saved Collections
// @Description  Removes many saved collections' images from the database at once, for Bulk Edit. The images stay on the media server collections.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        req body deleteSavedCollectionsRequest true "The saved collections"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=deleteSavedCollectionsResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/collections/delete [post]
func DeleteSavedCollections(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Delete Saved Collections", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req deleteSavedCollectionsRequest
	var response deleteSavedCollectionsResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Delete Saved Collections"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	for _, c := range req.Collections {
		if c.LibraryTitle == "" || c.CollectionTitle == "" {
			logAction.SetError("Missing a collection", "Each collection needs its library title and collection title", nil)
			httpx.SendResponse(w, ld, response)
			return
		}
	}
	images, Err := database.DeleteSavedCollections(ctx, req.Collections)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Collections, response.Images = len(req.Collections), images
	logAction.AppendResult("collections", response.Collections)
	logAction.AppendResult("images", images)
	logAction.Complete()
	httpx.SendResponse(w, ld, response)
}

// DeleteSavedCollection godoc
// @Summary      Delete Saved Collection
// @Description  Removes a saved collection's images from the database. The images stay on the media server collection.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        collection body savedCollectionRequest true "The saved collection"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=savedCollectionRequest}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/collections [delete]
func DeleteSavedCollection(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Delete Saved Collection", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	req, ok := decodeSavedCollection(r.WithContext(ctx), logAction)
	if !ok {
		httpx.SendResponse(w, ld, req)
		return
	}
	if Err := database.DeleteSavedCollection(ctx, req.LibraryTitle, req.CollectionTMDB_ID, req.CollectionTitle); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
	}
	httpx.SendResponse(w, ld, req)
}
