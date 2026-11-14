package routes_mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"net/http"
)

type GetSetByID_Response struct {
	Set           models.SetRef                  `json:"set"`
	IncludedItems map[string]models.IncludedItem `json:"included_items"`
}

// GetSetByID godoc
// @Summary      Get Mediux Set By ID
// @Description  Retrieve a specific item set (such as a show set for TV shows or a movie set/collection for movies) by its unique identifier. This endpoint accepts query parameters to identify the set, including the set ID, set type (show, movie, or collection), and the library section it belongs to. The response includes details about the set and any related media items that are part of the set, allowing clients to display comprehensive information about the set and its contents in the UI.
// @Tags         Mediux
// @Accept       json
// @Produce      json
// @Param        set_id query string true "Unique identifier of the item set"
// @Param        set_type query string false "Type of the item set (show, movie, or collection). Without it, a show library's set is a show set, and a movie library's set is a movie set, or a collection set when it isn't one."
// @Param        tmdb_id query string false "TMDB ID of the media item (required for collection sets)"
// @Param        item_library_title query string true "Title of the library the set belongs to"
// @Param        edition query string false "Edition of the media item (e.g. Director's Cut), empty for the standard edition"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true"
// @Success	  200  {object}  httpx.JSONResponse{data=GetSetByID_Response}
// @Failure	  500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediux/set [get]
func GetSetByID(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get MediUX Set By ID", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response GetSetByID_Response

	actionGetQueryParams := logAction.AddSubAction("Get all query params", logging.LevelTrace)
	// Get the following information from the URL
	// Set ID
	// Library Section
	// Item Type
	// TMDB ID
	setID := r.URL.Query().Get("set_id")
	setType := r.URL.Query().Get("set_type")
	tmdbID := r.URL.Query().Get("tmdb_id")
	itemLibraryTitle := r.URL.Query().Get("item_library_title")
	edition := r.URL.Query().Get("edition")
	// Validate the set ID, library section, item type, and TMDB ID
	if setID == "" || itemLibraryTitle == "" || (setType != "" && setType != "show" && setType != "movie" && setType != "collection") {
		actionGetQueryParams.SetError("Missing Query Parameters", "One or more required query parameters are missing or invalid",
			map[string]any{
				"set_id":           setID,
				"set_type":         setType,
				"valid_item_types": []string{"show", "movie", "collection"},
			})
		httpx.SendResponse(w, ld, response)
		return
	}
	actionGetQueryParams.Complete()

	set, includedItems, Err := getSetByType(ctx, setID, setType, tmdbID, itemLibraryTitle, edition)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Set = set
	response.IncludedItems = includedItems

	httpx.SendResponse(w, ld, response)
}

// getSetByType gets a set of its type. Without a type, a show library's set is a show set, and a movie library's set
// is a movie set, or a collection set when it isn't one.
func getSetByType(ctx context.Context, setID, setType, tmdbID, itemLibraryTitle, edition string) (set models.SetRef, includedItems map[string]models.IncludedItem, Err logging.LogErrorInfo) {
	if setType == "" {
		if section, found := cache.LibraryStore.GetSectionByTitle(itemLibraryTitle); found && section.Type == "show" {
			setType = "show"
		} else {
			// Tried apart from the request's log, as a collection set's ID isn't found as a movie set
			probeCtx := logging.WithCurrentAction(ctx, &logging.LogAction{Level: logging.LevelDebug})
			set, includedItems, Err = mediux.GetMovieSetByID(probeCtx, setID, itemLibraryTitle, edition)
			if Err.Message == "" && set.ID != "" {
				return set, includedItems, Err
			}
			setType = "collection"
		}
	}
	if action := logging.CurrentActionFromContext(ctx); action != nil {
		action.AppendResult("set_type", setType)
	}
	switch setType {
	case "show":
		return mediux.GetShowSetByID(ctx, setID, itemLibraryTitle, edition)
	case "movie":
		return mediux.GetMovieSetByID(ctx, setID, itemLibraryTitle, edition)
	default:
		return mediux.GetMovieCollectionSetByID(ctx, setID, tmdbID, itemLibraryTitle, edition, true)
	}
}
