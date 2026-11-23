package mediux

import (
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// How long to wait before each retry, when MediUX gets too many requests
var tooManyRequestsWaits = []time.Duration{2 * time.Second, 5 * time.Second}

const maxTooManyRequestsWait = 15 * time.Second

func makeRequest(ctx context.Context, url string, method string, body []byte, isImageRequest bool) (resp *http.Response, respBody []byte, Err logging.LogErrorInfo) {
	headers := map[string]string{"Accept": "application/json"}
	if isImageRequest {
		headers["Accept"] = "image/*"
	}

	// The new MediUX hosts share one rate limit, and pause every request when MediUX is too busy
	newHost := strings.HasPrefix(url, ImagesURL) || strings.HasPrefix(url, APIURL)
	if until := pausedUntil(); newHost && !until.IsZero() {
		return nil, nil, logging.LogErrorInfo{
			Message: "MediUX asked aura to slow down",
			Help:    fmt.Sprintf("aura tries MediUX again after %s", until.Format(time.Kitchen)),
		}
	}

	// Make the HTTP request to MediUX, waiting and trying again when MediUX gets too many requests
	for attempt := 0; ; attempt++ {
		resp, respBody, Err = httpx.MakeHTTPRequest(ctx, url, method, headers, 60, body, "MediUX")
		if Err.Message != "" {
			return nil, nil, Err
		}
		if resp.StatusCode != http.StatusTooManyRequests || attempt == len(tooManyRequestsWaits) {
			break
		}
		if _, hasRetryAfter := retryAfter(resp); newHost && !hasRetryAfter {
			pauseUntil(time.Now().Add(floodPause))
			break
		}
		wait := tooManyRequestsWaits[attempt]
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds > 0 {
			wait = min(time.Duration(seconds)*time.Second, maxTooManyRequestsWait)
		}
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, nil, logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}
		}
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, nil, logging.LogErrorInfo{
			Message: "MediUX Server returned a non-success status code",
			Help:    "Check the response from the server for more details",
			Detail:  map[string]any{"status_code": resp.StatusCode, "error_body": string(respBody)},
		}
	}

	return resp, respBody, logging.LogErrorInfo{}
}
