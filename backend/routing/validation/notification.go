package routes_validation

import (
	"aura/config"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/http"
)

type SendTestNotification_Request struct {
	Provider     config.Config_Notification_Provider `json:"provider"`
	TemplateType string                              `json:"template_type"`
	Template     config.Config_CustomNotification    `json:"template"`
	Outcome      string                              `json:"outcome,omitempty"` // error sends the template's failed example, otherwise the successful one
}

type SendTestNotification_Response struct {
	Message string `json:"message"`
}

// SendTestNotification godoc
// @Summary      Send Test Notification
// @Description  Send a test notification using the specified notification provider. This endpoint is used to verify that the notification settings are correct and that notifications can be sent successfully. The request should include the notification provider information, and the response will indicate whether the test notification was sent successfully or if there were any errors.
// @Tags         Validation
// @Accept       json
// @Produce      json
// @Param        provider body SendTestNotification_Request true "Notification Provider Information for sending the test notification"
// @Security     SessionCookie
// @Security     ApiKeyAuth
// @Failure      401  {object}  httpx.UnauthorizedResponse "Unauthorized (only when Auth.Enabled=true)"
// @Success      200  {object}  httpx.JSONResponse{data=SendTestNotification_Response}
// @Failure      500  {object}  httpx.JSONResponse "Internal Server Error"
// @Router       /api/validate/notifications [post]
func SendTestNotification(w http.ResponseWriter, r *http.Request) {
	ctx, ld := logging.CreateLoggingContext(r.Context(), r.URL.Path)
	logAction := ld.AddAction("Send Test Notification", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)
	var req SendTestNotification_Request
	var response SendTestNotification_Response

	// Get the Notification Provider from the request body
	Err := httpx.DecodeRequestBodyToJSON(ctx, r.Body, &req, "Notification Provider")
	if Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	nProvider := req.Provider

	// If the provider is not enabled, return early
	if !nProvider.Enabled {
		logAction.SetError("Notification provider is not enabled", fmt.Sprintf("%s is not enabled, cannot send test notification", nProvider.Provider), nil)
		httpx.SendResponse(w, ld, response)
		return
	}

	// Validate the provider settings
	validProvider := config.ValidateNotificationsProvider(ctx, &nProvider)
	if !validProvider {
		httpx.SendResponse(w, ld, response)
		return
	}

	msg, ok := sampleNotification(ctx, req.TemplateType, req.Template, req.Outcome == "error")
	if !ok {
		logAction.SetError("Unsupported template type", fmt.Sprintf("The template type '%s' is not supported", req.TemplateType), nil)
		httpx.SendResponse(w, ld, response)
		return
	}
	if !req.Template.Enabled {
		response.Message = fmt.Sprintf("Test notification template '%s' is not enabled, skipping sending test notification", req.TemplateType)
		httpx.SendResponse(w, ld, response)
		return
	}

	switch nProvider.Provider {
	case "Discord":
		webhook := nProvider.Discord.Webhook
		if config.IsMaskedWebhook(webhook) {
			unmasked := getUnmaskedDiscordWebhook(webhook)
			if unmasked == "" {
				logAction.SetError("Unable to unmask Discord webhook", "Please provide the full Discord webhook URL", nil)
				httpx.SendResponse(w, ld, response)
				return
			}
			nProvider.Discord.Webhook = unmasked
		}
	case "Pushover":
		userKey := nProvider.Pushover.UserKey
		apiToken := nProvider.Pushover.ApiToken
		if config.IsMaskedField(userKey) {
			userKey = getUnmaskedPushoverField("UserKey", userKey)
		}
		if config.IsMaskedField(apiToken) {
			apiToken = getUnmaskedPushoverField("Token", apiToken)
		}
		if userKey == "" || apiToken == "" {
			logAction.SetError("Unable to unmask Pushover credentials", "Please provide the full Pushover UserKey and ApiToken", nil)
			httpx.SendResponse(w, ld, response)
			return
		}
		nProvider.Pushover.UserKey = userKey
		nProvider.Pushover.ApiToken = apiToken
	case "Gotify":
		url := nProvider.Gotify.URL
		apiToken := nProvider.Gotify.ApiToken
		if config.IsMaskedField(url) {
			url = getUnmaskedGotifyField("URL", url)
		}
		if config.IsMaskedField(apiToken) {
			apiToken = getUnmaskedGotifyField("Token", apiToken)
		}
		if url == "" || apiToken == "" {
			logAction.SetError("Unable to unmask Gotify credentials", "Please provide the full Gotify URL and ApiToken", nil)
			httpx.SendResponse(w, ld, response)
			return
		}
		nProvider.Gotify.URL = url
		nProvider.Gotify.ApiToken = apiToken
	case "Webhook":
	default:
		logAction.SetError("Unsupported notification provider", fmt.Sprintf("The notification provider '%s' is not supported for test messages", nProvider.Provider), nil)
		httpx.SendResponse(w, ld, response)
		return
	}
	if Err := notification.SendTo(ctx, nProvider, msg); Err.Message != "" {
		httpx.SendResponse(w, ld, response)
		return
	}
	response.Message = fmt.Sprintf("Test notification sent successfully via %s", nProvider.Provider)
	httpx.SendResponse(w, ld, response)
}

func getUnmaskedPushoverField(field, currentValue string) string {
	for _, existingProvider := range config.Current.Notifications.Providers {
		if existingProvider.Provider == "Pushover" && existingProvider.Pushover != nil {
			switch field {
			case "UserKey":
				if existingProvider.Pushover.UserKey != "" {
					// Make sure that the last few characters match the masked value
					if len(currentValue) > 3 && len(existingProvider.Pushover.UserKey) >= 3 {
						if currentValue[len(currentValue)-3:] == existingProvider.Pushover.UserKey[len(existingProvider.Pushover.UserKey)-3:] {
							return existingProvider.Pushover.UserKey
						}
					}
				}
			case "Token":
				if existingProvider.Pushover.ApiToken != "" {
					// Make sure that the last few characters match the masked value
					if len(currentValue) > 3 && len(existingProvider.Pushover.ApiToken) >= 3 {
						if currentValue[len(currentValue)-3:] == existingProvider.Pushover.ApiToken[len(existingProvider.Pushover.ApiToken)-3:] {
							return existingProvider.Pushover.ApiToken
						}
					}
				}
			}
		}
	}
	return ""
}

func getUnmaskedDiscordWebhook(currentValue string) string {
	for _, existingProvider := range config.Current.Notifications.Providers {
		if existingProvider.Provider == "Discord" && existingProvider.Discord != nil {
			if existingProvider.Discord.Webhook != "" {
				// Make sure that the last few characters match the masked value
				if len(currentValue) > 3 && len(existingProvider.Discord.Webhook) >= 3 {
					if currentValue[len(currentValue)-3:] == existingProvider.Discord.Webhook[len(existingProvider.Discord.Webhook)-3:] {
						return existingProvider.Discord.Webhook
					}
				}
			}
		}
	}
	return ""
}

func getUnmaskedGotifyField(field, currentValue string) string {
	for _, existingProvider := range config.Current.Notifications.Providers {
		if existingProvider.Provider == "Gotify" && existingProvider.Gotify != nil {
			switch field {
			case "URL":
				if existingProvider.Gotify.URL != "" {
					// Make sure that the last few characters match the masked value
					if len(currentValue) > 3 && len(existingProvider.Gotify.URL) >= 3 {
						if currentValue[len(currentValue)-3:] == existingProvider.Gotify.URL[len(existingProvider.Gotify.URL)-3:] {
							return existingProvider.Gotify.URL
						}
					}
				}
			case "Token":
				if existingProvider.Gotify.ApiToken != "" {
					// Make sure that the last few characters match the masked value
					if len(currentValue) > 3 && len(existingProvider.Gotify.ApiToken) >= 3 {
						if currentValue[len(currentValue)-3:] == existingProvider.Gotify.ApiToken[len(existingProvider.Gotify.ApiToken)-3:] {
							return existingProvider.Gotify.ApiToken
						}
					}
				}
			}
		}
	}
	return ""
}

// Game of Thrones artwork from willtong93's set, for the examples
const (
	samplePosterID       = "288a6eda-9680-4762-a3b1-32c026f42c43"
	sampleSeasonPosterID = "9ea4fc9e-6677-4d5c-9530-a11a2df63233"
	sampleTitlecardID    = "87841aed-8f48-43fc-b409-9936b97a915e"
)

// sampleNotification renders a template with Game of Thrones by willtong93 in 4K Series
func sampleNotification(ctx context.Context, templateType string, template config.Config_CustomNotification, failed bool) (msg notification.Message, ok bool) {
	item := models.MediaItem{Title: "Game of Thrones", Year: 2011, TMDB_ID: "1399", LibraryTitle: "4K Series", RatingKey: "1234", Type: "show"}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
		ID: "7917", Title: "Game of Thrones (2011) Set", Type: "show", Creator: "willtong93",
	}}}
	season := func(n int) models.ImageFile {
		return models.ImageFile{ID: fmt.Sprintf("season-%d", n), Type: "season_poster", SeasonNumber: &n}
	}
	failure := func(image models.ImageFile) string {
		return utils.GetFileDownloadName(item.Title, image) + ": Plex Server returned a 502 status code"
	}

	// The whole set, three of its season posters fail in the failed example
	setImages := []models.ImageFile{{ID: "poster", Type: "poster"}, {ID: "backdrop", Type: "backdrop"}}
	for n := 1; n <= 8; n++ {
		setImages = append(setImages, season(n))
	}
	outcome := utils.DownloadOutcome{Applied: setImages}
	if failed {
		outcome = utils.DownloadOutcome{Applied: setImages[:7], Failed: setImages[7:], Retrying: true}
		for _, image := range outcome.Failed {
			outcome.Errors = append(outcome.Errors, failure(image))
		}
	}

	// A set's notification links to the set, the show's other sets and the creator, the others to the show
	setMessage := notification.Message{
		Item:    notification.ItemName(item.Title, item.Year),
		ItemURL: mediux.SetPageURL(set.Type, set.ID),
		Library: item.LibraryTitle,
		Links: []notification.Link{
			{Label: "All Sets", URL: mediux.TitlePageURL(item.Type, item.TMDB_ID)},
			{Label: set.Creator, URL: mediux.CreatorPageURL(set.Creator)},
		},
	}
	titleMessage := notification.Message{
		Item:    notification.ItemName(item.Title, item.Year),
		ItemURL: mediux.TitlePageURL(item.Type, item.TMDB_ID),
		Library: item.LibraryTitle,
	}
	imageID := samplePosterID

	var vars map[string]string
	switch templateType {
	case config.TemplateTypeAppStartup:
		vars, imageID = utils.TemplateVars_AppStartup(config.AppName, config.AppVersion, config.AppPort), ""
	case config.TemplateTypeTestNotification:
		vars, imageID = utils.TemplateVars_TestNotification(), ""
	case config.TemplateTypeDownloadQueue:
		vars, msg = utils.TemplateVars_DownloadQueue(item, set, outcome), setMessage
		vars["Source"] = models.SourceLabel(models.SourceDownloadWindow)
		msg.Result = outcome.Result()
	case config.TemplateTypeNewItemAutoDownload:
		vars, msg = utils.TemplateVars_NewItemAutoDownload(item, set, outcome, true), setMessage
		msg.Result = outcome.Result()
	case config.TemplateTypeSiloPlugin:
		vars, msg = utils.TemplateVars_SiloPlugin(item, set, outcome), setMessage
		msg.Result = outcome.Result()
	case config.TemplateTypeAutodownload:
		// willtong93 added season 2's poster, the failed example also changed the poster and the season poster fails
		poster, second := models.ImageFile{ID: "poster", Type: "poster"}, season(2)
		set.OnlyImages = []models.QueuedImage{{ID: second.ID, Type: second.Type, ReasonTitle: "New Image in Set"}}
		update := utils.DownloadOutcome{Applied: []models.ImageFile{second}}
		imageID = sampleSeasonPosterID
		if failed {
			set.OnlyImages = append(set.OnlyImages, models.QueuedImage{ID: poster.ID, Type: poster.Type, ReasonTitle: "Image Updated"})
			update, imageID = utils.DownloadOutcome{Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{second}, Errors: []string{failure(second)}, Retrying: true}, samplePosterID
		}
		vars, msg = utils.TemplateVars_AutodownloadSet(item, set, update), setMessage
		msg.Result = update.Result()
	case config.TemplateTypeSonarrNotification:
		seasonNumber, episodeNumber := 1, 1
		titlecard := models.ImageFile{ID: "titlecard", Type: "titlecard", SeasonNumber: &seasonNumber, EpisodeNumber: &episodeNumber}
		set.OnlyImages = []models.QueuedImage{{ID: titlecard.ID, Type: titlecard.Type, ReasonTitle: "Upgrade", Reason: "Sonarr upgraded the episode file, so aura applied its titlecard again."}}
		episode := utils.DownloadOutcome{Applied: []models.ImageFile{titlecard}}
		if failed {
			episode = utils.DownloadOutcome{Failed: []models.ImageFile{titlecard}, Errors: []string{failure(titlecard)}, Retrying: true}
		}
		vars, msg, imageID = utils.TemplateVars_SonarrSet(item, set, episode), setMessage, sampleTitlecardID
		msg.Result = episode.Result()
	case config.TemplateTypeNewSetsAvailableForIgnoredItems:
		vars, msg = utils.TemplateVars_NewSetsAvailableForIgnoredItems(item, 4), titleMessage
	case config.TemplateTypeNewSetsAvailableForSavedItems:
		newSet := models.SetRef{PosterSet: set.PosterSet}
		vars, msg = utils.TemplateVars_NewSetsAvailableForSavedItems(item, []models.SetRef{newSet}), titleMessage
		msg.Links = []notification.Link{{Label: "New Set", URL: mediux.SetPageURL(set.Type, set.ID)}}
	case config.TemplateTypeCheckForMediaItemChangesJob:
		vars, msg, imageID = utils.TemplateVars_CheckForMediaItemChangesJob(item,
			"It wasn't found on the media server, but it has saved sets.",
			"It has saved sets, so aura is keeping it for now.",
			"Check that it still exists. If it was removed, delete its saved sets."), titleMessage, ""
	default:
		return msg, false
	}
	msg.Title = utils.RenderTemplate(template.Title, vars)
	msg.Body = utils.RenderTemplate(template.Message, vars)
	if template.IncludeImage && imageID != "" {
		msg.ImageURL = mediux.NotificationImageURL(ctx, models.ImageFile{ID: imageID})
	}
	return msg, true
}
