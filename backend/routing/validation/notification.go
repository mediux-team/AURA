package routes_validation

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

type SendTestNotification_Request struct {
	Provider     config.Config_Notification_Provider `json:"provider"`
	TemplateType string                              `json:"template_type"`
	Template     config.Config_CustomNotification    `json:"template"`
	Footer       *string                             `json:"footer,omitempty"` // The footer with unsaved changes, the saved one when not set
}

// testNotificationGap is the wait between the variations of a test, Discord allows about 5 messages every 2 seconds
const testNotificationGap = 500 * time.Millisecond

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

	msgs, ok := sampleNotifications(ctx, req.TemplateType, req.Template)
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
	// Every variation of the template, a moment apart so the provider doesn't limit them
	for i, msg := range msgs {
		if i > 0 {
			time.Sleep(testNotificationGap)
		}
		msg.FooterTemplate = req.Footer
		if Err := notification.SendTo(ctx, nProvider, msg); Err.Message != "" {
			httpx.SendResponse(w, ld, response)
			return
		}
	}
	response.Message = fmt.Sprintf("%d test notifications sent successfully via %s", len(msgs), nProvider.Provider)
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

// sampleNotifications renders every variation of a template with Game of Thrones by willtong93 in 4K Series
func sampleNotifications(ctx context.Context, templateType string, template config.Config_CustomNotification) (msgs []notification.Message, ok bool) {
	item := models.MediaItem{Title: "Game of Thrones", Year: 2011, TMDB_ID: "1399", LibraryTitle: "4K Series", RatingKey: "1234", Type: "show"}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
		ID: "7917", Title: "Game of Thrones (2011) Set", Type: "show", Creator: "willtong93",
	}}}
	n := func(v int) *int { return &v }
	season := func(number int) models.ImageFile {
		return models.ImageFile{ID: fmt.Sprintf("season-%d", number), Type: "season_poster", SeasonNumber: n(number)}
	}
	poster := models.ImageFile{ID: "poster", Type: "poster"}
	backdrop := models.ImageFile{ID: "backdrop", Type: "backdrop"}
	specials := models.ImageFile{ID: "season-0", Type: "season_poster", SeasonNumber: n(0)}
	titlecard := models.ImageFile{ID: "titlecard", Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(1)}
	const slowDown, badGateway = "MediUX asked aura to slow down", "Plex Server returned a 502 status code"

	// failed is an outcome where the images given fail, each with its reason
	failed := func(applied []models.ImageFile, retrying bool, failures ...any) utils.DownloadOutcome {
		o := utils.DownloadOutcome{Applied: applied, Retrying: retrying}
		if retrying {
			o.RetryIn = database.DownloadRetryDelays[0]
		}
		for i := 0; i < len(failures); i += 2 {
			image, reason := failures[i].(models.ImageFile), failures[i+1].(string)
			o.Failed = append(o.Failed, image)
			o.FailedReasons = append(o.FailedReasons, reason)
			o.Errors = append(o.Errors, utils.GetFileDownloadName(item.Title, image)+": "+reason)
		}
		return o
	}
	wholeSet := []models.ImageFile{poster, backdrop}
	for number := 1; number <= 8; number++ {
		wholeSet = append(wholeSet, season(number))
	}
	saveWarning := []string{"The poster was applied, but couldn't be saved locally"}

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

	// add renders one variation, imageID is its thumbnail
	add := func(base notification.Message, vars map[string]string, result, imageID string) {
		msg := base
		msg.Result = result
		msg.Title = utils.RenderTemplate(template.Title, vars)
		msg.Body = strings.TrimSpace(utils.RenderTemplate(template.Message, vars))
		if template.IncludeImage && imageID != "" {
			msg.ImageURL = mediux.NotificationImageURL(ctx, models.ImageFile{ID: imageID})
		}
		msgs = append(msgs, msg)
	}
	// addSet renders a set's variation, its thumbnail is the only image or the show's poster
	addSet := func(vars map[string]string, o utils.DownloadOutcome, result string) {
		imageID := samplePosterID
		if image, only := o.OnlyImage(); only {
			switch image.Type {
			case "season_poster":
				imageID = sampleSeasonPosterID
			case "titlecard":
				imageID = sampleTitlecardID
			}
		}
		add(setMessage, vars, result, imageID)
	}

	switch templateType {
	case config.TemplateTypeAppStartup:
		// Just the main media server, then every media server, with an example one when there's only the main
		servers := utils.MediaServerNames()
		if len(servers) == 1 {
			servers = append(servers, "Home (Jellyfin)")
		}
		for _, list := range [][]string{servers[:1], servers} {
			vars := utils.TemplateVars_AppStartup(config.AppName, config.AppVersion, config.AppPort)
			vars["MediaServers"], vars["MediaServerLabel"] = strings.Join(list, ", "), "Media Server"
			if len(list) > 1 {
				vars["MediaServerLabel"] = "Media Servers"
			}
			add(notification.Message{}, vars, "", "")
		}
	case config.TemplateTypeTestNotification:
		add(notification.Message{}, utils.TemplateVars_TestNotification(), "", "")
	case config.TemplateTypeDownloadQueue:
		// The Download window
		for _, o := range []utils.DownloadOutcome{
			{Applied: []models.ImageFile{poster}},
			{Applied: []models.ImageFile{poster, backdrop}},
			{Applied: []models.ImageFile{poster, backdrop, season(1), season(2)}},
			{Applied: []models.ImageFile{poster, backdrop, season(1), season(2), specials, titlecard}},
			{Applied: []models.ImageFile{poster, backdrop}, Warnings: saveWarning},
			failed([]models.ImageFile{poster}, true, backdrop, slowDown),
			failed([]models.ImageFile{poster, season(1)}, false, backdrop, slowDown, season(2), badGateway),
			failed(nil, true, poster, slowDown),
			failed(nil, true, backdrop, slowDown, season(1), slowDown),
			failed(nil, false, backdrop, slowDown, season(2), badGateway),
			{Errors: []string{"MediUX didn't return the set"}},
		} {
			vars := utils.TemplateVars_DownloadWindow(item, set, o)
			vars["Source"] = models.SourceLabel(models.SourceDownloadWindow)
			addSet(vars, o, o.PartialResult())
		}
		// Upgrades, from a higher ranked favorite, from a creator who isn't a favorite, and types the show didn't have
		upgraded := set
		upgraded.Creator = "r3draid3r04"
		fromFavorite := []models.TypeUpgrade{{Type: "poster", FromCreator: "willtong93", FromFavorite: true}, {Type: "backdrop", FromCreator: "willtong93", FromFavorite: true}}
		fromOther := []models.TypeUpgrade{{Type: "poster", FromCreator: "xmoosex"}}
		addedTypes := []models.TypeUpgrade{{Type: "season_poster"}, {Type: "special_season_poster"}}
		for _, tc := range []struct {
			source   string
			upgrades []models.TypeUpgrade
			removed  []string
			o        utils.DownloadOutcome
		}{
			{models.SourceAutoUpgrade, fromOther, []string{"xmoosex"}, utils.DownloadOutcome{Applied: []models.ImageFile{poster}}},
			{models.SourceAutoUpgrade, fromFavorite, []string{"willtong93"}, utils.DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}}},
			{models.SourceAutoUpgrade, addedTypes, nil, utils.DownloadOutcome{Applied: []models.ImageFile{season(1), season(2), specials}}},
			{models.SourceAutoUpgrade, slices.Concat(fromFavorite, addedTypes), []string{"willtong93"}, utils.DownloadOutcome{Applied: []models.ImageFile{poster, backdrop, season(1), specials}, Warnings: saveWarning}},
			{models.SourceAutoUpgrade, fromFavorite, nil, failed([]models.ImageFile{poster}, true, backdrop, slowDown)},
			{models.SourceAutoUpgrade, fromFavorite, nil, failed(nil, false, poster, slowDown, backdrop, badGateway)},
			{models.SourceAutoUpgrade, fromFavorite, nil, utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]}},
			{models.SourceManualUpgrade, fromFavorite, []string{"willtong93"}, utils.DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}}},
		} {
			upgraded.Upgrades, upgraded.RemovedSets = tc.upgrades, tc.removed
			vars := utils.TemplateVars_Upgrade(item, upgraded, tc.o)
			vars["Source"] = models.SourceLabel(tc.source)
			addSet(vars, tc.o, tc.o.PartialResult())
		}
		// Retries keep what added the download, with which retry it is on the From line
		retries := len(database.DownloadRetryDelays)
		againLater := failed(nil, true, backdrop, slowDown)
		againLater.RetryIn = database.DownloadRetryDelays[1]
		gaveUp := failed(nil, false, backdrop, slowDown)
		gaveUp.GaveUp, gaveUp.Tries = true, retries
		for _, tc := range []struct {
			source string
			retry  models.RetryInfo
			o      utils.DownloadOutcome
		}{
			{models.SourceDownloadWindow, models.RetryInfo{Number: 1}, utils.DownloadOutcome{Applied: []models.ImageFile{backdrop}}},
			{models.SourceDownloadWindow, models.RetryInfo{Number: 1}, againLater},
			{models.SourceDownloadWindow, models.RetryInfo{Number: retries}, gaveUp},
			{models.SourceAutoUpgrade, models.RetryInfo{Number: 2, Manual: true}, utils.DownloadOutcome{Applied: []models.ImageFile{backdrop}}},
		} {
			vars := utils.TemplateVars_DownloadWindow(item, set, tc.o)
			if tc.source == models.SourceAutoUpgrade {
				vars = utils.TemplateVars_Upgrade(item, set, tc.o)
			}
			vars["Source"] = models.SourceLabel(tc.source) + " (" + tc.retry.Label(retries) + ")"
			addSet(vars, tc.o, tc.o.PartialResult())
		}
		// Redownload from an item's menu, then Bulk Redownload and a set MediUX didn't return
		savedImages := []string{"MediUX didn't return the set's latest images, so the saved images were downloaded."}
		for _, tc := range []struct {
			source string
			o      utils.DownloadOutcome
		}{
			{models.SourceRedownload, utils.DownloadOutcome{Applied: []models.ImageFile{poster}}},
			{models.SourceRedownload, utils.DownloadOutcome{Applied: wholeSet}},
			{models.SourceRedownload, utils.DownloadOutcome{Applied: wholeSet, Warnings: saveWarning}},
			{models.SourceRedownload, failed(wholeSet[:7], true, wholeSet[7], badGateway, wholeSet[8], badGateway, wholeSet[9], badGateway)},
			{models.SourceRedownload, failed(nil, true, backdrop, slowDown)},
			{models.SourceRedownload, utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]}},
			{models.SourceBulkRedownload, utils.DownloadOutcome{Applied: wholeSet}},
			{models.SourceRedownload, utils.DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}, Warnings: savedImages}},
		} {
			vars := utils.TemplateVars_Redownload(item, set, tc.o)
			vars["Source"] = models.SourceLabel(tc.source)
			addSet(vars, tc.o, tc.o.PartialResult())
		}
	case config.TemplateTypeNewItemAutoDownload:
		// A new item and Run for All Items, a creator you follow, a set that fills in types, then warnings and failures
		favorite := func(source string, pick models.FavoritePick, types models.SelectedTypes, o utils.DownloadOutcome) {
			picked := set
			picked.FavoritePick, picked.SelectedTypes = &pick, types
			if pick.FillsFor != "" {
				picked.Creator = "r3draid3r04"
			}
			vars := utils.TemplateVars_NewItemAutoDownload(item, picked, o, source == models.SourceFavoriteCreatorsNewItem)
			vars["Source"] = models.SourceLabel(source)
			addSet(vars, o, o.PartialResult())
		}
		all := models.SelectedTypes{Poster: true, Backdrop: true, SeasonPoster: true}
		newItem, allItems := models.SourceFavoriteCreatorsNewItem, models.SourceFavoriteCreatorsAllItems
		favorite(newItem, models.FavoritePick{}, all, utils.DownloadOutcome{Applied: wholeSet})
		favorite(allItems, models.FavoritePick{}, all, utils.DownloadOutcome{Applied: wholeSet})
		favorite(newItem, models.FavoritePick{Followed: true}, all, utils.DownloadOutcome{Applied: wholeSet})
		favorite(newItem, models.FavoritePick{FillsFor: "willtong93"}, models.SelectedTypes{Titlecard: true}, utils.DownloadOutcome{Applied: []models.ImageFile{titlecard}})
		favorite(newItem, models.FavoritePick{FillsFor: "willtong93"}, models.SelectedTypes{Backdrop: true}, utils.DownloadOutcome{Applied: []models.ImageFile{backdrop}})
		favorite(newItem, models.FavoritePick{}, all, utils.DownloadOutcome{Applied: wholeSet, Warnings: saveWarning})
		favorite(newItem, models.FavoritePick{}, all, failed(wholeSet[:7], true, wholeSet[7], badGateway, wholeSet[8], badGateway, wholeSet[9], badGateway))
		favorite(newItem, models.FavoritePick{}, all, failed(nil, false, poster, slowDown, backdrop, badGateway))
		favorite(newItem, models.FavoritePick{}, all, utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]})
	case config.TemplateTypeSiloPlugin:
		// Picked in Silo and from a Silo refresh, with and without Whole Set, then warnings and failures
		silo := func(pick models.SiloPick, o utils.DownloadOutcome) {
			picked := set
			picked.SiloPick = &pick
			vars := utils.TemplateVars_SiloPlugin(item, picked, o)
			vars["Source"] = utils.SiloSourceLabel(picked)
			addSet(vars, o, o.PartialResult())
		}
		picked := models.SiloPick{Image: poster}
		wholeSetPick := models.SiloPick{Image: season(2), WholeSet: true}
		refresh := models.SiloPick{Image: backdrop, Refresh: true}
		refreshWholeSet := models.SiloPick{Image: backdrop, Refresh: true, WholeSet: true}
		silo(picked, utils.DownloadOutcome{Applied: []models.ImageFile{poster}})
		silo(wholeSetPick, utils.DownloadOutcome{Applied: wholeSet})
		silo(refresh, utils.DownloadOutcome{Applied: []models.ImageFile{backdrop}})
		silo(refreshWholeSet, utils.DownloadOutcome{Applied: wholeSet})
		silo(wholeSetPick, utils.DownloadOutcome{Applied: wholeSet, Warnings: saveWarning})
		silo(wholeSetPick, failed(wholeSet[:7], true, wholeSet[7], badGateway, wholeSet[8], badGateway, wholeSet[9], badGateway))
		silo(picked, failed(nil, false, poster, slowDown))
		silo(picked, utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]})
	case config.TemplateTypeAutodownload:
		// autodownload renders one example, with the images' reasons and what started it
		autodownload := func(source string, reasons map[string]models.QueuedImage, o utils.DownloadOutcome) {
			update := set
			update.OnlyImages = nil
			for _, image := range slices.Concat(o.Applied, o.Failed) {
				queued := reasons[image.ID]
				queued.ID, queued.Type = image.ID, image.Type
				update.OnlyImages = append(update.OnlyImages, queued)
			}
			vars := utils.TemplateVars_AutodownloadSet(item, update, o)
			vars["Source"] = models.SourceLabel(source)
			addSet(vars, o, o.PartialResult())
		}
		episode3 := models.ImageFile{ID: "titlecard-3", Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(3)}
		reasons := map[string]models.QueuedImage{
			poster.ID:    {ReasonTitle: "Image Updated"},
			backdrop.ID:  {ReasonTitle: "Image Updated Since Last Download"},
			season(2).ID: {ReasonTitle: "New Image in Set"},
			season(3).ID: {ReasonTitle: "Season Added"},
			specials.ID:  {ReasonTitle: "Special Season Added"},
			titlecard.ID: {ReasonTitle: "Episode Added"},
			episode3.ID:  {ReasonTitle: "Episode Changed", Changes: []string{"file path"}},
		}
		// One example for each reason
		for _, image := range []models.ImageFile{poster, season(2), season(3), specials, titlecard, episode3} {
			autodownload(models.SourceAutoDownload, reasons, utils.DownloadOutcome{Applied: []models.ImageFile{image}})
		}
		autodownload(models.SourceAutoDownload, map[string]models.QueuedImage{poster.ID: {ReasonTitle: "Show Info Changed", Changes: []string{"ID"}}},
			utils.DownloadOutcome{Applied: []models.ImageFile{poster}})
		autodownload(models.SourceAutoDownload, map[string]models.QueuedImage{poster.ID: {ReasonTitle: "New Collection Item"}},
			utils.DownloadOutcome{Applied: []models.ImageFile{poster}})
		// Several reasons, warnings, some failed, all failed and the set failed, then what else starts it
		several := []models.ImageFile{poster, backdrop, season(2), titlecard}
		autodownload(models.SourceAutoDownload, reasons, utils.DownloadOutcome{Applied: several})
		autodownload(models.SourceAutoDownload, reasons, utils.DownloadOutcome{Applied: several, Warnings: saveWarning})
		autodownload(models.SourceAutoDownload, reasons, failed([]models.ImageFile{poster}, true, season(2), badGateway))
		autodownload(models.SourceAutoDownload, reasons, failed(nil, false, poster, slowDown, backdrop, badGateway))
		autodownload(models.SourceAutoDownload, reasons, utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]})
		autodownload(models.SourceUpdatedSets, reasons, utils.DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}})
		autodownload(models.SourceAutoRecheck, reasons, utils.DownloadOutcome{Applied: []models.ImageFile{titlecard}})
	case config.TemplateTypeSonarrNotification:
		// sonarr renders one example, the images queued for a new download or an upgrade
		sonarr := func(reasonTitle string, o utils.DownloadOutcome) {
			queued := set
			queued.OnlyImages = nil
			for _, image := range slices.Concat(o.Applied, o.Failed) {
				queued.OnlyImages = append(queued.OnlyImages, models.QueuedImage{ID: image.ID, Type: image.Type, ReasonTitle: reasonTitle})
			}
			vars := utils.TemplateVars_SonarrSet(item, queued, o)
			vars["Source"] = utils.SonarrSourceLabel(queued)
			imageID := sampleTitlecardID
			if image, only := o.OnlyImage(); only && image.Type == "season_poster" {
				imageID = sampleSeasonPosterID
			}
			add(setMessage, vars, o.PartialResult(), imageID)
		}
		episode := func(season, number int) models.ImageFile {
			return models.ImageFile{ID: fmt.Sprintf("titlecard-%d-%d", season, number), Type: "titlecard", SeasonNumber: n(season), EpisodeNumber: n(number)}
		}
		sonarr("New Download", utils.DownloadOutcome{Applied: []models.ImageFile{episode(1, 3)}})
		sonarr("New Download", utils.DownloadOutcome{Applied: []models.ImageFile{episode(1, 3), episode(1, 4)}})
		sonarr("New Download", utils.DownloadOutcome{Applied: []models.ImageFile{episode(2, 1), season(2)}})
		sonarr("New Download", utils.DownloadOutcome{Applied: []models.ImageFile{specials}})
		sonarr("Upgrade", utils.DownloadOutcome{Applied: []models.ImageFile{episode(1, 3)}})
		sonarr("Upgrade", utils.DownloadOutcome{Applied: []models.ImageFile{episode(1, 3)}, Warnings: saveWarning})
		sonarr("New Download", failed([]models.ImageFile{episode(2, 1)}, true, season(2), badGateway))
		sonarr("Upgrade", failed(nil, false, episode(1, 3), slowDown))
		sonarr("Upgrade", utils.DownloadOutcome{Errors: []string{"MediUX didn't return the set"}, Retrying: true, RetryIn: database.DownloadRetryDelays[0]})
	case config.TemplateTypeNewSetsAvailableForIgnoredItems:
		// Ignored until a set is available, and until a new set is available, with 1 set and more than are listed
		creators := []string{"willtong93", "r3draid3r04", "bobbyfmt", "Aerianslab", "jxblu", "RoboMx", "solea"}
		sampleSets := []models.SetRef{}
		for i, creator := range creators {
			sampleSets = append(sampleSets, models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
				ID: fmt.Sprintf("%d", 7917+i), Title: "Game of Thrones (2011) Set", Type: "show", Creator: creator,
			}}})
		}
		for _, newSets := range []bool{false, true} {
			for _, sets := range [][]models.SetRef{sampleSets[:1], sampleSets} {
				msg := mediaserver.NewSetsMessage(item, sets)
				add(msg, utils.TemplateVars_NewSetsAvailableForIgnoredItems(item, sets, newSets), "", samplePosterID)
			}
		}
	case config.TemplateTypeNewSetsAvailableForSavedItems:
		// 1 new set and more than are listed, with one saved set, then two
		newSets := []models.SetRef{}
		for i, creator := range []string{"r3draid3r04", "bobbyfmt", "Aerianslab", "jxblu", "RoboMx", "solea", "MiniMoose"} {
			newSets = append(newSets, models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
				ID: fmt.Sprintf("%d", 8120+i), Title: "Game of Thrones (2011) Set", Type: "show", Creator: creator,
			}}})
		}
		saved := []models.SetRef{{PosterSet: set.PosterSet}}
		twoSaved := append(slices.Clone(saved), models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
			ID: "7920", Title: "Game of Thrones (2011) Titlecards", Type: "show", Creator: "lizardply",
		}}})
		for _, tc := range []struct{ newSets, saved []models.SetRef }{{newSets[:1], saved}, {newSets, saved}, {newSets[:2], twoSaved}} {
			add(mediaserver.NewSetsMessage(item, tc.newSets), utils.TemplateVars_NewSetsAvailableForSavedItems(item, tc.newSets, tc.saved), notification.ResultInfo, samplePosterID)
		}
	case config.TemplateTypeCheckForMediaItemChangesJob:
		// One saved set, two saved sets, and an ignored item
		saved := []models.SetRef{{PosterSet: set.PosterSet}}
		twoSaved := append(slices.Clone(saved), models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{
			ID: "7920", Title: "Game of Thrones (2011) Titlecards", Type: "show", Creator: "lizardply",
		}}})
		for _, tc := range []struct {
			saved   []models.SetRef
			ignored bool
		}{{saved, false}, {twoSaved, false}, {nil, true}} {
			add(titleMessage, utils.TemplateVars_CheckForMediaItemChangesJob(item, tc.saved, tc.ignored), notification.ResultWarning, samplePosterID)
		}
	default:
		return nil, false
	}
	return msgs, true
}
