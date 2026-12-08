package config

import (
	"aura/logging"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// PrintDetails writes the config, without secrets. The console shows a summary, the log file has all of it.
func (config *Config) PrintDetails() {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Configuration Details")
	logAction := ld.AddAction("Configuration Details", logging.LevelDebug)
	ctx = logging.WithCurrentAction(ctx, logAction)

	sanitizedConfig := config.SanitizeConfig(ctx)
	for key, value := range map[string]any{
		"Authentication Details": sanitizedConfig.Auth,
		"Logging":                sanitizedConfig.Logging,
		"Media Servers":          sanitizedConfig.MediaServers,
		"MediUX":                 sanitizedConfig.Mediux,
		"Jobs":                   sanitizedConfig.Jobs,
		"Images":                 sanitizedConfig.Images,
		"TMDB":                   sanitizedConfig.TMDB,
		"Labels and Tags":        sanitizedConfig.LabelsAndTags,
		"Notifications":          sanitizedConfig.Notifications,
		"Sonarr and Radarr Apps": sanitizedConfig.SonarrRadarr,
		"User Preferences":       sanitizedConfig.UserPreferences,
	} {
		logAction.AppendResult(key, value)
	}
	logAction.Done(config.summary())
	ld.Log()
}

// summary is the config in a few words, like "1 Silo media server, 4 libraries, 4 Sonarr/Radarr apps, log level TRACE"
func (config *Config) summary() string {
	servers := map[string]int{}
	libraries := 0
	for _, server := range config.MediaServers {
		if server.Enabled || server.ID == config.MainMediaServer {
			servers[server.Type]++
			libraries += len(server.Libraries)
		}
	}
	parts := []string{}
	for _, kind := range slices.Sorted(maps.Keys(servers)) {
		parts = append(parts, fmt.Sprintf("%d %s media server%s", servers[kind], kind, plural(servers[kind])))
	}
	if libraries == 1 {
		parts = append(parts, "1 library")
	} else {
		parts = append(parts, fmt.Sprintf("%d libraries", libraries))
	}
	if apps := len(config.SonarrRadarr.Applications); apps > 0 {
		parts = append(parts, fmt.Sprintf("%d Sonarr/Radarr app%s", apps, plural(apps)))
	}
	if config.Notifications.Enabled {
		providers := len(config.Notifications.Providers)
		parts = append(parts, fmt.Sprintf("%d notification provider%s", providers, plural(providers)))
	}
	parts = append(parts, "log level "+config.Logging.Level)
	return strings.Join(parts, ", ")
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}
