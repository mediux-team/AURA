package routes_db

import (
	"aura/cache"
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/utils/httpx"
	"net/http"
)

type watchItemResponse struct {
	Watching     bool   `json:"watching"`
	TmdbID       string `json:"tmdb_id"`
	LibraryTitle string `json:"library_title"`
}

// WatchItemInDB godoc
// @Summary      Notify on New Sets
// @Description  Notify about an item's new sets on MediUX. The sets it has now aren't new, and the Check Items for New Sets job notifies about each new set once.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        tmdb_id        query     string  true  "TMDB ID of the Media Item"
// @Param        library_title  query     string  true  "Library Title of the Media Item"
// @Param        edition        query     string  false "Edition of the Media Item (e.g. Director's Cut), empty for the standard edition"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=watchItemResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/watch [patch]
func WatchItemInDB(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Notify on New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response watchItemResponse

	tmdbID := r.URL.Query().Get("tmdb_id")
	libraryTitle := r.URL.Query().Get("library_title")
	edition := r.URL.Query().Get("edition")
	if tmdbID == "" || libraryTitle == "" {
		logAction.SetError("Missing required query parameters", "TMDB ID and Library Title are required", map[string]any{
			"tmdb_id":       tmdbID,
			"library_title": libraryTitle,
		})
		httpx.SendResponse(w, ld, response)
		return
	}

	item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(libraryTitle, tmdbID, edition)
	if !found {
		logAction.SetError("Media item not found", "The item isn't in the media server cache", map[string]any{
			"tmdb_id":       tmdbID,
			"library_title": libraryTitle,
			"edition":       edition,
		})
		httpx.SendResponse(w, ld, response)
		return
	}
	if Err := mediaserver.WatchItem(ctx, *item); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}

	response.Watching = true
	response.TmdbID = tmdbID
	response.LibraryTitle = libraryTitle
	httpx.SendResponse(w, ld, response)
}

// StopWatchingItemInDB godoc
// @Summary      Stop Notifying on New Sets
// @Description  Stop notifying about an item's new sets on MediUX.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        tmdb_id        query     string  true  "TMDB ID of the Media Item"
// @Param        library_title  query     string  true  "Library Title of the Media Item"
// @Param        edition        query     string  false "Edition of the Media Item (e.g. Director's Cut), empty for the standard edition"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=watchItemResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/watch/stop [patch]
func StopWatchingItemInDB(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Stop Notifying on New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response watchItemResponse

	tmdbID := r.URL.Query().Get("tmdb_id")
	libraryTitle := r.URL.Query().Get("library_title")
	edition := r.URL.Query().Get("edition")
	if tmdbID == "" || libraryTitle == "" {
		logAction.SetError("Missing required query parameters", "TMDB ID and Library Title are required", map[string]any{
			"tmdb_id":       tmdbID,
			"library_title": libraryTitle,
		})
		httpx.SendResponse(w, ld, response)
		return
	}

	if Err := database.StopWatchingItem(ctx, tmdbID, libraryTitle, edition); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}

	response.TmdbID = tmdbID
	response.LibraryTitle = libraryTitle
	httpx.SendResponse(w, ld, response)
}
