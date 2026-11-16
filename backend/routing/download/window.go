package routes_download

import (
	downloadwindow "aura/download/window"
	"aura/logging"
	"aura/utils/httpx"
	"net/http"
)

// SubmitDownloadWindow godoc
// @Summary      Download Window - Submit
// @Description  Add every item chosen in the download window to the Download Queue, or save it without downloading, in one request. Follow the jobs with GET /api/download/queue/stream. Each item's result is in the same order as the entries.
// @Tags         Download
// @Accept       json
// @Produce      json
// @Param        req  body      downloadwindow.SubmitRequest  true  "The items and their sets"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=downloadwindow.SubmitResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/download/window [post]
func SubmitDownloadWindow(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Download Window - Submit", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req downloadwindow.SubmitRequest
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Download Window - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, downloadwindow.SubmitResponse{})
		return
	}
	httpx.SendResponse(w, ld, downloadwindow.Submit(ctx, req))
}
