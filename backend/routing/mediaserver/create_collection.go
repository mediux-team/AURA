package routes_ms

import (
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
)

type CreateCollection_Request struct {
	MovieTMDBID  string `json:"movie_tmdb_id"` // A movie in the TMDB collection
	LibraryTitle string `json:"library_title"`
	Title        string `json:"title"`
}

type CreateCollection_Response struct {
	Collection models.CollectionItem `json:"collection"`
	Created    bool                  `json:"created"` // Whether it was created, rather than already there
}

// CreateCollection godoc
// @Summary      Create Collection
// @Description  Create a collection on the main media server for the TMDB collection a movie is in, with the library's movies from it. When the library already has a collection with the movie, for the TMDB collection or with the same title, that one is returned and none is created. New movies from the TMDB collection are added to a collection aura created.
// @Tags         MediaServer
// @Accept       json
// @Produce      json
// @Param        req  body      CreateCollection_Request  true  "The movie, library and collection title"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=CreateCollection_Response}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections [post]
func CreateCollection(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Create Collection", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response CreateCollection_Response

	var req CreateCollection_Request
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Create Collection - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	if req.MovieTMDBID == "" || req.LibraryTitle == "" {
		logAction.SetError("Missing the movie or library", "Send the movie's TMDB ID and its library", nil)
		httpx.SendResponse(w, ld, response)
		return
	}

	collection, created, Err := mediaserver.CreateCollectionForMovie(ctx, req.MovieTMDBID, req.LibraryTitle, req.Title)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	collection.MediaItems = nil
	response.Collection, response.Created = collection, created
	httpx.SendResponse(w, ld, response)
}
