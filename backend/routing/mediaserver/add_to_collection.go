package routes_ms

import (
	"aura/cache"
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
)

type AddToCollection_Request struct {
	MovieTMDBID         string `json:"movie_tmdb_id"` // A movie in the TMDB collection
	CollectionRatingKey string `json:"collection_rating_key"`
	LibraryTitle        string `json:"library_title"`
}

type AddToCollection_Response struct {
	Collection models.CollectionItem `json:"collection"`
	Added      int                   `json:"added"` // How many movies were added
}

// AddToCollection godoc
// @Summary      Add to Collection
// @Description  Add the library's movies from the TMDB collection a movie is in to a collection on the main media server that doesn't have them yet. Only a collection for that TMDB collection gets them, not a bigger one like a franchise box set.
// @Tags         MediaServer
// @Accept       json
// @Produce      json
// @Param        req  body      AddToCollection_Request  true  "The movie, the collection and its library"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=AddToCollection_Response}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections/add [post]
func AddToCollection(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Add to Collection", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response AddToCollection_Response

	var req AddToCollection_Request
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Add to Collection - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	if req.MovieTMDBID == "" || req.CollectionRatingKey == "" || req.LibraryTitle == "" {
		logAction.SetError("Missing the movie, collection or library", "Send the movie's TMDB ID, the collection's rating key and its library", nil)
		httpx.SendResponse(w, ld, response)
		return
	}

	collection, found := cache.CollectionsStore.FindLibraryCollection(req.LibraryTitle, req.CollectionRatingKey, "", "")
	if !found {
		logAction.SetError("The collection isn't in aura's collections", "Refresh the collections on the Collections page", map[string]any{"rating_key": req.CollectionRatingKey})
		httpx.SendResponse(w, ld, response)
		return
	}
	added, Err := mediaserver.FillCollectionForMovie(ctx, req.MovieTMDBID, collection)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	logAction.AppendResult("added", added)
	response.Collection, response.Added = collection, added
	httpx.SendResponse(w, ld, response)
}
