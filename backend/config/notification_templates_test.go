package config

import (
	"aura/logging"
	"context"
	"testing"
)

func TestValidateNotificationTemplate(t *testing.T) {
	_, ld := logging.CreateLoggingContext(context.Background(), "test")
	logAction := ld.AddAction("test", logging.LevelInfo)
	fallback := DefaultNotificationTemplates().DownloadQueue

	// A template that isn't set uses the built-in one
	empty := Config_CustomNotification{}
	validateNotificationTemplate(logAction, "DownloadQueue", TemplateTypeDownloadQueue, &empty, fallback)
	if empty != fallback {
		t.Errorf("empty template = %+v, want the built-in one", empty)
	}

	// A variable that doesn't exist puts the built-in title back, the message is kept
	custom := Config_CustomNotification{Enabled: true, Title: "{{NotAVariable}}", Message: "{{MediaItemTitle}} by {{SetCreator}}"}
	validateNotificationTemplate(logAction, "DownloadQueue", TemplateTypeDownloadQueue, &custom, fallback)
	if custom.Title != fallback.Title || custom.Message != "{{MediaItemTitle}} by {{SetCreator}}" || !custom.Enabled {
		t.Errorf("custom template = %+v", custom)
	}
}

func TestDefaultNotificationTemplatesUseAllowedVariables(t *testing.T) {
	defaults := DefaultNotificationTemplates()
	for templateType, template := range map[string]Config_CustomNotification{
		TemplateTypeAppStartup:                      defaults.AppStartup,
		TemplateTypeTestNotification:                defaults.TestNotification,
		TemplateTypeAutodownload:                    defaults.Autodownload,
		TemplateTypeDownloadQueue:                   defaults.DownloadQueue,
		TemplateTypeNewItemAutoDownload:             defaults.NewItemAutoDownload,
		TemplateTypeNewSetsAvailableForIgnoredItems: defaults.NewSetsAvailableForIgnoredItems,
		TemplateTypeNewSetsAvailableForSavedItems:   defaults.NewSetsAvailableForSavedItems,
		TemplateTypeCheckForMediaItemChangesJob:     defaults.CheckForMediaItemChangesJob,
		TemplateTypeSonarrNotification:              defaults.SonarrNotification,
		TemplateTypeSiloPlugin:                      defaults.SiloPlugin,
	} {
		allowed := AllowedTemplateVariables(templateType)
		if template.Title == "" || template.Message == "" || !validateTemplateVariables(template.Title, allowed) || !validateTemplateVariables(template.Message, allowed) {
			t.Errorf("the built-in %s template = %+v", templateType, template)
		}
	}
}

func TestUpgradeOldDefaultTemplates(t *testing.T) {
	old, current := oldDefaultTemplatesV0(), DefaultNotificationTemplates()
	templates := old
	templates.Autodownload = oldDefaultTemplatesV1Draft().Autodownload
	templates.DownloadQueue.Enabled = false
	templates.SiloPlugin.Title = "My own title"

	upgradeOldDefaultTemplates(&templates)
	if templates.DownloadQueue.Title != current.DownloadQueue.Title || templates.DownloadQueue.Message != current.DownloadQueue.Message || templates.DownloadQueue.Enabled {
		t.Errorf("DownloadQueue = %+v, want the new text and still off", templates.DownloadQueue)
	}
	if templates.SiloPlugin.Title != "My own title" || templates.SiloPlugin.Message != old.SiloPlugin.Message {
		t.Errorf("SiloPlugin = %+v, a changed template should stay as it is", templates.SiloPlugin)
	}
	if templates.AppStartup != current.AppStartup || templates.Autodownload != current.Autodownload {
		t.Errorf("AppStartup = %+v, Autodownload = %+v, want the new ones", templates.AppStartup, templates.Autodownload)
	}

	// The beta's Auto Download message
	templates = current
	templates.Autodownload = oldDefaultTemplatesV1Beta().Autodownload
	upgradeOldDefaultTemplates(&templates)
	if templates != current {
		t.Errorf("Autodownload = %+v, want the new one", templates.Autodownload)
	}
	// The Download Queue title before it lost "Download Queue •", and the App Startup message before it changed
	templates = current
	templates.DownloadQueue = oldDefaultTemplatesV1Beta2().DownloadQueue
	templates.AppStartup.Message = oldDefaultTemplatesV1Beta2().AppStartup.Message
	upgradeOldDefaultTemplates(&templates)
	if templates.DownloadQueue.Title != current.DownloadQueue.Title || templates.AppStartup.Message != current.AppStartup.Message {
		t.Errorf("DownloadQueue.Title = %q, AppStartup.Message = %q, want the new ones", templates.DownloadQueue.Title, templates.AppStartup.Message)
	}

	// The Auto Download template before it had a From line
	templates = current
	templates.Autodownload.Title, templates.Autodownload.Message = oldAutodownloadTitle, oldAutodownloadMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.Autodownload != current.Autodownload {
		t.Errorf("Autodownload = %+v, want the new one", templates.Autodownload)
	}

	// The Sonarr template before it had a From line
	templates = current
	templates.SonarrNotification.Title, templates.SonarrNotification.Message = oldSonarrTitle, oldSonarrMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.SonarrNotification != current.SonarrNotification {
		t.Errorf("SonarrNotification = %+v, want the new one", templates.SonarrNotification)
	}

	// The Silo Plugin template before it had a From line
	templates = current
	templates.SiloPlugin.Title, templates.SiloPlugin.Message = "Silo Plugin • {{ReasonTitle}}", oldAutodownloadMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.SiloPlugin != current.SiloPlugin {
		t.Errorf("SiloPlugin = %+v, want the new one", templates.SiloPlugin)
	}

	// The Media Item Missing template, which turns on Include Image too
	templates = current
	templates.CheckForMediaItemChangesJob = oldItemMissingTemplate
	upgradeOldDefaultTemplates(&templates)
	if templates.CheckForMediaItemChangesJob != current.CheckForMediaItemChangesJob {
		t.Errorf("CheckForMediaItemChangesJob = %+v, want the new one", templates.CheckForMediaItemChangesJob)
	}

	// The saved item title before it lost "Saved Item •"
	templates = current
	templates.NewSetsAvailableForSavedItems.Title = "Saved Item • New Sets Available"
	upgradeOldDefaultTemplates(&templates)
	if templates.NewSetsAvailableForSavedItems != current.NewSetsAvailableForSavedItems {
		t.Errorf("NewSetsAvailableForSavedItems = %+v, want the new one", templates.NewSetsAvailableForSavedItems)
	}

	// The ignored item template before it listed the sets
	templates = current
	templates.NewSetsAvailableForIgnoredItems.Title, templates.NewSetsAvailableForIgnoredItems.Message = oldIgnoredItemTitle, oldIgnoredItemMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.NewSetsAvailableForIgnoredItems != current.NewSetsAvailableForIgnoredItems {
		t.Errorf("NewSetsAvailableForIgnoredItems = %+v, want the new one", templates.NewSetsAvailableForIgnoredItems)
	}

	// The Favorite Creators template before it had a From line
	templates = current
	templates.NewItemAutoDownload.Title, templates.NewItemAutoDownload.Message = oldFavoriteCreatorsTitle, oldAutodownloadMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.NewItemAutoDownload != current.NewItemAutoDownload {
		t.Errorf("NewItemAutoDownload = %+v, want the new one", templates.NewItemAutoDownload)
	}

	// The Download Queue message before it ended with {{Note}}
	templates = current
	templates.DownloadQueue.Message = oldDownloadQueueMessage
	upgradeOldDefaultTemplates(&templates)
	if templates.DownloadQueue != current.DownloadQueue {
		t.Errorf("DownloadQueue = %+v, want the new one", templates.DownloadQueue)
	}
}
