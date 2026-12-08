package routes_home

import (
	"aura/home"
	"aura/logging"
	"aura/utils/httpx"
	"net/http"
	"strconv"
)

// GetHome godoc
// @Summary      Get Dashboard
// @Description  The Dashboard: the numbers at the top, the last Auto Download check and what it downloaded, the newest downloads, and what was added to the main media server lately. New Sets is its own request.
// @Tags         Dashboard
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=home.Home}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/home [get]
func GetHome(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Dashboard", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	result, Err := home.Get(ctx)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, nil)
		return
	}
	httpx.SendResponse(w, ld, result)
}

// GetHomeNewSets godoc
// @Summary      Get Dashboard New Sets
// @Description  The sets made or updated on MediUX in the last 7 days, for items on the main media server that don't have them saved, or with scope=all every set. MediUX's feed is kept and read again in the background every 10 minutes, or right away with refresh.
// @Tags         Dashboard
// @Produce      json
// @Param        refresh         query  bool    false  "Read MediUX's feed now instead of using the kept copy"
// @Param        scope           query  string  false  "library (default) for your items, all for every set"  Enums(library, all)
// @Param        type            query  string  false  "Only sets of this type"  Enums(movie, show, collection)
// @Param        not_in_library  query  bool    false  "Only sets for items not on the main media server"
// @Param        creator         query  string  false  "Only creators whose username has this text"
// @Param        newest_first    query  bool    false  "Newest first, without favorite creators first"
// @Param        page            query  int     false  "The page, from 1"
// @Param        per_page        query  int     false  "Sets on each page, 24 when not given, at most 100"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=home.NewSets}
// @Router       /api/home/new-sets [get]
func GetHomeNewSets(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Dashboard New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	params := r.URL.Query()
	refresh := params.Get("refresh") == "true"
	page, _ := strconv.Atoi(params.Get("page"))
	perPage, _ := strconv.Atoi(params.Get("per_page"))
	query := home.NewSetsQuery{
		All:          params.Get("scope") == "all",
		Type:         params.Get("type"),
		NotInLibrary: params.Get("not_in_library") == "true",
		Creator:      params.Get("creator"),
		NewestFirst:  params.Get("newest_first") == "true",
		Page:         page,
		PerPage:      min(perPage, 100),
	}
	httpx.SendResponse(w, ld, home.GetNewSets(ctx, refresh, query))
}
