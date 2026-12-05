package routes_home

import (
	"aura/home"
	"aura/logging"
	"aura/utils/httpx"
	"net/http"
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
// @Description  The sets made or updated on MediUX in the last 7 days for items on the main media server. MediUX's feed is kept and read again in the background every 10 minutes.
// @Tags         Dashboard
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=home.NewSets}
// @Router       /api/home/new-sets [get]
func GetHomeNewSets(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Dashboard New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	httpx.SendResponse(w, ld, home.GetNewSets(ctx))
}
