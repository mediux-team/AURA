package notification

import (
	"aura/config"
	"aura/logging"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

// recordingServer answers with status and keeps the last request
func recordingServer(t *testing.T, status int) (*httptest.Server, *http.Request, *[]byte) {
	t.Helper()
	var last http.Request
	body := new([]byte)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = *r.Clone(context.Background())
		*body, _ = io.ReadAll(r.Body)
		w.WriteHeader(status)
	}))
	t.Cleanup(server.Close)
	return server, &last, body
}

func TestSendWebhookMessage(t *testing.T) {
	server, req, body := recordingServer(t, http.StatusOK)
	provider := &config.Config_Notification_Webhook{URL: server.URL, Headers: map[string]string{"X-Token": "secret"}}

	if Err := SendWebhookMessage(testContext(), provider, "Hello", "https://img", "Title"); Err.Message != "" {
		t.Fatalf("SendWebhookMessage: %s", Err.Message)
	}
	var payload map[string]string
	_ = json.Unmarshal(*body, &payload)
	if payload["title"] != "Title" || payload["message"] != "Hello" || payload["image_url"] != "https://img" {
		t.Errorf("payload = %v", payload)
	}
	if req.Header.Get("X-Token") != "secret" {
		t.Error("the configured headers should be sent")
	}

	failing, _, _ := recordingServer(t, http.StatusInternalServerError)
	if Err := SendWebhookMessage(testContext(), &config.Config_Notification_Webhook{URL: failing.URL}, "Hello", "", "Title"); Err.Message == "" {
		t.Error("a non-2xx response should fail")
	}
	if Err := SendWebhookMessage(testContext(), &config.Config_Notification_Webhook{}, "Hello", "", "Title"); Err.Message == "" {
		t.Error("a webhook without a URL should fail")
	}
}

func TestSendGotifyMessage(t *testing.T) {
	server, req, body := recordingServer(t, http.StatusOK)
	provider := &config.Config_Notification_Gotify{URL: server.URL + "/", ApiToken: "token"}

	if Err := SendGotifyMessage(testContext(), provider, "Hello", "https://img", "Title"); Err.Message != "" {
		t.Fatalf("SendGotifyMessage: %s", Err.Message)
	}
	if req.URL.Path != "/message" || req.URL.Query().Get("token") != "token" {
		t.Errorf("request = %s, want /message with the token", req.URL)
	}
	form, _ := url.ParseQuery(string(*body))
	if form.Get("message") != "Hello" || form.Get("title") != "Title" || form.Get("extras") == "" {
		t.Errorf("form = %v", form)
	}

	if Err := SendGotifyMessage(testContext(), &config.Config_Notification_Gotify{URL: server.URL}, "Hello", "", "Title"); Err.Message == "" {
		t.Error("Gotify without a token should fail")
	}
	failing, _, _ := recordingServer(t, http.StatusUnauthorized)
	if Err := SendGotifyMessage(testContext(), &config.Config_Notification_Gotify{URL: failing.URL, ApiToken: "x"}, "Hello", "", "Title"); Err.Message == "" {
		t.Error("a non-2xx response should fail")
	}
}

func TestSendDiscordEmbed(t *testing.T) {
	server, _, body := recordingServer(t, http.StatusNoContent)
	config.AppName, config.AppVersion = "aura", "1.0.0"

	footer := "{{AppName}} {{AppVersion}} • {{Library}}"
	msg := Message{
		FooterTemplate: &footer,
		Title:          "Download Queue • Set Applied", Body: "All 10 images were applied.\n\nSet: Game of Thrones (2011) Set\n- Poster: fine",
		ImageURL: "https://img", Result: ResultSuccess, Item: "Game of Thrones (2011)", ItemURL: "https://mediux/sets/7917", Library: "4K Series",
		Links: []Link{{Label: "MediUX", URL: "https://mediux/sets/7917"}, {Label: "willtong93", URL: "https://mediux/users/willtong93"}},
	}
	if Err := SendDiscordEmbed(testContext(), &config.Config_Notification_Discord{Webhook: server.URL}, msg); Err.Message != "" {
		t.Fatalf("SendDiscordEmbed: %s", Err.Message)
	}
	var payload struct {
		Embeds []struct {
			Author      struct{ Name string } `json:"author"`
			Title       string                `json:"title"`
			URL         string                `json:"url"`
			Description string                `json:"description"`
			Color       int                   `json:"color"`
			Thumbnail   struct{ URL string }  `json:"thumbnail"`
			Footer      struct{ Text string } `json:"footer"`
			Timestamp   string                `json:"timestamp"`
		} `json:"embeds"`
	}
	_ = json.Unmarshal(*body, &payload)
	if len(payload.Embeds) != 1 {
		t.Fatalf("payload = %+v", payload)
	}
	embed := payload.Embeds[0]
	wantBody := "All 10 images were applied.\n\n**Set:** Game of Thrones (2011) Set\n- Poster: fine\n\n[MediUX](https://mediux/sets/7917) • [willtong93](https://mediux/users/willtong93)"
	if embed.Author.Name != msg.Title || embed.Title != msg.Item || embed.URL != msg.ItemURL || embed.Description != wantBody {
		t.Errorf("embed = %+v", embed)
	}
	if embed.Color != discordColorSuccess || embed.Thumbnail.URL != "https://img" || embed.Footer.Text != "aura 1.0.0 • 4K Series" || embed.Timestamp != "" {
		t.Errorf("embed = %+v", embed)
	}

	if Err := SendDiscordMessage(testContext(), &config.Config_Notification_Discord{}, "Hello", "", "Title"); Err.Message == "" {
		t.Error("Discord without a webhook should fail")
	}
}

func TestPlainBody(t *testing.T) {
	config.AppName, config.AppVersion = "aura", "1.0.0"
	footer, none := "{{AppName}} {{AppVersion}} • {{Library}}", ""
	msg := Message{Body: "All 10 images were applied.", Item: "Game of Thrones (2011)", Library: "4K Series", FooterTemplate: &footer}
	if got := msg.plainBody(); got != "Game of Thrones (2011)\n\nAll 10 images were applied.\n\naura 1.0.0 • 4K Series" {
		t.Errorf("plainBody = %q", got)
	}
	if got := (Message{Body: "Started", FooterTemplate: &none}).plainBody(); got != "Started" {
		t.Errorf("plainBody without an item or footer = %q", got)
	}
}

func TestFooter(t *testing.T) {
	config.AppName, config.AppVersion = "aura", "1.0.0"
	footer := config.DefaultNotificationFooter

	// A notification without a library drops it and its separator
	got := Message{FooterTemplate: &footer}.Footer()
	if _, err := time.ParseInLocation("aura 1.0.0 | 01/02/2006 03:04 PM", got, time.Local); err != nil {
		t.Errorf("footer = %q", got)
	}
	got = Message{FooterTemplate: &footer, Library: "Movies"}.Footer()
	if _, err := time.ParseInLocation("aura 1.0.0 • Movies | 01/02/2006 03:04 PM", got, time.Local); err != nil {
		t.Errorf("footer = %q", got)
	}

	for in, want := range map[string]string{
		" • Movies | ":             "Movies",
		"aura  •  | 11/28/2026":    "aura | 11/28/2026",
		"aura v1 • Movies | today": "aura v1 • Movies | today",
		"":                         "",
	} {
		if got := tidyFooter(in); got != want {
			t.Errorf("tidyFooter(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSendPushoverMessageFailsWhenTheImageCantBeDownloaded(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	// Fails before anything is sent to Pushover
	if Err := SendPushoverMessage(testContext(), &config.Config_Notification_Pushover{ApiToken: "x", UserKey: "y"}, "Hello", server.URL, "Title"); Err.Message == "" {
		t.Error("an image that can't be downloaded should fail")
	}
}
