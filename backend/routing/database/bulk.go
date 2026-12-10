package routes_db

import (
	"aura/database"
	"aura/logging"
	"aura/savedsets"
	"aura/tasks"
	"aura/utils/httpx"
	"net/http"
)

type bulkRequest struct {
	Action string           `json:"action"` // redownload, recheck, auto_download_on, auto_download_off, apply_labels_tags, notify_new_sets_on, notify_new_sets_off or delete
	Items  []savedsets.Item `json:"items"`
}

type bulkResponse struct {
	Task tasks.Task `json:"task"` // The action, follow it with the app's events stream. Its result is a savedsets.BulkResult.
}

// BulkEditSavedSets godoc
// @Summary      Bulk Edit Saved Sets
// @Description  Run a Bulk Edit action on saved items as one background task: redownload, recheck, auto_download_on, auto_download_off, apply_labels_tags, notify_new_sets_on, notify_new_sets_off or delete. Follow it with GET /api/events.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        req  body      bulkRequest  true  "The action and the saved items"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=bulkResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/bulk [post]
func BulkEditSavedSets(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Bulk Edit Saved Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req bulkRequest
	var response bulkResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Bulk Edit - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	task, err := savedsets.StartBulk(req.Action, req.Items)
	if err != nil {
		logAction.SetError("Could not start the Bulk Edit action", err.Error(), map[string]any{"action": req.Action, "items": len(req.Items)})
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}

type collectionsBulkRequest struct {
	Action      string                        `json:"action"` // recheck, redownload, upgrade, auto_download_on or auto_download_off
	Collections []database.SavedCollectionKey `json:"collections"`
}

// BulkEditSavedCollections godoc
// @Summary      Bulk Edit Saved Collections
// @Description  Run a Bulk Edit action on saved collections as one background task: recheck, redownload, upgrade, auto_download_on, auto_download_off or update_overview (sets the description on the media server to the TMDB collection's overview from MediUX). The task's result is a savedsets.CollectionsBulkResult. Follow it with GET /api/events.
// @Tags         Database
// @Accept       json
// @Produce      json
// @Param        req  body      collectionsBulkRequest  true  "The action and the saved collections"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=bulkResponse}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/db/collections/bulk [post]
func BulkEditSavedCollections(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Bulk Edit Saved Collections", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)

	var req collectionsBulkRequest
	var response bulkResponse
	if Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Bulk Edit - Decode Request Body"); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	task, err := savedsets.StartCollectionsBulk(req.Action, req.Collections)
	if err != nil {
		logAction.SetError("Could not start the Bulk Edit action", err.Error(), map[string]any{"action": req.Action, "collections": len(req.Collections)})
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Task = task
	httpx.SendResponse(w, ld, response)
}
