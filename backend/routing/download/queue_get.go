package routes_download

import (
	"aura/database"
	"aura/logging"
	"aura/utils/httpx"
	"net/http"
	"strconv"
)

type GetAllDownloadQueueItems_Response = database.DownloadQueuePage

// GetAllDownloadQueueItems godoc
// @Summary      Download Queue - Get Items
// @Description  Retrieve a page of the items in the download queue, the ones downloading first. Each item has its status (pending or processing). The response also has the jobs downloading now, the job that downloads next, and how many jobs each source added.
// @Tags         Download
// @Accept       json
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Param        limit   query     int     false  "Max jobs to return (default 20, -1 for all)"
// @Param        offset  query     int     false  "Offset for pagination (default 0)"
// @Param        source  query     string  false  "Only the jobs this source added, like auto_download or plex_refresh"
// @Param        search  query     string  false  "Only the jobs whose item, library, set title or set creator contains this"
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=GetAllDownloadQueueItems_Response}
// @Failure      500           {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/download/queue/item [get]
func GetAllDownloadQueueItems(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Download Queue - Get Items", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	limit := 20
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && (v > 0 || v == -1) {
		limit = v
	}
	offset := 0
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}

	page, Err := database.GetDownloadQueuePage(ctx, r.URL.Query().Get("source"), r.URL.Query().Get("search"), limit, offset)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, GetAllDownloadQueueItems_Response{})
		return
	}
	logAction.SetOutcomef("%d of %d jobs", len(page.Jobs), page.Total)
	httpx.SendResponse(w, ld, page)
}
