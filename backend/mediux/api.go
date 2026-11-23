package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// The new MediUX API and image hosts, set in tests
var (
	APIURL    = "https://api-next.mediux.io" // The preview, until the new API is live
	ImagesURL = "https://img.mediux.io"
	SiteURL   = "https://preview.mediux.io" // The MediUX site aura links to, the preview until it's live
)

// How long to wait when MediUX is too busy and doesn't say how long
const floodPause = 10 * time.Minute

// The longest Retry-After a request waits for, longer ones pause every request instead
const maxRetryAfterWait = 60 * time.Second

// How many responses are kept to read again with If-None-Match
const maxCachedResponses = 5000

// apiError is the error MediUX sends with a failed request
type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Docs    string `json:"docs"`
}

type apiEnvelope struct {
	Data  json.RawMessage `json:"data"`
	Meta  json.RawMessage `json:"meta"`
	Error *apiError       `json:"error"`
}

type cachedResponse struct {
	etag string
	body []byte
}

var responseCache = struct {
	sync.Mutex
	entries map[string]cachedResponse
}{entries: map[string]cachedResponse{}}

// When MediUX asked aura to stop for a while, requests fail until then
var paused = struct {
	sync.Mutex
	until time.Time
}{}

// getAPI reads a public MediUX API path into data, and meta when given. It returns the HTTP status.
func getAPI(ctx context.Context, apiPath string, data any, meta any) (status int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: GET %s", apiPath), logging.LevelTrace)
	defer logAction.Complete()

	body, status, Err := getAPIBody(ctx, apiPath)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return status, *logAction.Error
	}

	if Err := decodeAPIResponse(apiPath, body, data, meta); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return status, *logAction.Error
	}
	return status, logging.LogErrorInfo{}
}

// decodeAPIResponse reads a response's data into data, and its meta into meta when given
func decodeAPIResponse(apiPath string, body []byte, data any, meta any) logging.LogErrorInfo {
	var envelope apiEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return logging.LogErrorInfo{Message: "Failed to read the MediUX response", Help: "MediUX may have changed its response",
			Detail: map[string]any{"error": err.Error(), "path": apiPath}}
	}
	if data != nil {
		if err := json.Unmarshal(envelope.Data, data); err != nil {
			return logging.LogErrorInfo{Message: "Failed to read the MediUX response data", Help: "MediUX may have changed its response",
				Detail: map[string]any{"error": err.Error(), "path": apiPath}}
		}
	}
	if meta != nil && len(envelope.Meta) > 0 {
		if err := json.Unmarshal(envelope.Meta, meta); err != nil {
			return logging.LogErrorInfo{Message: "Failed to read the MediUX response meta", Help: "MediUX may have changed its response",
				Detail: map[string]any{"error": err.Error(), "path": apiPath}}
		}
	}
	return logging.LogErrorInfo{}
}

// getAPIBody gets a path's body, from the cache when MediUX says it hasn't changed
func getAPIBody(ctx context.Context, apiPath string) (body []byte, status int, Err logging.LogErrorInfo) {
	if until := pausedUntil(); !until.IsZero() {
		return nil, http.StatusTooManyRequests, logging.LogErrorInfo{
			Message: "MediUX asked aura to slow down",
			Help:    fmt.Sprintf("aura tries MediUX again after %s", until.Format(time.Kitchen)),
		}
	}

	responseCache.Lock()
	cached, isCached := responseCache.entries[apiPath]
	responseCache.Unlock()

	for attempt := 0; ; attempt++ {
		headers := map[string]string{
			"Accept":     "application/json",
			"User-Agent": "aura/" + config.AppVersion,
		}
		if isCached {
			headers["If-None-Match"] = cached.etag
		}

		resp, respBody, Err := httpx.MakeHTTPRequest(ctx, APIURL+apiPath, http.MethodGet, headers, 60, nil, "MediUX")
		if Err.Message != "" {
			return nil, 0, Err
		}
		status = resp.StatusCode

		switch {
		case status == http.StatusNotModified && isCached:
			return cached.body, http.StatusOK, logging.LogErrorInfo{}
		case status >= 200 && status < 300:
			if etag := resp.Header.Get("ETag"); etag != "" {
				cacheResponse(apiPath, etag, respBody)
			}
			return respBody, status, logging.LogErrorInfo{}
		case status == http.StatusTooManyRequests:
			wait, hasRetryAfter := retryAfter(resp)
			if hasRetryAfter && wait <= maxRetryAfterWait && attempt == 0 {
				select {
				case <-time.After(wait):
					continue
				case <-ctx.Done():
					return nil, status, logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
				}
			}
			if !hasRetryAfter {
				wait = floodPause
			}
			pauseUntil(time.Now().Add(wait))
			return nil, status, logging.LogErrorInfo{
				Message: "MediUX asked aura to slow down",
				Help:    fmt.Sprintf("aura tries MediUX again after %s", time.Now().Add(wait).Format(time.Kitchen)),
				Detail:  map[string]any{"path": apiPath},
			}
		default:
			return nil, status, apiErrorInfo(apiPath, status, respBody)
		}
	}
}

// apiErrorInfo describes a failed request, with MediUX's error code
func apiErrorInfo(apiPath string, status int, body []byte) logging.LogErrorInfo {
	var envelope apiEnvelope
	_ = json.Unmarshal(body, &envelope)
	info := logging.LogErrorInfo{
		Message: fmt.Sprintf("MediUX returned %d", status),
		Help:    "Check the response from MediUX for more details",
		Detail:  map[string]any{"path": apiPath, "status_code": status},
	}
	if envelope.Error != nil {
		info.Message = "MediUX: " + envelope.Error.Message
		info.Detail["code"] = envelope.Error.Code
	}
	switch status {
	case http.StatusNotFound:
		info.Help = "It isn't on MediUX, or is no longer public"
	case http.StatusGone:
		info.Help = "It was removed from MediUX"
	}
	return info
}

// retryAfter is how long MediUX asked to wait, in seconds
func retryAfter(resp *http.Response) (time.Duration, bool) {
	seconds, err := strconv.Atoi(resp.Header.Get("Retry-After"))
	if err != nil || seconds < 0 {
		return 0, false
	}
	return time.Duration(seconds) * time.Second, true
}

func pausedUntil() time.Time {
	paused.Lock()
	defer paused.Unlock()
	if time.Now().After(paused.until) {
		return time.Time{}
	}
	return paused.until
}

func pauseUntil(until time.Time) {
	paused.Lock()
	defer paused.Unlock()
	if until.After(paused.until) {
		paused.until = until
	}
}

func cacheResponse(apiPath, etag string, body []byte) {
	responseCache.Lock()
	defer responseCache.Unlock()
	if len(responseCache.entries) >= maxCachedResponses {
		// Make room by dropping any entry
		for key := range responseCache.entries {
			delete(responseCache.entries, key)
			break
		}
	}
	responseCache.entries[apiPath] = cachedResponse{etag: etag, body: body}
}
