package mediux

import (
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"net/http"
	"time"
)

func makeRequest(ctx context.Context, url string, method string, body []byte, isImageRequest bool) (resp *http.Response, respBody []byte, Err logging.LogErrorInfo) {
	headers := map[string]string{"Accept": "application/json"}
	if isImageRequest {
		headers["Accept"] = "image/*"
	}

	// Every request waits as long as MediUX asks, this one tries once more
	for attempt := 0; ; attempt++ {
		if Err := waitForPause(ctx); Err.Message != "" {
			return nil, nil, Err
		}
		resp, respBody, Err = httpx.MakeHTTPRequest(ctx, url, method, headers, 60, body, "MediUX")
		if Err.Message != "" {
			return nil, nil, Err
		}
		if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode != http.StatusServiceUnavailable {
			break
		}
		if until := slowDown(resp); attempt > 0 || time.Until(until) > maxRetryAfterWait {
			return nil, nil, slowDownError(until)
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
