package routes_mediux

import (
	"aura/cache"
	"aura/config"
	"aura/creator"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
	"strconv"
)

// GetCreatorSets godoc
// @Summary      Get Creator Sets for a Library
// @Description  A creator's sets matched against one library, filtered, searched and sorted like the creator page, with one page of one tab and the counts of every tab. The creator's sets are kept for 10 minutes.
// @Tags         MediUX
// @Produce      json
// @Param        username  query  string  true   "MediUX username"
// @Param        library   query  string  false  "Library to match against. Without it, only the libraries are listed"
// @Param        tab       query  string  false  "showSets, movieSets, collectionSets or boxSets"
// @Param        search    query  string  false  "Set title or the title of an item in the set"
// @Param        in_db     query  string  false  "inDB, notInDB, otherSetInDB, upgradeAvailable, missingTypes or updatedSinceDownload"
// @Param        sort      query  string  false  "title or dateLastUpdate"
// @Param        order     query  string  false  "asc or desc"
// @Param        page      query  int     false  "Page, from 1"
// @Param        per_page  query  int     false  "Sets per page"
// @Param        refresh   query  bool    false  "Get the creator's sets from MediUX again"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=creator.Result}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediux/sets/creator [get]
func GetCreatorSets(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Creator Sets", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)

	query := r.URL.Query()
	username := query.Get("username")
	if username == "" {
		logAction.SetError("A username is needed", "Add the MediUX username to the request", nil)
		httpx.SendResponse(w, ld, creator.Result{})
		return
	}
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	refresh, _ := strconv.ParseBool(query.Get("refresh"))

	inDB := query.Get("in_db")
	// Only the upgrade filter needs the favorite creators
	var favorites models.FavoriteOrder
	if inDB == "upgradeAvailable" {
		favorites = autodownload.FavoriteOrder(ctx)
	}

	result, Err := creator.Find(ctx, cache.LibraryStore, creator.Query{
		Username: username,
		Library:  query.Get("library"),
		Tab:      query.Get("tab"),
		Search:   query.Get("search"),
		InDB:     inDB,
		Sort:     query.Get("sort"),
		Order:    query.Get("order"),
		Page:     page,
		PerPage:  perPage,
		Refresh:  refresh,

		Favorites:        favorites,
		DownloadDefaults: config.Current.UserPreferences.DownloadDefaultsFor,
	})
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
	} else {
		logAction.SetOutcomef("%d of %d %s", len(result.Sets)+len(result.Boxsets), result.Total, result.Tab)
	}
	httpx.SendResponse(w, ld, result)
}
