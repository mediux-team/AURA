package httpx

import (
	"aura/logging"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRequestStepSaysWhatWasAsked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.Error(w, "no such item", http.StatusNotFound)
			return
		}
		_, _ = w.Write(make([]byte, 2048))
	}))
	defer server.Close()

	ld := logging.NewLogData("Test")
	step := ld.AddAction("Test", logging.LevelInfo)
	ctx := logging.WithCurrentAction(logging.WithLogData(context.Background(), ld), step)

	MakeHTTPRequest(ctx, server.URL+"/library/sections?X-Plex-Token=secret&start=0", http.MethodGet, nil, 5, nil, "Plex")
	MakeHTTPRequest(ctx, server.URL+"/missing", http.MethodGet, nil, 5, nil, "Plex")
	MakeHTTPRequest(WithHiddenPath(ctx), server.URL+"/api/webhooks/1/token", http.MethodPost, nil, 5, nil, "Webhook")
	ld.Discard()

	ok, missing, hook := step.SubActions[0], step.SubActions[1], step.SubActions[2]
	if ok.Name != "Plex: GET /library/sections" || ok.Outcome != "200 OK, 2.0 KB" {
		t.Errorf("got %q %q", ok.Name, ok.Outcome)
	}
	if query, _ := ok.Result["query"].(string); strings.Contains(query, "secret") || !strings.Contains(query, "start=0") {
		t.Errorf("query = %q, the token should be hidden", query)
	}
	if missing.Outcome != "404 Not Found, 13 B" || !strings.Contains(missing.Result["response"].(string), "no such item") {
		t.Errorf("got %q %v", missing.Outcome, missing.Result)
	}
	if strings.Contains(hook.Name, "token") || strings.Contains(hook.Name, "webhooks") {
		t.Errorf("the webhook's path should be hidden: %q", hook.Name)
	}
}

func TestSendErrorHelp(t *testing.T) {
	// Nothing listens on port 1
	_, _, Err := MakeHTTPRequest(context.Background(), "http://127.0.0.1:1/api", http.MethodGet, nil, 5, nil, "Radarr")
	if !strings.Contains(Err.Help, "refused the connection") {
		t.Errorf("help = %q", Err.Help)
	}
}

func TestRequestStopsWithItsCaller(t *testing.T) {
	// The server answers after a minute, the caller stops waiting right away
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-time.After(time.Minute):
		}
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)
	started := time.Now()
	_, _, Err := MakeHTTPRequest(ctx, server.URL, http.MethodGet, nil, 60, nil, "MediUX")
	if time.Since(started) > 5*time.Second {
		t.Fatalf("the request kept going for %s after its caller stopped", time.Since(started))
	}
	if Err.Message != "GET request to MediUX stopped" || Err.Help != stoppedHelp {
		t.Errorf("got %q %q", Err.Message, Err.Help)
	}
}

func TestReusableRequestIsAskedOnce(t *testing.T) {
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		_, _ = w.Write([]byte(`{"libraries":[]}`))
	}))
	defer server.Close()

	ctx := WithReusedResponses(context.Background())
	for range 3 {
		_, body, Err := MakeHTTPRequest(Reusable(ctx), server.URL+"/libraries", http.MethodGet, nil, 5, nil, "Silo")
		if Err.Message != "" || string(body) != `{"libraries":[]}` {
			t.Fatalf("got %q %v", body, Err)
		}
	}
	// Not marked reusable, or outside the scope, it's asked again
	MakeHTTPRequest(ctx, server.URL+"/libraries", http.MethodGet, nil, 5, nil, "Silo")
	MakeHTTPRequest(Reusable(context.Background()), server.URL+"/libraries", http.MethodGet, nil, 5, nil, "Silo")
	if asked != 3 {
		t.Errorf("asked %d times, want 3", asked)
	}
}

func TestFailedReusableRequestIsAskedOnce(t *testing.T) {
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	ctx := WithReusedResponses(context.Background())
	for range 3 {
		resp, _, Err := MakeHTTPRequest(Reusable(ctx), server.URL+"/libraries", http.MethodGet, nil, 5, nil, "Silo")
		if Err.Message != "" || resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("got %v %v", resp, Err)
		}
	}
	if asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}

	// A server that can't be reached fails the same way without being asked again
	server.Close()
	_, _, first := MakeHTTPRequest(Reusable(ctx), server.URL+"/gone", http.MethodGet, nil, 5, nil, "Silo")
	_, _, second := MakeHTTPRequest(Reusable(ctx), server.URL+"/gone", http.MethodGet, nil, 5, nil, "Silo")
	if first.Message == "" || second.Message != first.Message || second.Help != first.Help {
		t.Errorf("got %q then %q", first.Message, second.Message)
	}
}
