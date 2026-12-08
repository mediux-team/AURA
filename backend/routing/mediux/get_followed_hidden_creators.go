package routes_mediux

import (
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/utils/httpx"
	"net/http"
)

type GetFollowedAndHiddenCreators_Response struct {
	Creators []models.MediuxCreatorInfo `json:"creators"`
}

// GetFollowedAndHiddenCreators godoc
// @Summary      Get Followed and Hidden MediUX Creators
// @Description  The MediUX creators you follow or hide, with their username, avatar and whether they are followed or hidden. The list is kept for 5 minutes.
// @Tags         Mediux
// @Accept       json
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success	  200  {object}  httpx.JSONResponse{data=GetFollowedAndHiddenCreators_Response}
// @Failure	  500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediux/creators/follow-hide [get]
func GetFollowedAndHiddenCreators(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get Followed and Hidden MediUX Creators", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var response GetFollowedAndHiddenCreators_Response
	creators, Err := mediux.GetFollowedAndHiddenCreators(ctx)
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Creators = creators
	logAction.SetOutcomef("%d creators", len(creators))

	httpx.SendResponse(w, ld, response)
}
