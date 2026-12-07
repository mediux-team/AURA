package routes_download

import (
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"
)

type RetryAllDownloadHistory_Response struct {
	Task tasks.Task `json:"task"` // Follow it with the app's events stream. Its result is a downloadqueue.RetryAllResult.
}

// RetryAllDownloadHistory godoc
// @Summary      Download History - Retry All
// @Description  Add every failed download back to the Download Queue as one background task, with each item's failed sets in one job. Follow it with GET /api/events. Each entry is cleared once its set downloads without failures.
// @Tags         Download
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200           {object}  httpx.JSONResponse{data=RetryAllDownloadHistory_Response}
// @Failure      500           {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/download/history/retry-all [post]
func RetryAllDownloadHistory(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Download History - Retry All", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response RetryAllDownloadHistory_Response

	task, err := downloadqueue.RetryAllFailedDownloads(ctx)
	if err != nil {
		logAction.SetError("Could not retry the failed downloads", err.Error(), nil)
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
