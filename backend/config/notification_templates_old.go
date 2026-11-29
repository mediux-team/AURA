package config

// oldDefaultTemplatesV0 is the built-in templates before v1.0.0
func oldDefaultTemplatesV0() Config_NotificationTemplate {
	return Config_NotificationTemplate{
		AppStartup: Config_CustomNotification{
			Enabled: true,
			Title:   "{{AppName}} | Start Up",
			Message: "{{AppName}} backend server API has started{{NewLine}}Version: v{{AppVersion}}{{NewLine}}Server Name: {{MediaServerName}}{{NewLine}}Port: {{AppPort}}{{NewLine}}{{Timestamp}}",
		},
		TestNotification: Config_CustomNotification{
			Enabled: true,
			Title:   "Test Notification",
			Message: "This is a test notification from {{AppName}}. If you received this, your notification settings are correctly configured!",
		},
		Autodownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "Auto Download | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemLibraryTitle}}){{NewLine}}{{ImageName}}{{NewLine}}Set ID: {{SetID}}{{NewLine}}{{NewLine}}Reason:{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		DownloadQueue: Config_CustomNotification{
			Enabled:      true,
			Title:        "Download Queue | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemLibraryTitle}}){{NewLine}}Set ID: {{SetID}}{{NewLine}}From: {{Source}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		NewItemAutoDownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "Download Queue | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}}{{NewLine}}Set ID: {{SetID}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		NewSetsAvailableForIgnoredItems: Config_CustomNotification{
			Enabled:      true,
			Title:        "New Sets Available for Ignored Item",
			Message:      "A new set has been detected for the previously ignored item {{MediaItemTitle}} ({{MediaItemLibraryTitle}}). It is now part of {{SetCount}} set(s) in MediUX, and will no longer be ignored in {{AppName}}.",
			IncludeImage: true,
		},
		CheckForMediaItemChangesJob: Config_CustomNotification{
			Enabled:      true,
			Title:        "Check For Media Item Changes Job",
			Message:      "The media item '{{MediaItemTitle}}' (TMDB ID: {{MediaItemTMDBID}}) in library '{{MediaItemLibraryTitle}}' could not be found in the media server cache.{{NewLine}}Reason:{{NewLine}}{{Reason}}{{NewLine}}{{NewLine}}{{Action}}{{NewLine}}{{MoreInfo}}",
			IncludeImage: false,
		},
		SonarrNotification: Config_CustomNotification{
			Enabled:      true,
			Title:        "Sonarr | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}}{{NewLine}}{{ImageName}}{{NewLine}}Set ID: {{SetID}}{{NewLine}}Reason:{{NewLine}}{{Reason}}{{NewLine}}{{Result}}",
			IncludeImage: true,
		},
		SiloPlugin: Config_CustomNotification{
			Enabled:      true,
			Title:        "Silo Plugin | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemLibraryTitle}}){{NewLine}}Set ID: {{SetID}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
	}
}

// oldDefaultTemplatesV1Draft is the first v1.0.0 templates, which were in development builds
func oldDefaultTemplatesV1Draft() Config_NotificationTemplate {
	return Config_NotificationTemplate{
		AppStartup: Config_CustomNotification{
			Enabled: true,
			Title:   "{{AppName}} | Started",
			Message: "The {{AppName}} server has started.{{NewLine}}Version: v{{AppVersion}}{{NewLine}}Media server: {{MediaServerName}}{{NewLine}}Port: {{AppPort}}{{NewLine}}{{Timestamp}}",
		},
		TestNotification: Config_CustomNotification{
			Enabled: true,
			Title:   "{{AppName}} | Test Notification",
			Message: "Notifications from {{AppName}} are working. Downloads, updates and alerts will show up here.",
		},
		Autodownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{MediaItemTitle}} ({{MediaItemYear}}) | {{ReasonTitle}}",
			Message:      "{{SetCreator}} updated {{SetTitle}} on MediUX.{{NewLine}}{{NewLine}}{{Reason}}{{NewLine}}{{NewLine}}Library: {{MediaItemLibraryTitle}}",
			IncludeImage: true,
		},
		DownloadQueue: Config_CustomNotification{
			Enabled:      true,
			Title:        "Download Queue | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}}{{NewLine}}Set: {{SetTitle}} by {{SetCreator}}{{NewLine}}From: {{Source}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		NewItemAutoDownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "Favorite Creators | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}}{{NewLine}}Set: {{SetTitle}} by {{SetCreator}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		NewSetsAvailableForIgnoredItems: Config_CustomNotification{
			Enabled:      true,
			Title:        "Ignored Item | New Sets Available",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}}{{NewLine}}{{NewLine}}{{MediaItemTitle}} now has {{SetCountText}} on MediUX, so {{AppName}} is no longer ignoring it.",
			IncludeImage: true,
		},
		CheckForMediaItemChangesJob: Config_CustomNotification{
			Enabled:      true,
			Title:        "Media Item Missing | {{MediaItemTitle}} ({{MediaItemYear}})",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}} wasn't found on the media server.{{NewLine}}{{NewLine}}{{Action}}{{NewLine}}{{NewLine}}{{MoreInfo}}",
			IncludeImage: false,
		},
		SonarrNotification: Config_CustomNotification{
			Enabled:      true,
			Title:        "Sonarr | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}}{{NewLine}}{{ImageName}}{{NewLine}}Set: {{SetTitle}} by {{SetCreator}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
		SiloPlugin: Config_CustomNotification{
			Enabled:      true,
			Title:        "Silo Plugin | {{ReasonTitle}}",
			Message:      "{{MediaItemTitle}} ({{MediaItemYear}}) in {{MediaItemLibraryTitle}}{{NewLine}}Set: {{SetTitle}} by {{SetCreator}}{{NewLine}}{{NewLine}}{{Reason}}",
			IncludeImage: true,
		},
	}
}

// oldDefaultTemplatesV1Beta is the v1.0.0 beta templates, Auto Download's message always said the set was updated on MediUX
func oldDefaultTemplatesV1Beta() Config_NotificationTemplate {
	templates := DefaultNotificationTemplates()
	templates.Autodownload.Title = oldAutodownloadTitle
	templates.Autodownload.Message = "{{SetCreator}} updated this set on MediUX.{{NewLine}}{{NewLine}}{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}"
	templates.NewItemAutoDownload.Title, templates.NewItemAutoDownload.Message = oldFavoriteCreatorsTitle, oldAutodownloadMessage
	templates.NewSetsAvailableForIgnoredItems.Title, templates.NewSetsAvailableForIgnoredItems.Message = oldIgnoredItemTitle, oldIgnoredItemMessage
	templates.NewSetsAvailableForSavedItems.Title = "Saved Item • New Sets Available"
	templates.CheckForMediaItemChangesJob = oldItemMissingTemplate
	templates.SiloPlugin.Title, templates.SiloPlugin.Message = "Silo Plugin • {{ReasonTitle}}", oldAutodownloadMessage
	templates.SonarrNotification.Title, templates.SonarrNotification.Message = oldSonarrTitle, oldSonarrMessage
	return templates
}

// oldSonarrTitle and oldSonarrMessage are the Sonarr template before it had a From line
const (
	oldSonarrTitle   = "Sonarr • {{ReasonTitle}}"
	oldSonarrMessage = "{{Reason}}{{NewLine}}{{NewLine}}Image: {{ImageName}}{{NewLine}}Set: {{SetTitle}}"
)

// oldItemMissingTemplate is the Media Item Missing template before it named the item and its saved sets, it had no image
var oldItemMissingTemplate = Config_CustomNotification{
	Enabled: true,
	Title:   "Media Item Missing",
	Message: "It wasn't found on the media server.{{NewLine}}{{NewLine}}{{Action}}{{NewLine}}{{NewLine}}{{MoreInfo}}",
}

// oldIgnoredItemTitle and oldIgnoredItemMessage are the ignored item template before it listed the sets
const (
	oldIgnoredItemTitle   = "Ignored Item • New Sets Available"
	oldIgnoredItemMessage = "It now has {{SetCountText}} on MediUX, so {{AppName}} is no longer ignoring it."
)

// oldFavoriteCreatorsTitle is the Favorite Creators title before it had a From line, its message was oldAutodownloadMessage
const oldFavoriteCreatorsTitle = "Favorite Creators • {{ReasonTitle}}"

// oldAutodownloadTitle and oldAutodownloadMessage are the Auto Download template before it had a From line
const (
	oldAutodownloadTitle   = "Auto Download • {{ReasonTitle}}"
	oldAutodownloadMessage = "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}"
)

// oldDefaultTemplatesV1Beta2 is the built-in templates before the new App Startup message and the Download Queue title lost its "Download Queue •"
func oldDefaultTemplatesV1Beta2() Config_NotificationTemplate {
	templates := DefaultNotificationTemplates()
	templates.AppStartup.Message = "The {{AppName}} server has started.{{NewLine}}Version: {{AppVersion}}{{NewLine}}Media server: {{MediaServerName}}{{NewLine}}Port: {{AppPort}}"
	templates.DownloadQueue.Title = "Download Queue • {{ReasonTitle}}"
	templates.DownloadQueue.Message = oldDownloadQueueMessage
	templates.Autodownload.Title, templates.Autodownload.Message = oldAutodownloadTitle, oldAutodownloadMessage
	templates.NewItemAutoDownload.Title, templates.NewItemAutoDownload.Message = oldFavoriteCreatorsTitle, oldAutodownloadMessage
	templates.NewSetsAvailableForIgnoredItems.Title, templates.NewSetsAvailableForIgnoredItems.Message = oldIgnoredItemTitle, oldIgnoredItemMessage
	templates.NewSetsAvailableForSavedItems.Title = "Saved Item • New Sets Available"
	templates.CheckForMediaItemChangesJob = oldItemMissingTemplate
	templates.SiloPlugin.Title, templates.SiloPlugin.Message = "Silo Plugin • {{ReasonTitle}}", oldAutodownloadMessage
	templates.SonarrNotification.Title, templates.SonarrNotification.Message = oldSonarrTitle, oldSonarrMessage
	return templates
}

// oldDownloadQueueMessage is the Download Queue message before it ended with {{Note}}
const oldDownloadQueueMessage = "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}"

// oldDefaultTemplatesV1Beta3 is the built-in templates before the Download Queue message ended with {{Note}}
func oldDefaultTemplatesV1Beta3() Config_NotificationTemplate {
	templates := DefaultNotificationTemplates()
	templates.DownloadQueue.Message = oldDownloadQueueMessage
	templates.Autodownload.Title, templates.Autodownload.Message = oldAutodownloadTitle, oldAutodownloadMessage
	templates.NewItemAutoDownload.Title, templates.NewItemAutoDownload.Message = oldFavoriteCreatorsTitle, oldAutodownloadMessage
	templates.NewSetsAvailableForIgnoredItems.Title, templates.NewSetsAvailableForIgnoredItems.Message = oldIgnoredItemTitle, oldIgnoredItemMessage
	templates.NewSetsAvailableForSavedItems.Title = "Saved Item • New Sets Available"
	templates.CheckForMediaItemChangesJob = oldItemMissingTemplate
	templates.SiloPlugin.Title, templates.SiloPlugin.Message = "Silo Plugin • {{ReasonTitle}}", oldAutodownloadMessage
	templates.SonarrNotification.Title, templates.SonarrNotification.Message = oldSonarrTitle, oldSonarrMessage
	return templates
}

// oldDefaultNotificationTemplates is every earlier version of the built-in templates
func oldDefaultNotificationTemplates() []Config_NotificationTemplate {
	return []Config_NotificationTemplate{oldDefaultTemplatesV0(), oldDefaultTemplatesV1Draft(), oldDefaultTemplatesV1Beta(), oldDefaultTemplatesV1Beta2(), oldDefaultTemplatesV1Beta3()}
}

// upgradeOldDefaultTemplates gives the templates still on an old built-in title and message the new ones
func upgradeOldDefaultTemplates(templates *Config_NotificationTemplate) {
	current := DefaultNotificationTemplates()
	for _, old := range oldDefaultNotificationTemplates() {
		for _, t := range []struct{ template, old, current *Config_CustomNotification }{
			{&templates.AppStartup, &old.AppStartup, &current.AppStartup},
			{&templates.TestNotification, &old.TestNotification, &current.TestNotification},
			{&templates.Autodownload, &old.Autodownload, &current.Autodownload},
			{&templates.DownloadQueue, &old.DownloadQueue, &current.DownloadQueue},
			{&templates.NewItemAutoDownload, &old.NewItemAutoDownload, &current.NewItemAutoDownload},
			{&templates.NewSetsAvailableForIgnoredItems, &old.NewSetsAvailableForIgnoredItems, &current.NewSetsAvailableForIgnoredItems},
			{&templates.NewSetsAvailableForSavedItems, &old.NewSetsAvailableForSavedItems, &current.NewSetsAvailableForSavedItems},
			{&templates.CheckForMediaItemChangesJob, &old.CheckForMediaItemChangesJob, &current.CheckForMediaItemChangesJob},
			{&templates.SonarrNotification, &old.SonarrNotification, &current.SonarrNotification},
			{&templates.SiloPlugin, &old.SiloPlugin, &current.SiloPlugin},
		} {
			if t.template.Title == t.old.Title && t.template.Message == t.old.Message {
				t.template.Title, t.template.Message = t.current.Title, t.current.Message
				// Settings didn't have Include Image for this template, so it turns on with the new text
				if t.template == &templates.CheckForMediaItemChangesJob {
					t.template.IncludeImage = t.current.IncludeImage
				}
			}
		}
	}
}
