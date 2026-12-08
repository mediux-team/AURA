package routes_ms

import (
	"aura/collectionsuggest"
	"aura/logging"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"
)

type collectionSuggestionsTaskResponse struct {
	Task tasks.Task `json:"task"` // Follow it with the app's events stream
}

type createSuggestedCollectionsRequest struct {
	Collections    []collectionsuggest.Pick `json:"collections"`
	DownloadImages bool                     `json:"download_images"` // Queue each created collection's poster and backdrop from your favorite creators
}

// GetCollectionSuggestions godoc
// @Summary      Get Collection Suggestions
// @Description  The collections the last scan found that the main media server's movie libraries could have: TMDB collections with sets on MediUX, with at least 2 of their movies in a library and no collection there that matches. The ones created since are left out. scan is the scan running now. They're kept until the next scan or a restart.
// @Tags         MediaServer
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=collectionsuggest.Suggestions}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections/suggestions [get]
func GetCollectionSuggestions(w http.ResponseWriter, r *http.Request) {
	_, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	ld.AddAction("Get Collection Suggestions", logging.LevelDebug).Complete()
	httpx.SendResponse(w, ld, collectionsuggest.Get())
}

// ScanCollectionSuggestions godoc
// @Summary      Scan for Collection Suggestions
// @Description  Look for collections the main media server's movie libraries could have, as a background task. It looks up each movie's TMDB collection on MediUX, so the first scan takes a few minutes. When a scan is running, that one is returned. Get the suggestions with GET /api/mediaserver/collections/suggestions once it's done. The task's result is { movies_checked, suggestions }.
// @Tags         MediaServer
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=collectionSuggestionsTaskResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections/suggestions/scan [post]
func ScanCollectionSuggestions(w http.ResponseWriter, r *http.Request) {
	_, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	ld.AddAction("Scan for Collection Suggestions", logging.LevelInfo).Complete()
	httpx.SendResponse(w, ld, collectionSuggestionsTaskResponse{Task: collectionsuggest.StartScan()})
}

// CancelCollectionSuggestionsScan godoc
// @Summary      Cancel the Collection Suggestions Scan
// @Description  Stop the running scan. The last scan's suggestions are kept. The task ends with cancelled true. task is empty when no scan is running.
// @Tags         MediaServer
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=collectionSuggestionsTaskResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections/suggestions/scan/cancel [post]
func CancelCollectionSuggestionsScan(w http.ResponseWriter, r *http.Request) {
	_, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Cancel the Collection Suggestions Scan", logging.LevelInfo)
	task, cancelled := collectionsuggest.CancelScan()
	logAction.AppendResult("cancelled", cancelled)
	logAction.Complete()
	httpx.SendResponse(w, ld, collectionSuggestionsTaskResponse{Task: task})
}

// CreateSuggestedCollections godoc
// @Summary      Create Suggested Collections
// @Description  Create the picked suggestions on the main media server as a background task, each with the library's movies from its TMDB collection. New movies from the collections are added as they arrive. With download_images, each created collection's poster and backdrop from your favorite creators are added to the Download Queue, for the collection types in the library's Download Defaults. The task's result is { created, existing, images }.
// @Tags         MediaServer
// @Accept       json
// @Produce      json
// @Param        req  body      createSuggestedCollectionsRequest  true  "The suggestions to create, by TMDB collection and library"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=collectionSuggestionsTaskResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/collections/suggestions/create [post]
func CreateSuggestedCollections(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Create Suggested Collections", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req createSuggestedCollectionsRequest
	var response collectionSuggestionsTaskResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Create Suggested Collections - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	task, err := collectionsuggest.StartCreate(req.Collections, req.DownloadImages)
	if err != nil {
		logAction.SetError("Could not create the collections", err.Error(), nil)
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
