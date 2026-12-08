package mediux

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// The app aura signs in to MediUX as
const ClientID = "H7VBpWvsKYOcRZwQqoHbQqPhgOCYk5x7"

// What aura asks to see on the MediUX account
const accountScopes = "relationships:read offline_access"

// The access token is refreshed this long before it runs out
const refreshEarly = time.Minute

// The soonest aura checks again if the user approved it, set in tests
var minPollInterval = 5 * time.Second

type deviceCodeResponse struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	ExpiresIn               int    `json:"expires_in"`
	Interval                int    `json:"interval"`
}

type tokenResponse struct {
	AccessToken      string `json:"access_token"`
	RefreshToken     string `json:"refresh_token"`
	ExpiresIn        int    `json:"expires_in"`
	Scope            string `json:"scope"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

type apiAccount struct {
	ID       string    `json:"id"`
	Username string    `json:"username"`
	Avatar   *apiImage `json:"avatar"`
	Scopes   []string  `json:"scopes"`
}

// AccountStatus is the MediUX account aura is signed in to, or the sign in waiting for the user
type AccountStatus struct {
	Connected      bool           `json:"connected"`
	Username       string         `json:"username,omitempty"`
	AvatarID       string         `json:"avatar_id,omitempty"`
	ConnectedAt    *time.Time     `json:"connected_at,omitempty"`
	NeedsReconnect bool           `json:"needs_reconnect"` // MediUX stopped taking aura's sign in
	Pending        *PendingSignIn `json:"pending,omitempty"`
	Error          string         `json:"error,omitempty"` // Why the last sign in failed
}

// PendingSignIn is the code the user approves on MediUX
type PendingSignIn struct {
	UserCode                string    `json:"user_code"`
	VerificationURI         string    `json:"verification_uri"`
	VerificationURIComplete string    `json:"verification_uri_complete"`
	ExpiresAt               time.Time `json:"expires_at"`
}

var signIn = struct {
	sync.Mutex
	pending   *PendingSignIn
	stop      context.CancelFunc
	lastError string
}{}

// tokenMu lets one refresh happen at a time, MediUX signs aura out when an old refresh token is used again
var tokenMu sync.Mutex

// Set in tests
var (
	getConnection    = database.GetMediuxConnection
	saveConnection   = database.SaveMediuxConnection
	deleteConnection = database.DeleteMediuxConnection
)

// StartSignIn asks MediUX for a code for the user to approve, and waits for the approval in the background
func StartSignIn(ctx context.Context) (AccountStatus, logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Starting MediUX Sign In", logging.LevelInfo)
	defer logAction.Complete()

	var code deviceCodeResponse
	if Err := postAuth(ctx, "/api/auth/device/code", url.Values{
		"client_id": {ClientID},
		"scope":     {accountScopes},
		"resource":  {APIURL},
	}, &code); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return AccountStatus{}, *logAction.Error
	}
	if code.DeviceCode == "" || code.UserCode == "" {
		logAction.SetError("MediUX didn't send a sign in code", "Try again later", nil)
		return AccountStatus{}, *logAction.Error
	}

	pending := &PendingSignIn{
		UserCode:                code.UserCode,
		VerificationURI:         code.VerificationURI,
		VerificationURIComplete: code.VerificationURIComplete,
		ExpiresAt:               time.Now().Add(time.Duration(code.ExpiresIn) * time.Second),
	}
	pollCtx, stop := context.WithDeadline(context.Background(), pending.ExpiresAt)
	signIn.Lock()
	if signIn.stop != nil {
		signIn.stop()
	}
	signIn.pending, signIn.stop, signIn.lastError = pending, stop, ""
	signIn.Unlock()

	go waitForApproval(pollCtx, code, pending)
	return GetAccountStatus(ctx), logging.LogErrorInfo{}
}

// waitForApproval checks with MediUX until the user approves or denies the code, or it runs out
func waitForApproval(ctx context.Context, code deviceCodeResponse, pending *PendingSignIn) {
	ctx, ld := logging.CreateLoggingContext(ctx, "MediUX Sign In")
	logAction := ld.AddAction("Waiting for the MediUX Sign In", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()

	interval := max(time.Duration(code.Interval)*time.Second, minPollInterval)
	for {
		select {
		case <-ctx.Done():
			finishSignIn(pending, "The code ran out before it was approved, sign in again")
			logAction.AppendResult("result", "expired")
			return
		case <-time.After(interval):
		}

		var token tokenResponse
		Err := postAuth(ctx, "/api/auth/oauth2/token", url.Values{
			"grant_type":  {"urn:ietf:params:oauth:grant-type:device_code"},
			"device_code": {code.DeviceCode},
			"client_id":   {ClientID},
			"resource":    {APIURL},
		}, &token)
		switch token.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			interval += 5 * time.Second
			continue
		case "access_denied":
			finishSignIn(pending, "aura wasn't approved on MediUX")
			logAction.AppendResult("result", "denied")
			return
		case "expired_token":
			finishSignIn(pending, "The code ran out before it was approved, sign in again")
			logAction.AppendResult("result", "expired")
			return
		}
		if Err.Message != "" {
			// A request that didn't reach MediUX is tried again
			if token.Error == "" && Err.Detail["status_code"] == nil {
				continue
			}
			finishSignIn(pending, Err.Message)
			logAction.SetErrorFromInfo(Err)
			return
		}

		Err = connectAccount(ctx, token)
		if Err.Message != "" {
			finishSignIn(pending, Err.Message)
			logAction.SetErrorFromInfo(Err)
			return
		}
		finishSignIn(pending, "")
		logAction.AppendResult("result", "connected")
		return
	}
}

// finishSignIn ends the sign in, unless a newer one started
func finishSignIn(pending *PendingSignIn, failure string) {
	signIn.Lock()
	defer signIn.Unlock()
	if signIn.pending != pending {
		return
	}
	signIn.pending, signIn.lastError = nil, failure
	if signIn.stop != nil {
		signIn.stop()
		signIn.stop = nil
	}
}

// connectAccount saves the tokens with the account they're for
func connectAccount(ctx context.Context, token tokenResponse) logging.LogErrorInfo {
	if token.AccessToken == "" {
		return logging.LogErrorInfo{Message: "MediUX didn't send a token", Help: "Sign in again"}
	}
	var account apiAccount
	if _, Err := accountRequest(ctx, http.MethodGet, "/account", token.AccessToken, &account, nil); Err.Message != "" {
		return Err
	}
	connection := database.MediuxConnection{
		UserID:        account.ID,
		Username:      account.Username,
		Scopes:        strings.Join(account.Scopes, " "),
		AccessToken:   token.AccessToken,
		AccessExpires: expiresAt(token),
		RefreshToken:  token.RefreshToken,
		ConnectedAt:   time.Now(),
	}
	if account.Avatar != nil {
		connection.AvatarID = account.Avatar.ID
	}

	tokenMu.Lock()
	defer tokenMu.Unlock()
	if Err := saveConnection(ctx, connection); Err.Message != "" {
		return Err
	}
	clearFollowedAndHidden()
	go SignInChanged()
	logging.Event(ctx, logging.LevelInfo, "Signed in to MediUX", map[string]any{"username": account.Username})
	return logging.LogErrorInfo{}
}

// GetAccountStatus is the MediUX account aura is signed in to, and the sign in waiting for the user
func GetAccountStatus(ctx context.Context) AccountStatus {
	status := AccountStatus{}
	if connection, found, Err := getConnection(ctx); Err.Message == "" && found {
		connectedAt := connection.ConnectedAt
		status.Connected = !connection.NeedsReconnect
		status.NeedsReconnect = connection.NeedsReconnect
		status.Username, status.AvatarID, status.ConnectedAt = connection.Username, connection.AvatarID, &connectedAt
	}
	signIn.Lock()
	defer signIn.Unlock()
	if signIn.pending != nil {
		pending := *signIn.pending
		status.Pending = &pending
	}
	status.Error = signIn.lastError
	return status
}

// SignOut stops a sign in that's waiting, and signs aura out of MediUX
func SignOut(ctx context.Context) logging.LogErrorInfo {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Signing Out of MediUX", logging.LevelInfo)
	defer logAction.Complete()

	signIn.Lock()
	if signIn.stop != nil {
		signIn.stop()
	}
	signIn.pending, signIn.stop, signIn.lastError = nil, nil, ""
	signIn.Unlock()

	tokenMu.Lock()
	defer tokenMu.Unlock()
	connection, found, Err := getConnection(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return *logAction.Error
	}
	if !found {
		return logging.LogErrorInfo{}
	}
	// MediUX forgets the sign in, aura signs out even when it can't reach MediUX
	if connection.RefreshToken != "" {
		if Err := postAuth(ctx, "/api/auth/oauth2/revoke", url.Values{
			"token":           {connection.RefreshToken},
			"token_type_hint": {"refresh_token"},
			"client_id":       {ClientID},
		}, nil); Err.Message != "" {
			logAction.AppendWarning("revoke", Err.Message)
		}
	}
	if Err := deleteConnection(ctx); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return *logAction.Error
	}
	clearFollowedAndHidden()
	go SignInChanged()
	return logging.LogErrorInfo{}
}

// SignInChanged runs after aura signs in to MediUX, signs out, or MediUX signs aura out. Set by the jobs.
var SignInChanged = func() {}

// IsSignedIn is whether aura has a MediUX sign in that MediUX still takes
func IsSignedIn(ctx context.Context) bool {
	connection, found, Err := getConnection(ctx)
	return Err.Message == "" && found && !connection.NeedsReconnect
}

// KeepSignedIn refreshes the sign in, so it doesn't run out while aura isn't using it. signedIn is false without an account.
func KeepSignedIn(ctx context.Context) (signedIn bool, Err logging.LogErrorInfo) {
	_, signedIn, Err = accessToken(ctx, true)
	return signedIn, Err
}

// accessToken is a working access token for the account, refreshed when it runs out. signedIn is false without an account.
func accessToken(ctx context.Context, forceRefresh bool) (token string, signedIn bool, Err logging.LogErrorInfo) {
	tokenMu.Lock()
	defer tokenMu.Unlock()

	connection, found, Err := getConnection(ctx)
	if Err.Message != "" || !found || connection.NeedsReconnect {
		return "", false, Err
	}
	if !forceRefresh && connection.AccessToken != "" && time.Until(connection.AccessExpires) > refreshEarly {
		return connection.AccessToken, true, logging.LogErrorInfo{}
	}

	ctx, logAction := logging.AddSubActionToContext(ctx, "Refreshing the MediUX Sign In", logging.LevelDebug)
	defer logAction.Complete()
	var refreshed tokenResponse
	Err = postAuth(ctx, "/api/auth/oauth2/token", url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {connection.RefreshToken},
		"client_id":     {ClientID},
		"resource":      {APIURL},
	}, &refreshed)
	if Err.Message != "" {
		// MediUX doesn't take the refresh token any more, the user has to sign in again. It isn't tried again.
		status, _ := Err.Detail["status_code"].(int)
		if refreshed.Error == "invalid_grant" || refreshed.Error == "invalid_client" || connection.RefreshToken == "" ||
			status == http.StatusBadRequest || status == http.StatusUnauthorized {
			connection.NeedsReconnect = true
			_ = saveConnection(ctx, connection)
			go SignInChanged()
			logAction.SetError("MediUX signed aura out", "Sign in to MediUX again in Settings", map[string]any{"error": refreshed.Error})
			return "", true, *logAction.Error
		}
		logAction.SetErrorFromInfo(Err)
		return "", true, *logAction.Error
	}

	connection.AccessToken, connection.AccessExpires = refreshed.AccessToken, expiresAt(refreshed)
	// The refresh token changes with each use
	if refreshed.RefreshToken != "" {
		connection.RefreshToken = refreshed.RefreshToken
	}
	if Err := saveConnection(ctx, connection); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return "", true, *logAction.Error
	}
	logAction.SetOutcomef("refreshed, good until %s", connection.AccessExpires.Local().Format("15:04"))
	return connection.AccessToken, true, logging.LogErrorInfo{}
}

// getAccountAPI reads a path that needs the account into data, and meta when given. signedIn is false without an account.
func getAccountAPI(ctx context.Context, apiPath string, data any, meta any) (signedIn bool, Err logging.LogErrorInfo) {
	token, signedIn, Err := accessToken(ctx, false)
	if Err.Message != "" || !signedIn {
		return signedIn, Err
	}
	status, Err := accountRequest(ctx, http.MethodGet, apiPath, token, data, meta)
	// MediUX may have ended the token early
	if status == http.StatusUnauthorized {
		if token, _, Err = accessToken(ctx, true); Err.Message != "" {
			return true, Err
		}
		_, Err = accountRequest(ctx, http.MethodGet, apiPath, token, data, meta)
	}
	return true, Err
}

// accountRequest sends a request with the access token. Responses for the account aren't cached.
func accountRequest(ctx context.Context, method, apiPath, token string, data any, meta any) (status int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: %s %s", method, apiPath), logging.LevelTrace)
	defer logAction.Complete()

	if Err := waitForPause(ctx); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return http.StatusTooManyRequests, *logAction.Error
	}
	resp, body, Err := httpx.MakeHTTPRequest(ctx, APIURL+apiPath, method, map[string]string{
		"Accept":        "application/json",
		"User-Agent":    "aura/" + config.AppVersion,
		"Authorization": "Bearer " + token,
	}, 60, nil, "MediUX")
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return 0, *logAction.Error
	}
	// Not tried again, but every request waits as long as MediUX asks
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		logAction.SetErrorFromInfo(slowDownError(slowDown(resp)))
		return resp.StatusCode, *logAction.Error
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		Err = apiErrorInfo(apiPath, resp.StatusCode, body)
		if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
			Err.Help = "Sign in to MediUX again in Settings"
		}
		logAction.SetErrorFromInfo(Err)
		return resp.StatusCode, *logAction.Error
	}
	if Err := decodeAPIResponse(apiPath, body, data, meta); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return resp.StatusCode, *logAction.Error
	}
	return resp.StatusCode, logging.LogErrorInfo{}
}

// postAuth posts a form to MediUX's sign in routes and reads the reply into out. An OAuth error is read into out too.
func postAuth(ctx context.Context, authPath string, form url.Values, out any) logging.LogErrorInfo {
	resp, body, Err := httpx.MakeHTTPRequest(ctx, APIURL+authPath, http.MethodPost, map[string]string{
		"Accept":       "application/json",
		"Content-Type": "application/x-www-form-urlencoded",
		"User-Agent":   "aura/" + config.AppVersion,
	}, 30, []byte(form.Encode()), "MediUX")
	if Err.Message != "" {
		return Err
	}
	if out != nil && len(body) > 0 {
		// The reply may come in the API's envelope
		var envelope apiEnvelope
		if json.Unmarshal(body, &envelope) == nil && len(envelope.Data) > 0 && string(envelope.Data) != "null" {
			body = envelope.Data
		}
		_ = json.Unmarshal(body, out)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		info := apiErrorInfo(authPath, resp.StatusCode, body)
		var oauthErr tokenResponse
		if json.Unmarshal(body, &oauthErr) == nil && oauthErr.Error != "" {
			info.Message = "MediUX: " + oauthErr.Error
			if oauthErr.ErrorDescription != "" {
				info.Message = "MediUX: " + oauthErr.ErrorDescription
			}
			info.Detail["code"] = oauthErr.Error
		}
		info.Help = "Sign in to MediUX again"
		return info
	}
	return logging.LogErrorInfo{}
}

func expiresAt(token tokenResponse) time.Time {
	if token.ExpiresIn <= 0 {
		return time.Now().Add(time.Hour)
	}
	return time.Now().Add(time.Duration(token.ExpiresIn) * time.Second)
}
