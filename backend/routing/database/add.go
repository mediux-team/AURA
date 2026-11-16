package routes_db

import (
	downloadwindow "aura/download/window"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
)

type addItemRequest struct {
	Complete                  bool                     `json:"complete"`
	MediaItem                 models.MediaItem         `json:"media_item"`
	PosterSet                 models.DBPosterSetDetail `json:"poster_set"`
	AddToDBOnly               bool                     `json:"add_to_db_only"` // If true, the item will be added to the database but not have any labels or tags applied. This is for users who want to manage labels and tags manually.
	AutoAddNewCollectionItems bool                     `json:"auto_add_new_collection_items"`
	DownloadedImageIDs        []string                 `json:"downloaded_image_ids,omitempty"` // Images the download window downloaded, for the statistics
	FailedImages              int                      `json:"failed_images,omitempty"`        // Images the download window couldn't download
}

type addItemResponse struct {
	SavedItem models.DBSavedItem `json:"saved_item"`
}

// AddItem godoc
// @Summary      Add Item To Database
// @Description  Add a Media Item and Poster Set to the database. If the item already exists, it will be updated with the new Media Item and Poster Set information.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        req  body      addItemRequest  true  "Add Item Request"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200           {object}  httpx.JSONResponse{data=addItemResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db [post]
func AddNewItemToDB(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Add Item To Database", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req addItemRequest
	var response addItemResponse

	Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Add Item To Database - Decode Request Body")
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	logAction.AppendResult("complete", req.Complete)

	savedItem, Err := downloadwindow.Save(ctx, downloadwindow.SaveRequest{
		MediaItem:                 req.MediaItem,
		PosterSet:                 req.PosterSet,
		AddToDBOnly:               req.AddToDBOnly,
		AutoAddNewCollectionItems: req.AutoAddNewCollectionItems,
		DownloadedImageIDs:        req.DownloadedImageIDs,
		FailedImages:              req.FailedImages,
		Complete:                  req.Complete,
	})
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		httpx.SendResponse(w, ld, response)
		return
	}
	response.SavedItem = savedItem
	httpx.SendResponse(w, ld, response)
}
