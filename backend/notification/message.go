package notification

import (
	"aura/config"
	"aura/logging"
	"aura/utils"
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// Results a notification can be for, Discord colors them
const (
	ResultSuccess = "success"
	ResultWarning = "warning"
	ResultError   = "error"
	ResultInfo    = "info" // News that isn't a download, blue on Discord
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

	FooterTemplate *string // The footer to use instead of the saved one, for a test with unsaved changes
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

// footerDateTime is how the footer's {{DateTime}} looks, like 11/28/2026 04:05 AM
const footerDateTime = "01/02/2006 03:04 PM"

// footerSeparator is a • or | between the footer's parts
var footerSeparator = regexp.MustCompile(`\s*[•|]\s*`)

// Footer is the footer with its variables filled in, without the separators of parts that are empty
func (msg Message) Footer() string {
	template := config.Current.Notifications.Footer
	if msg.FooterTemplate != nil {
		template = *msg.FooterTemplate
	}
	vars := utils.MergeTemplateVars(utils.BaseTemplateVars(), map[string]string{
		"Library":  msg.Library,
		"DateTime": time.Now().Format(footerDateTime),
	})
	return tidyFooter(utils.RenderTemplate(template, vars))
}

// tidyFooter drops the empty parts and the separator before each of them, like a library on a startup notification
func tidyFooter(text string) string {
	separators := footerSeparator.FindAllStringIndex(text, -1)
	parts := footerSeparator.Split(text, -1)
	out := ""
	for i, part := range parts {
		part = strings.Join(strings.Fields(part), " ")
		if part == "" {
			continue
		}
		if out != "" {
			out += " " + strings.TrimSpace(text[separators[i-1][0]:separators[i-1][1]]) + " "
		}
		out += part
	}
	return out
}

// plainBody is the message for providers without Discord's layout: the item, the body, then the footer
func (msg Message) plainBody() string {
	parts := []string{}
	for _, part := range []string{msg.Item, msg.Body, msg.Footer()} {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return strings.Join(parts, "\n\n")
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
