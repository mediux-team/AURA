package routes_home

import (
	"aura/home"
	"aura/logging"
	"aura/utils/httpx"
	"net/http"
)

// GetHome godoc
// @Summary      Get Home
// @Description  The Home page: the numbers at the top, the last Auto Download check and what it downloaded, the newest downloads, and the sets made or updated on MediUX in the last 7 days for items on the main media server.
// @Tags         Home
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=home.Home}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/home [get]
func GetHome(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Home", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	result, Err := home.Get(ctx)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, nil)
		return
	}
	httpx.SendResponse(w, ld, result)
}
