package routes_download

import (
	"aura/logging"
	"aura/mediaserver"
	"aura/models"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"
)

type downloadImagesForMediaItemRequest struct {
	MediaItem models.MediaItem   `json:"media_item"`
	Images    []models.ImageFile `json:"images"` // Applied in order
}

type downloadImagesForMediaItemResponse struct {
	Task tasks.Task `json:"task"` // Follow it with the app's events stream. Its result has each image's result.
}

// DownloadImagesForMediaItem godoc
// @Summary      Download Images for a Media Item (Background Task)
// @Description  Download images and apply them to a media item, without saving a set, as one background task, like a manual import. Follow it with GET /api/events.
// @Tags         Download
// @Accept       json
// @Produce      json
// @Param        req  body      downloadImagesForMediaItemRequest  true  "The item and its images"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=downloadImagesForMediaItemResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/download/image/item/batch [post]
func DownloadImagesForMediaItem(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Download Images (Background Task)", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req downloadImagesForMediaItemRequest
	var response downloadImagesForMediaItemResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Download Images - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	task, err := mediaserver.StartApplyImages(req.MediaItem, req.Images)
	if err != nil {
		logAction.SetError("Could not download the images", err.Error(), map[string]any{"title": req.MediaItem.Title})
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
