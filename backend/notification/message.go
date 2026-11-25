package notification

import (
	"aura/config"
	"aura/logging"
	"context"
	"fmt"
)

// Results a notification can be for, Discord colors them
const (
	ResultSuccess = "success"
	ResultWarning = "warning"
	ResultError   = "error"
)

// Message is a notification, sent to every provider
type Message struct {
	Title    string // The template's title, the top line on Discord
	Body     string // The template's message
	ImageURL string
	Result   string // success, warning or error, anything else is purple on Discord
	Item     string // The item it's about, such as "Game of Thrones (2011)"
	ItemURL  string // The item's set or page on MediUX
	Library  string
	Links    []Link // Under the body on Discord
}

type Link struct {
	Label string
	URL   string
}

// ItemName is an item's title with its year
func ItemName(title string, year int) string {
	if year <= 0 {
		return title
	}
	return fmt.Sprintf("%s (%d)", title, year)
}

// plainBody is the message for providers without Discord's layout: the item and library, then the body
func (msg Message) plainBody() string {
	line := msg.Item
	if line != "" && msg.Library != "" {
		line += " in " + msg.Library
	}
	switch {
	case line == "":
		return msg.Body
	case msg.Body == "":
		return line
	default:
		return line + "\n\n" + msg.Body
	}
}

// SendTo sends the message to one provider
func SendTo(ctx context.Context, provider config.Config_Notification_Provider, msg Message) logging.LogErrorInfo {
	switch provider.Provider {
	case "Discord":
		return SendDiscordEmbed(ctx, provider.Discord, msg)
	case "Pushover":
		return SendPushoverMessage(ctx, provider.Pushover, msg.plainBody(), msg.ImageURL, msg.Title)
	case "Gotify":
		return SendGotifyMessage(ctx, provider.Gotify, msg.plainBody(), msg.ImageURL, msg.Title)
	case "Webhook":
		return SendWebhookMessage(ctx, provider.Webhook, msg.plainBody(), msg.ImageURL, msg.Title)
	}
	return logging.LogErrorInfo{}
}

// SendToAll sends the message to every enabled provider
func SendToAll(ctx context.Context, msg Message) {
	for _, provider := range config.Current.Notifications.Providers {
		if provider.Enabled {
			SendTo(ctx, provider, msg)
		}
	}
}
