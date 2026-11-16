package routes_ms

import (
	"aura/logging"
	"aura/mediaserver"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"
)

type refreshMetadataBatchRequest struct {
	RatingKey string                      `json:"rating_key"` // The media item
	Targets   []mediaserver.RefreshTarget `json:"targets"`    // The item, its seasons and its episodes to refresh, in order
}

type refreshMetadataBatchResponse struct {
	Task tasks.Task `json:"task"` // Follow it with the app's events stream. Its result has each target's result.
}

// RefreshMediaItemMetadataBatch godoc
// @Summary      Refresh Media Item Metadata (Background Task)
// @Description  Refresh an item's metadata on the main media server, and the seasons and episodes chosen, as one background task. Follow it with GET /api/events.
// @Tags         MediaServer
// @Accept       json
// @Produce      json
// @Param        req  body      refreshMetadataBatchRequest  true  "The item and what to refresh"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=refreshMetadataBatchResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediaserver/refresh/batch [post]
func RefreshMediaItemMetadataBatch(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Refresh Media Item Metadata (Background Task)", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req refreshMetadataBatchRequest
	var response refreshMetadataBatchResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Refresh Metadata - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	task, err := mediaserver.StartRefreshMetadata(req.RatingKey, req.Targets)
	if err != nil {
		logAction.SetError("Could not refresh the metadata", err.Error(), map[string]any{"rating_key": req.RatingKey})
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
