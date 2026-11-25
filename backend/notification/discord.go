package notification

import (
	"aura/config"
	"aura/logging"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const auraLogoURL = "https://raw.githubusercontent.com/mediux-team/aura/master/frontend/public/aura_logo.png"

// Discord embed colors, by the result a notification is for
const (
	discordColorDefault = 0x9B59B6 // purple
	discordColorSuccess = 0x2ECC71 // green
	discordColorWarning = 0xF1C40F // yellow
	discordColorError   = 0xE74C3C // red
)

func discordColor(result string) int {
	switch result {
	case ResultSuccess:
		return discordColorSuccess
	case ResultWarning:
		return discordColorWarning
	case ResultError:
		return discordColorError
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
// the image in the corner and the app and library at the bottom
func discordEmbed(msg Message) map[string]any {
	footer := config.AppName
	if config.AppVersion != "" {
		footer += " " + config.AppVersion
	}
	if msg.Library != "" {
		footer += " • " + msg.Library
	}
	embed := map[string]any{
		"description": discordBody(msg),
		"color":       discordColor(msg.Result),
		"footer":      map[string]any{"text": truncate(footer, 2048), "icon_url": auraLogoURL},
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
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

	resp, err := http.Post(provider.Webhook, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		logAction.SetError("Failed to send Discord message",
			"An error occurred while sending the message to Discord",
			map[string]any{"error": err.Error()})
		return *logAction.Error
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		logAction.SetError("Failed to send Discord message",
			"Received non-204 response from Discord",
			map[string]any{
				"status_code": resp.StatusCode,
			})
		return *logAction.Error
	}

	return logging.LogErrorInfo{}
}
