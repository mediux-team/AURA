package notification

import (
	"aura/config"
	"aura/logging"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const auraLogoURL = "https://raw.githubusercontent.com/mediux-team/aura/master/frontend/public/aura_logo.png"

// Discord embed colors, by the result a notification is for
const (
	discordColorDefault = 0x9B59B6 // purple
	discordColorSuccess = 0x2ECC71 // green
	discordColorWarning = 0xF1C40F // yellow
	discordColorError   = 0xE74C3C // red
	discordColorInfo    = 0x3498DB // blue
)

func discordColor(result string) int {
	switch result {
	case ResultSuccess:
		return discordColorSuccess
	case ResultWarning:
		return discordColorWarning
	case ResultError:
		return discordColorError
	case ResultInfo:
		return discordColorInfo
	default:
		return discordColorDefault
	}
}

// A label at the start of a line, such as "Set:", is bold on Discord
var discordLabel = regexp.MustCompile(`(?m)^([A-Z][A-Za-z ]{0,30}):`)

// discordBody is the message with its labels bold, then its links
func discordBody(msg Message) string {
	body := discordLabel.ReplaceAllString(msg.Body, "**$1:**")
	links := []string{}
	for _, link := range msg.Links {
		if link.Label != "" && link.URL != "" {
			links = append(links, "["+link.Label+"]("+link.URL+")")
		}
	}
	if len(links) > 0 {
		body = strings.TrimSpace(body + "\n\n" + strings.Join(links, " • "))
	}
	return truncate(body, 4096)
}

// discordEmbed is the message's layout on Discord: the title on top, the item linked to MediUX, the body,
// the image in the corner and the footer at the bottom
func discordEmbed(msg Message) map[string]any {
	embed := map[string]any{
		"description": discordBody(msg),
		"color":       discordColor(msg.Result),
	}
	if footer := msg.Footer(); footer != "" {
		embed["footer"] = map[string]any{"text": truncate(footer, 2048), "icon_url": auraLogoURL}
	}
	if msg.Title != "" {
		embed["author"] = map[string]any{"name": truncate(msg.Title, 256)}
	}
	if msg.Item != "" {
		embed["title"] = truncate(msg.Item, 256)
		if msg.ItemURL != "" {
			embed["url"] = msg.ItemURL
		}
	}
	if msg.ImageURL != "" {
		embed["thumbnail"] = map[string]any{"url": msg.ImageURL}
	}
	return embed
}

func truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit-1]) + "…"
}

func SendDiscordMessage(ctx context.Context, provider *config.Config_Notification_Discord, message string, imageURL string, title string) logging.LogErrorInfo {
	return SendDiscordEmbed(ctx, provider, Message{Title: title, Body: message, ImageURL: imageURL})
}

// SendDiscordEmbed sends the message in Discord's layout
func SendDiscordEmbed(ctx context.Context, provider *config.Config_Notification_Discord, msg Message) logging.LogErrorInfo {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Sending Discord Notification", logging.LevelInfo)
	defer logAction.Complete()

	if provider == nil || provider.Webhook == "" {
		logAction.SetError("Missing Webhook URL", "Please configure the Discord webhook URL", nil)
		return *logAction.Error
	}

	webhookBody := map[string]any{
		"username":   "aura Bot",
		"avatar_url": auraLogoURL,
		"embeds":     []map[string]any{discordEmbed(msg)},
	}

	bodyBytes, err := json.Marshal(webhookBody)
	if err != nil {
		logAction.SetError("Failed to marshal webhook body",
			"An error occurred while preparing the Discord message",
			map[string]any{"error": err.Error()})
		return *logAction.Error
	}

	status, err := postDiscord(ctx, provider.Webhook, bodyBytes)
	if err != nil {
		logAction.SetError("Failed to send Discord message",
			"An error occurred while sending the message to Discord",
			map[string]any{"error": err.Error()})
		return *logAction.Error
	}
	if status == http.StatusTooManyRequests {
		logAction.SetError("Failed to send Discord message",
			"Discord is rate limiting the webhook, too many notifications were sent at once",
			map[string]any{"status_code": status})
		return *logAction.Error
	}
	if status < 200 || status > 299 {
		logAction.SetError("Failed to send Discord message",
			fmt.Sprintf("Discord answered with status %d", status),
			map[string]any{"status_code": status})
		return *logAction.Error
	}

	logAction.SetOutcome("sent")
	return logging.LogErrorInfo{}
}

const (
	discordRetries = 5           // How many times a rate limited message is sent again
	discordMaxWait = time.Minute // The longest wait for Discord's rate limit before giving up
)

// Discord messages go one at a time, each webhook waiting for its rate limit
var (
	discordMu      sync.Mutex
	discordReadyAt = map[string]time.Time{} // When each webhook can be sent to again
)

// postDiscord sends the body to the webhook, waiting and sending again while Discord rate limits it
func postDiscord(ctx context.Context, webhook string, body []byte) (int, error) {
	discordMu.Lock()
	defer discordMu.Unlock()

	for attempt := 0; ; attempt++ {
		if err := sleepContext(ctx, time.Until(discordReadyAt[webhook])); err != nil {
			return 0, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, webhook, bytes.NewReader(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return 0, err
		}
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		resp.Body.Close()

		// No requests left until the limit resets
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			discordReadyAt[webhook] = time.Now().Add(seconds(resp.Header.Get("X-RateLimit-Reset-After")))
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return resp.StatusCode, nil
		}
		wait := discordRetryAfter(resp.Header, respBody)
		discordReadyAt[webhook] = time.Now().Add(wait)
		if attempt == discordRetries || wait > discordMaxWait {
			return resp.StatusCode, nil
		}
	}
}

// discordRetryAfter is how long a 429 says to wait, from its body, else its headers, else a second
func discordRetryAfter(header http.Header, body []byte) time.Duration {
	var limited struct {
		RetryAfter float64 `json:"retry_after"`
	}
	if json.Unmarshal(body, &limited) == nil && limited.RetryAfter > 0 {
		return time.Duration(limited.RetryAfter * float64(time.Second))
	}
	for _, name := range []string{"X-RateLimit-Reset-After", "Retry-After"} {
		if wait := seconds(header.Get(name)); wait > 0 {
			return wait
		}
	}
	return time.Second
}

// seconds is a header's seconds, like "1.5", 0 when it isn't a number
func seconds(value string) time.Duration {
	n, err := strconv.ParseFloat(value, 64)
	if err != nil || n < 0 {
		return 0
	}
	return time.Duration(n * float64(time.Second))
}

// sleepContext waits, or stops when the context is done
func sleepContext(ctx context.Context, wait time.Duration) error {
	if wait <= 0 {
		return nil
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
