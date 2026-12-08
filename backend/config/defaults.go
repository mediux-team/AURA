package config

// DefaultNotificationFooter is the built-in line at the bottom of every notification
const DefaultNotificationFooter = "{{AppName}} {{AppVersion}} • {{Library}} | {{DateTime}}"

func DefaultNotificationTemplates() Config_NotificationTemplate {
	return Config_NotificationTemplate{
		AppStartup: Config_CustomNotification{
			Enabled: true,
			Title:   "{{AppName}} • Started",
			Message: "{{AppName}} has started successfully.{{NewLine}}{{MediaServerLabel}}: {{MediaServers}}",
		},
		TestNotification: Config_CustomNotification{
			Enabled: true,
			Title:   "{{AppName}} • Test Notification",
			Message: "Notifications from {{AppName}} are working. Downloads, updates and alerts will show up here.",
		},
		Autodownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}",
			IncludeImage: true,
		},
		DownloadQueue: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}{{NewLine}}{{NewLine}}{{Note}}",
			IncludeImage: true,
		},
		NewItemAutoDownload: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}",
			IncludeImage: true,
		},
		NewSetsAvailableForIgnoredItems: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}",
			IncludeImage: true,
		},
		NewSetsAvailableForSavedItems: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}",
			IncludeImage: true,
		},
		CheckForMediaItemChangesJob: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}",
			IncludeImage: true,
		},
		SonarrNotification: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}",
			IncludeImage: true,
		},
		SiloPlugin: Config_CustomNotification{
			Enabled:      true,
			Title:        "{{ReasonTitle}}",
			Message:      "{{Reason}}{{NewLine}}{{NewLine}}Set: {{SetTitle}}{{NewLine}}From: {{Source}}",
			IncludeImage: true,
		},
	}
}

func DefaultConfig() Config {
	return Config{
		Auth: Config_Auth{
			Enabled:             false,
			PasswordEnabled:     true,
			SessionCookieSecure: "auto",
		},
		Logging: Config_Logging{
			Level:     "INFO",
			KeepDays:  7,
			KeepFiles: 7,
		},
		Mediux: Config_Mediux{
			DownloadQuality: "optimized",
		},
		Jobs: DefaultJobsConfig(),
		Backups: Config_Backups{
			Keep: 7,
		},
		Images: Config_Images{
			CacheImages: Config_CacheImages{
				Enabled: false,
			},
			SaveImagesLocally: Config_SaveImagesLocally{
				Enabled:       false,
				NameTemplates: DefaultImageNameTemplates(),
			},
		},
		Notifications: Config_Notifications{
			Enabled:              false,
			Providers:            []Config_Notification_Provider{},
			NotificationTemplate: DefaultNotificationTemplates(),
			Footer:               DefaultNotificationFooter,
		},
		UserPreferences: DefaultUserPreferences(),
	}
}

// Image types that can be selected in the Download Modal
var DownloadImageTypes = []string{"poster", "backdrop", "season_poster", "special_season_poster", "titlecard", "collection_poster", "collection_backdrop"}

func DefaultUserPreferences() Config_UserPreferences {
	return Config_UserPreferences{
		DownloadDefaults:                 append([]string{}, DownloadImageTypes...),
		ShowOnlyDownloadDefaults:         false,
		ShowDateModified:                 false,
		DefaultAutoAddNewCollectionItems: false,
		DefaultAutoUpgrade:               true,
		DefaultCollectionAutoDownload:    true,
		DefaultAddToDBOnly:               false,
		AutoDownloadNewItems:             false,
		AutoUpgradeSets:                  false,
		FavoriteCreators:                 []string{},
		PageViews:                        map[string]map[string]any{},
		SimultaneousDownloads:            DefaultSimultaneousDownloads,
		HomePage:                         HomePages[0],
		RotateSearchHints:                true,
	}
}

var JobDefaults = struct {
	AutoDownload                    JobSettingDefault
	RefreshMediaItemsAndCollections JobSettingDefault
	CheckForMediaItemChanges        JobSettingDefault
	CheckForNewMediaItems           JobSettingDefault
	HandleTempIgnoredItems          JobSettingDefault
	RefreshMediuxCreators           JobSettingDefault
	BackupDatabase                  JobSettingDefault
	UpgradeSavedSets                JobSettingDefault
	CheckMediuxForUpdatedSets       JobSettingDefault
	KeepMediuxSignedIn              JobSettingDefault
}{
	AutoDownload:                    JobSettingDefault{Enabled: true, Cron: "0 0 * * *"},
	RefreshMediaItemsAndCollections: JobSettingDefault{Enabled: true, Cron: "0 4 * * *"},
	CheckForMediaItemChanges:        JobSettingDefault{Enabled: true, Cron: "0 */6 * * *"},
	CheckForNewMediaItems:           JobSettingDefault{Enabled: true, Cron: "*/10 * * * *"},
	HandleTempIgnoredItems:          JobSettingDefault{Enabled: true, Cron: "0 */6 * * *"},
	RefreshMediuxCreators:           JobSettingDefault{Enabled: true, Cron: "0 23 * * *"},
	BackupDatabase:                  JobSettingDefault{Enabled: true, Cron: "0 3 * * *"},
	UpgradeSavedSets:                JobSettingDefault{Enabled: true, Cron: "0 4 * * *"},
	CheckMediuxForUpdatedSets:       JobSettingDefault{Enabled: true, Cron: UpdatedSetsSchedules[0].Cron},
	KeepMediuxSignedIn:              JobSettingDefault{Enabled: true, Cron: "0 * * * *"},
}

// JobSchedule is a schedule a job can be set to
type JobSchedule struct {
	Label string `json:"label"`
	Cron  string `json:"cron"`
}

// UpdatedSetsSchedules are the schedules Check MediUX for Updated Sets can be set to
var UpdatedSetsSchedules = []JobSchedule{
	{Label: "Every hour", Cron: "0 * * * *"},
	{Label: "Every 2 hours", Cron: "0 */2 * * *"},
	{Label: "Every 6 hours", Cron: "0 */6 * * *"},
	{Label: "Every 24 hours", Cron: "0 0 * * *"},
}

func boolPtr(b bool) *bool { return new(b) }

func DefaultJobsConfig() Config_Jobs {
	return Config_Jobs{
		AutoDownload: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.AutoDownload.Enabled),
			Cron:    JobDefaults.AutoDownload.Cron,
		},
		RefreshMediaItemsAndCollections: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.RefreshMediaItemsAndCollections.Enabled),
			Cron:    JobDefaults.RefreshMediaItemsAndCollections.Cron,
		},
		CheckForMediaItemChanges: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.CheckForMediaItemChanges.Enabled),
			Cron:    JobDefaults.CheckForMediaItemChanges.Cron,
		},
		CheckForNewMediaItems: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.CheckForNewMediaItems.Enabled),
			Cron:    JobDefaults.CheckForNewMediaItems.Cron,
		},
		HandleTempIgnoredItems: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.HandleTempIgnoredItems.Enabled),
			Cron:    JobDefaults.HandleTempIgnoredItems.Cron,
		},
		RefreshMediuxCreators: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.RefreshMediuxCreators.Enabled),
			Cron:    JobDefaults.RefreshMediuxCreators.Cron,
		},
		BackupDatabase: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.BackupDatabase.Enabled),
			Cron:    JobDefaults.BackupDatabase.Cron,
		},
		UpgradeSavedSets: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.UpgradeSavedSets.Enabled),
			Cron:    JobDefaults.UpgradeSavedSets.Cron,
		},
		CheckMediuxForUpdatedSets: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.CheckMediuxForUpdatedSets.Enabled),
			Cron:    JobDefaults.CheckMediuxForUpdatedSets.Cron,
		},
		KeepMediuxSignedIn: Config_JobSetting{
			Enabled: boolPtr(JobDefaults.KeepMediuxSignedIn.Enabled),
			Cron:    JobDefaults.KeepMediuxSignedIn.Cron,
		},
	}
}
