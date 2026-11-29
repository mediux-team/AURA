package utils

import (
	"aura/config"
	"aura/models"
	"testing"
	"time"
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

func TestTemplateVarsUpgrade(t *testing.T) {
	n := func(v int) *int { return &v }
	set := models.DBPosterSetDetail{
		PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Creator: "r3draid3r04"}},
		Upgrades: []models.TypeUpgrade{
			{Type: "poster", FromCreator: "willtong93", FromFavorite: true},
			{Type: "backdrop", FromCreator: "willtong93", FromFavorite: true},
			{Type: "season_poster", FromCreator: "someone"},
			{Type: "titlecard"},
		},
		RemovedSets: []string{"willtong93"},
	}
	// The added titlecards are downloaded too
	o := DownloadOutcome{Applied: []models.ImageFile{{Type: "poster"}, {Type: "backdrop"}, {Type: "season_poster", SeasonNumber: n(1)}, {Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(1)}, {Type: "titlecard", SeasonNumber: n(1), EpisodeNumber: n(2)}}}
	vars := TemplateVars_Upgrade(models.MediaItem{Title: "Game of Thrones"}, set, o)
	want := "Moved Poster and Backdrop from willtong93 to r3draid3r04, who ranks higher in your favorite creators.\n" +
		"Moved Season Posters from someone to r3draid3r04.\n" +
		"Added Titlecards, which Game of Thrones didn't have yet.\n\n" +
		"Poster, Backdrop, Season Poster and 2 Titlecards were successfully downloaded."
	if vars["ReasonTitle"] != "5 Images Downloaded" || vars["Reason"] != want {
		t.Errorf("title %q, reason %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["Note"] != "willtong93's set was removed from your saved sets, as it has no image types left." {
		t.Errorf("note = %q", vars["Note"])
	}
	if vars := TemplateVars_DownloadWindow(models.MediaItem{}, set, o); vars["Note"] != "" {
		t.Errorf("the Download Window has no note, got %q", vars["Note"])
	}
}

func TestRetryLine(t *testing.T) {
	config.AppName = "aura"
	one := []models.ImageFile{{Type: "backdrop"}}
	for _, tc := range []struct {
		o    DownloadOutcome
		want string
	}{
		{DownloadOutcome{Failed: one, Retrying: true, RetryIn: 10 * time.Minute}, "aura will try it again in 10 minutes."},
		{DownloadOutcome{Failed: one, Retrying: true, RetryIn: 2*time.Hour - 20*time.Second}, "aura will try it again in 2 hours."},
		{DownloadOutcome{Failed: one, Retrying: true, RetryIn: 90 * time.Minute}, "aura will try it again in 1 hour 30 minutes."},
		{DownloadOutcome{Failed: one, GaveUp: true, Tries: 3}, "aura tried 3 times and won't try again. Retry it from the Failed tab on the Download Queue page."},
		{DownloadOutcome{Failed: append(one, one...)}, "Retry them from the Failed tab on the Download Queue page."},
	} {
		if got := tc.o.retryLine(); got != tc.want {
			t.Errorf("retryLine = %q, want %q", got, tc.want)
		}
	}
}

func TestTemplateVarsRedownload(t *testing.T) {
	config.AppName = "aura"
	poster, backdrop := models.ImageFile{Type: "poster"}, models.ImageFile{Type: "backdrop"}
	slow := "MediUX asked aura to slow down"
	for _, tc := range []struct {
		title, reason string
		o             DownloadOutcome
	}{
		{"2 Images Redownloaded", "Poster and Backdrop were successfully redownloaded.", DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}}},
		{"1 Image Redownloaded, 1 Image Failed", "Poster was successfully redownloaded.\n\nBackdrop failed to redownload.\n\nReason: " + slow + "\nRetry it from the Failed tab on the Download Queue page.",
			DownloadOutcome{Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{backdrop}, FailedReasons: []string{slow}, Errors: []string{"x"}}},
		{"1 Image Failed to Redownload", "Backdrop failed to redownload.\n\nReason: " + slow + "\nRetry it from the Failed tab on the Download Queue page.",
			DownloadOutcome{Failed: []models.ImageFile{backdrop}, FailedReasons: []string{slow}, Errors: []string{"x"}}},
		{"Set Failed to Redownload", "Reason: " + slow + "\nRetry it from the Failed tab on the Download Queue page.", DownloadOutcome{Errors: []string{slow}}},
	} {
		vars := TemplateVars_Redownload(models.MediaItem{}, models.DBPosterSetDetail{}, tc.o)
		if vars["ReasonTitle"] != tc.title || vars["Reason"] != tc.reason {
			t.Errorf("title %q, reason %q", vars["ReasonTitle"], vars["Reason"])
		}
	}
}
