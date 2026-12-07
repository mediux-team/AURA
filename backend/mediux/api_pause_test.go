package mediux

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// pauseServer answers with the statuses in order, then 200, and points the API and image hosts at it
func pauseServer(t *testing.T, retryAfter string, statuses ...int) *atomic.Int32 {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := int(requests.Add(1))
		if n <= len(statuses) {
			if retryAfter != "" {
				w.Header().Set("Retry-After", retryAfter)
			}
			w.WriteHeader(statuses[n-1])
			return
		}
		_, _ = w.Write([]byte(`{"data":{}}`))
	}))
	t.Cleanup(server.Close)
	previous := []string{APIURL, ImagesURL}
	APIURL, ImagesURL = server.URL, server.URL
	t.Cleanup(func() {
		APIURL, ImagesURL = previous[0], previous[1]
		paused.Lock()
		paused.until = time.Time{}
		paused.Unlock()
	})
	return &requests
}

func TestBusyWaitsRetryAfterThenTriesOnce(t *testing.T) {
	requests := pauseServer(t, "1", http.StatusServiceUnavailable)
	start := time.Now()
	if _, Err := getAPI(testContext(), "/movies/1", nil, nil); Err.Message != "" {
		t.Fatalf("error = %q", Err.Message)
	}
	if requests.Load() != 2 || time.Since(start) < 900*time.Millisecond {
		t.Errorf("%d requests after %v, want 2 after Retry-After", requests.Load(), time.Since(start))
	}
}

func TestSlowDownTwiceFails(t *testing.T) {
	requests := pauseServer(t, "1", http.StatusTooManyRequests, http.StatusTooManyRequests)
	if _, Err := getAPI(testContext(), "/movies/1", nil, nil); Err.Message != "MediUX asked aura to slow down" {
		t.Errorf("error = %q", Err.Message)
	}
	if requests.Load() != 2 || pausedUntil().IsZero() {
		t.Errorf("%d requests, paused until %v", requests.Load(), pausedUntil())
	}
}

func TestOtherRequestsWaitOutThePause(t *testing.T) {
	requests := pauseServer(t, "")
	pauseUntil(time.Now().Add(time.Second))
	start := time.Now()
	if _, Err := getAPI(testContext(), "/movies/1", nil, nil); Err.Message != "" {
		t.Fatalf("error = %q", Err.Message)
	}
	if requests.Load() != 1 || time.Since(start) < 900*time.Millisecond {
		t.Errorf("%d requests after %v, want 1 after the pause", requests.Load(), time.Since(start))
	}
}

func TestImagesHonourALongRetryAfter(t *testing.T) {
	requests := pauseServer(t, "120", http.StatusTooManyRequests)
	if _, _, Err := makeRequest(testContext(), ImagesURL+"/a.jpg", "GET", nil, true); Err.Message != "MediUX asked aura to slow down" {
		t.Errorf("error = %q", Err.Message)
	}
	if wait := time.Until(pausedUntil()); requests.Load() != 1 || wait < 110*time.Second {
		t.Errorf("%d requests, paused for %v, want 1 request and about 2 minutes", requests.Load(), wait)
	}
	// Every request waits, the API too
	if _, _, Err := makeRequest(testContext(), ImagesURL+"/b.jpg", "GET", nil, true); Err.Message == "" || requests.Load() != 1 {
		t.Errorf("while paused = %q after %d requests", Err.Message, requests.Load())
	}
	if _, Err := getAPI(testContext(), "/movies/1", nil, nil); Err.Message == "" || requests.Load() != 1 {
		t.Errorf("API while paused = %q after %d requests", Err.Message, requests.Load())
	}
}

func TestSlowDownWaits(t *testing.T) {
	t.Cleanup(func() {
		paused.Lock()
		paused.until = time.Time{}
		paused.Unlock()
	})
	response := func(status int, retryAfter string) *http.Response {
		resp := &http.Response{StatusCode: status, Header: http.Header{}}
		if retryAfter != "" {
			resp.Header.Set("Retry-After", retryAfter)
		}
		return resp
	}
	for _, test := range []struct {
		resp *http.Response
		want time.Duration
	}{
		{response(http.StatusServiceUnavailable, ""), busyPause},
		{response(http.StatusTooManyRequests, ""), floodPause},
		{response(http.StatusTooManyRequests, "0"), minRetryWait},
		{response(http.StatusServiceUnavailable, time.Now().Add(45*time.Second).UTC().Format(http.TimeFormat)), 45 * time.Second},
	} {
		paused.Lock()
		paused.until = time.Time{}
		paused.Unlock()
		if wait := time.Until(slowDown(test.resp)); wait > test.want || wait < test.want-2*time.Second {
			t.Errorf("%d %q waits %v, want %v", test.resp.StatusCode, test.resp.Header.Get("Retry-After"), wait, test.want)
		}
	}
}
