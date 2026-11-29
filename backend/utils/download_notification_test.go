package utils

import (
	"aura/config"
	"aura/models"
	"testing"
)

func TestTemplateVarsDownloadWindow(t *testing.T) {
	config.AppName = "aura"
	n := func(v int) *int { return &v }
	poster := models.ImageFile{Type: "poster"}
	backdrop := models.ImageFile{Type: "backdrop"}
	season1 := models.ImageFile{Type: "season_poster", SeasonNumber: n(1)}
	season2 := models.ImageFile{Type: "season_poster", SeasonNumber: n(2)}
	specials := models.ImageFile{Type: "season_poster", SeasonNumber: n(0)}
	titlecard := models.ImageFile{Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(3)}
	slow := "MediUX asked aura to slow down"

	for _, tc := range []struct {
		name, title, reason, result string
		o                           DownloadOutcome
	}{
		{"one image", "1 Image Downloaded", "Poster was successfully downloaded.", ResultSuccess,
			DownloadOutcome{Applied: []models.ImageFile{poster}}},
		{"several kinds", "6 Images Downloaded", "Poster, Backdrop, 2 Season Posters, Specials Poster and Titlecard were successfully downloaded.", ResultSuccess,
			DownloadOutcome{Applied: []models.ImageFile{poster, backdrop, season1, season2, specials, titlecard}}},
		{"warnings", "2 Images Downloaded With Warnings", "Poster and Backdrop were successfully downloaded.\n\nWarnings:\n- Couldn't save the poster locally", ResultWarning,
			DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}, Warnings: []string{"Couldn't save the poster locally"}}},
		{"some failed", "1 Image Downloaded, 1 Image Failed", "Poster was successfully downloaded.\n\nBackdrop failed to download.\n\nReason: " + slow + "\naura will try it again automatically.", ResultWarning,
			DownloadOutcome{Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{backdrop}, FailedReasons: []string{slow}, Errors: []string{"x"}, Retrying: true}},
		{"all failed, different reasons", "2 Images Failed to Download", "Backdrop and Season Poster failed to download.\n\nReasons:\n- Backdrop: " + slow + "\n- Season 2 Poster: Plex returned a 502\nRetry them from the Failed tab on the Download Queue page.", ResultError,
			DownloadOutcome{Failed: []models.ImageFile{backdrop, season2}, FailedReasons: []string{slow, "Plex returned a 502"}, Errors: []string{"x", "y"}}},
		{"set failed", "Set Failed to Download", "Reason: MediUX didn't return the set\nRetry it from the Failed tab on the Download Queue page.", ResultError,
			DownloadOutcome{Errors: []string{"MediUX didn't return the set"}}},
	} {
		vars := TemplateVars_DownloadWindow(models.MediaItem{Title: "Item"}, models.DBPosterSetDetail{}, tc.o)
		if vars["ReasonTitle"] != tc.title || vars["Reason"] != tc.reason || tc.o.PartialResult() != tc.result {
			t.Errorf("%s: title %q, reason %q, result %q", tc.name, vars["ReasonTitle"], vars["Reason"], tc.o.PartialResult())
		}
	}

	if !(DownloadOutcome{}).Empty() || (DownloadOutcome{Errors: []string{"x"}}).Empty() {
		t.Error("only an outcome with nothing applied and nothing failed is empty")
	}
}

func TestTemplateVarsAppStartup(t *testing.T) {
	before, beforeName := config.Current, config.MediaServerName
	t.Cleanup(func() { config.Current, config.MediaServerName = before, beforeName })

	main := config.Config_MediaServer{ID: "main", Name: "Plex", Type: "Plex", Enabled: true}
	config.Current.MediaServer = main
	config.Current.MainMediaServer = "main"
	config.Current.MediaServers = []config.Config_MediaServer{main}
	config.MediaServerName = "MooseBoxx"
	if vars := TemplateVars_AppStartup("aura", "1.0.0", 8888); vars["MediaServers"] != "MooseBoxx (Plex)" || vars["MediaServerLabel"] != "Media Server" {
		t.Errorf("one server = %q, %q", vars["MediaServerLabel"], vars["MediaServers"])
	}

	config.Current.MediaServers = append(config.Current.MediaServers,
		config.Config_MediaServer{ID: "home", Name: "Home", Type: "Jellyfin", Enabled: true},
		config.Config_MediaServer{ID: "off", Name: "Off", Type: "Emby", Enabled: false})
	if vars := TemplateVars_AppStartup("aura", "1.0.0", 8888); vars["MediaServers"] != "MooseBoxx (Plex), Home (Jellyfin)" || vars["MediaServerLabel"] != "Media Servers" {
		t.Errorf("more servers = %q, %q", vars["MediaServerLabel"], vars["MediaServers"])
	}
}
