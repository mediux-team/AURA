package routes_mediux

import (
	"aura/logging"
	"aura/mediux"
	"aura/utils/httpx"
	"net/http"
)

// GetMediuxAccount godoc
// @Summary      Get the MediUX Account
// @Description  The MediUX account aura is signed in to, and the sign in code waiting for approval. aura only needs the account for the creators you follow and hide.
// @Tags         Mediux
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=mediux.AccountStatus}
// @Router       /api/mediux/account [get]
func GetMediuxAccount(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Get MediUX Account", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)
	status := mediux.GetAccountStatus(ctx)
	switch {
	case status.Pending != nil:
		logAction.SetOutcome("waiting for the sign in to be approved")
	case status.Connected:
		logAction.SetOutcome("signed in as " + status.Username)
	case status.NeedsReconnect:
		logAction.SetOutcome("needs to sign in again")
	default:
		logAction.SetOutcome("not signed in")
	}
	httpx.SendResponse(w, ld, status)
}

// StartMediuxSignIn godoc
// @Summary      Sign In to MediUX
// @Description  Gets a code from MediUX to approve aura on the MediUX site. aura waits for the approval in the background, get the account to see when it's done.
// @Tags         Mediux
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=mediux.AccountStatus}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediux/account/sign-in [post]
func StartMediuxSignIn(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Start MediUX Sign In", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	status, _ := mediux.StartSignIn(ctx)
	httpx.SendResponse(w, ld, status)
}

// SignOutOfMediux godoc
// @Summary      Sign Out of MediUX
// @Description  Stops a sign in that's waiting, and signs aura out of the MediUX account.
// @Tags         Mediux
// @Produce      json
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=mediux.AccountStatus}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/mediux/account [delete]
func SignOutOfMediux(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Sign Out of MediUX", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	if Err := mediux.SignOut(ctx); Err.Message != "" {
		httpx.SendResponse(w, ld, mediux.AccountStatus{})
		return
	}
	httpx.SendResponse(w, ld, mediux.GetAccountStatus(ctx))
}
