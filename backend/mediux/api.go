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
	"strings"
	"sync"
	"time"
)

// The MediUX URLs
var (
	APIURL    = "https://api.mediux.io" // The MediUX API host
	ImagesURL = "https://img.mediux.io" // The MediUX image host
	SiteURL   = "https://mediux.io"     // The MediUX site
)

// How long to wait after a 429 that doesn't say how long
const floodPause = 10 * time.Minute

// How long to wait after a 503 that doesn't say how long
const busyPause = 30 * time.Second

// The shortest wait before asking MediUX again
const minRetryWait = time.Second

// The longest pause a request waits out, during longer ones requests fail
const maxRetryAfterWait = 60 * time.Second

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

// When MediUX asked aura to stop for a while, requests fail until then
var paused = struct {
	sync.Mutex
	until time.Time
}{}

// getAPI reads a public MediUX API path into data, and meta when given. It returns the HTTP status.
func getAPI(ctx context.Context, apiPath string, data any, meta any) (status int, Err logging.LogErrorInfo) {
	return getAPIVersion(ctx, apiPath, "", data, meta)
}

// getAPIVersion is getAPI for an index chunk, whose kept copy is used without asking MediUX while its updatedAt is the same
func getAPIVersion(ctx context.Context, apiPath, version string, data any, meta any) (status int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: GET %s", apiPath), logging.LevelTrace)
	defer logAction.Complete()

	body, status, source, Err := getAPIBody(ctx, apiPath, version)
	if Err.Message != "" {
		failStep(logAction, Err)
		return status, Err
	}
	logAction.SetOutcome(source)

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

// getAPIBody gets a path's body, from the kept copy when MediUX says it hasn't changed.
// With a version, a kept copy of the same version is used without asking MediUX.
// source says where the body came from: the kept copy, MediUX saying it's not modified, or fetched.
func getAPIBody(ctx context.Context, apiPath, version string) (body []byte, status int, source string, Err logging.LogErrorInfo) {
	// MediUX didn't have it a little while ago
	if status, Err, found := knownMiss(apiPath); found {
		return nil, status, "", Err
	}

	cached, isCached := cachedFor(ctx, apiPath)
	// MediUX was already asked for it during this run
	if isCached && askedThisRun(ctx, apiPath) {
		markUsed(apiPath)
		return cached.body, http.StatusOK, sourceKeptThisRun, logging.LogErrorInfo{}
	}
	// A background job uses a title's kept copy while the title index says it hasn't changed
	if version == "" && isCached && reusesUnchanged(ctx) {
		if stamp := titleVersion(apiPath, cached.body); stamp != "" && stamp == cached.version {
			markUsed(apiPath)
			return cached.body, http.StatusOK, sourceKeptTitleIndex, logging.LogErrorInfo{}
		}
	}
	if isCached && version != "" && cached.version == version {
		markUsed(apiPath)
		return cached.body, http.StatusOK, sourceKeptIndex, logging.LogErrorInfo{}
	}

	// Callers asking for the same path at once share one request
	result := shareRequest(ctx, apiPath, version, func(ctx context.Context) fetchResult {
		body, status, source, Err := fetchAPIBody(ctx, apiPath, version)
		return fetchResult{body: body, status: status, source: source, Err: Err}
	})
	if result.Err.Message == "" {
		markAskedThisRun(ctx, apiPath)
	}
	return result.body, result.status, result.source, result.Err
}

// Where a MediUX response came from, said by its step
const (
	sourceKeptThisRun    = "kept copy, already asked this run"
	sourceKeptTitleIndex = "kept copy, unchanged in the title index"
	sourceKeptIndex      = "kept copy, unchanged in the index"
	sourceNotModified    = "not modified"
	sourceFetched        = "fetched"
)

// fetchAPIBody asks MediUX for a path, with the kept copy's ETag so MediUX can answer that it hasn't changed
func fetchAPIBody(ctx context.Context, apiPath, version string) (body []byte, status int, source string, Err logging.LogErrorInfo) {
	cached, isCached := cachedFor(ctx, apiPath)
	for attempt := 0; ; attempt++ {
		if Err := waitForPause(ctx); Err.Message != "" {
			return nil, http.StatusTooManyRequests, "", Err
		}
		headers := map[string]string{
			"Accept":     "application/json",
			"User-Agent": "aura/" + config.AppVersion,
		}
		if isCached {
			headers["If-None-Match"] = cached.etag
		}

		resp, respBody, Err := httpx.MakeHTTPRequest(ctx, APIURL+apiPath, http.MethodGet, headers, 60, nil, "MediUX")
		if Err.Message != "" {
			return nil, 0, "", Err
		}
		status = resp.StatusCode

		switch {
		case status == http.StatusNotModified && isCached:
			// Stamped with the index chunk's updatedAt, or the title's date in the title index
			stamp := version
			if stamp == "" {
				stamp = titleVersion(apiPath, cached.body)
			}
			if cached.version != stamp {
				cached.version = stamp
				cacheResponse(apiPath, cached)
			} else {
				markUsed(apiPath)
			}
			return cached.body, http.StatusOK, sourceNotModified, logging.LogErrorInfo{}
		case status >= 200 && status < 300:
			if etag := resp.Header.Get("ETag"); etag != "" {
				stamp := version
				if stamp == "" {
					stamp = titleVersion(apiPath, respBody)
				}
				cacheResponse(apiPath, cachedResponse{etag: etag, body: respBody, version: stamp})
			}
			return respBody, status, fmt.Sprintf("%s %s", sourceFetched, logging.FormatBytes(int64(len(respBody)))), logging.LogErrorInfo{}
		case status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable:
			// Every request waits as long as MediUX asks, this one tries once more
			until := slowDown(resp)
			if attempt == 0 && time.Until(until) <= maxRetryAfterWait {
				continue
			}
			return nil, status, "", slowDownError(until)
		default:
			Err := apiErrorInfo(apiPath, status, respBody)
			// Not asked for again for a while
			if isMiss(status) {
				rememberMiss(apiPath, status, Err)
			}
			return nil, status, "", Err
		}
	}
}

// IsNotFound is whether MediUX said it doesn't have it, like a set that was removed
func IsNotFound(Err logging.LogErrorInfo) bool {
	status, _ := Err.Detail["status_code"].(int)
	return status == http.StatusNotFound || status == http.StatusGone
}

// failStep says the step failed. Something MediUX doesn't have isn't an error here, like a title without sets.
// The caller says what it means.
func failStep(step *logging.LogAction, Err logging.LogErrorInfo) {
	if IsNotFound(Err) {
		step.SetOutcome("not on MediUX")
		return
	}
	step.SetErrorFromInfo(Err)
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
	case http.StatusBadRequest:
		if strings.HasPrefix(apiPath, "/users/") {
			info.Help = "Usernames from the old MediUX site, like ones with dots, may not be on the new site"
		}
	}
	return info
}

// retryAfter is how long MediUX asked to wait, in seconds or until a date
func retryAfter(resp *http.Response) (time.Duration, bool) {
	value := resp.Header.Get("Retry-After")
	if seconds, err := strconv.Atoi(value); err == nil && seconds >= 0 {
		return max(time.Duration(seconds)*time.Second, minRetryWait), true
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(time.Until(date), minRetryWait), true
	}
	return 0, false
}

// slowDown pauses every MediUX request for as long as a 429 or 503 asks, and returns when they start again
func slowDown(resp *http.Response) time.Time {
	wait, found := retryAfter(resp)
	switch {
	case found:
	case resp.StatusCode == http.StatusServiceUnavailable:
		wait = busyPause
	default:
		wait = floodPause
	}
	pauseUntil(time.Now().Add(wait))
	return pausedUntil()
}

// waitForPause waits out a short pause, a long one fails the request
func waitForPause(ctx context.Context) logging.LogErrorInfo {
	for {
		until := pausedUntil()
		if until.IsZero() {
			return logging.LogErrorInfo{}
		}
		if time.Until(until) > maxRetryAfterWait {
			return slowDownError(until)
		}
		select {
		case <-time.After(time.Until(until)):
		case <-ctx.Done():
			return logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
		}
	}
}

// slowDownError is the error while MediUX asks aura to wait
func slowDownError(until time.Time) logging.LogErrorInfo {
	return logging.LogErrorInfo{
		Message: "MediUX asked aura to slow down",
		Help:    fmt.Sprintf("aura tries MediUX again after %s", until.Format(time.Kitchen)),
	}
}

// PausedUntil is when aura asks MediUX again after it asked aura to slow down, zero when it isn't waiting
func PausedUntil() time.Time {
	return pausedUntil()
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
