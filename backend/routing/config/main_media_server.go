package routes_config

import (
	"aura/logging"
	"aura/mediaserver"
	"aura/tasks"
	"aura/utils/httpx"
	"fmt"
	"net/http"
)

type mainMediaServerRequest struct {
	ID string `json:"id"` // ID of the media server to make the main one
}

type mainMediaServerResponse struct {
	Plan mediaserver.SwitchMainPlan `json:"plan"`
}

type mainMediaServerSwitchResponse struct {
	Task tasks.Task `json:"task"` // The switch, follow it with the app's events stream
}

// PreviewMainMediaServerSwitch godoc
// @Summary      Preview Main Media Server Switch
// @Description  Show what happens to the saved items if another media server becomes the main one. Nothing is changed.
// @Tags         Config
// @Accept       json
// @Produce      json
// @Param        server  body      mainMediaServerRequest  true  "Media server"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200     {object}  httpx.JSONResponse{data=routes_config.mainMediaServerResponse}
// @Failure      500     {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/config/main-media-server/preview [post]
func PreviewMainMediaServerSwitch(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Preview Main Media Server Switch", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req mainMediaServerRequest
	var response mainMediaServerResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Main Media Server"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}

	plan, Err := mediaserver.PlanMainMediaServerSwitch(ctx, req.ID)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
	}
	if title, running := mediaserver.MainMediaServerSwitchRunning(); running {
		plan.Blocked = fmt.Sprintf("The main media server is already changing: %s.", title)
	}
	response.Plan = plan
	httpx.SendResponse(w, ld, response)
}

// SwitchMainMediaServer godoc
// @Summary      Switch Main Media Server
// @Description  Make another media server the main one. The saved items move to its items, and the library maps change to its libraries. It runs as a background task, so it isn't stopped by a proxy's time limit. Follow it with GET /api/events.
// @Tags         Config
// @Accept       json
// @Produce      json
// @Param        server  body      mainMediaServerRequest  true  "Media server"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200     {object}  httpx.JSONResponse{data=routes_config.mainMediaServerSwitchResponse}
// @Failure      500     {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/config/main-media-server [post]
func SwitchMainMediaServer(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Start Switching Main Media Server", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req mainMediaServerRequest
	var response mainMediaServerSwitchResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Main Media Server"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}

	// The Plex event listener follows the main media server
	task, err := mediaserver.StartMainMediaServerSwitch(req.ID, restartPlexEventListener)
	if err != nil {
		logAction.SetError("Could not change the main media server", err.Error(), map[string]any{"id": req.ID})
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
