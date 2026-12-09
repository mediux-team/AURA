package utils

import (
	"aura/config"
	"aura/models"
	"fmt"
	"strings"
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

func TestTemplateVarsUpgradeByTypeList(t *testing.T) {
	set := models.DBPosterSetDetail{
		PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Creator: "Recker_Man"}},
		Upgrades: []models.TypeUpgrade{
			{Type: "poster", FromCreator: "willtong93", FromFavorite: true},
			{Type: "season_poster", FromCreator: "willtong93", FromFavorite: true, TypeList: true},
			{Type: "titlecard", FromCreator: "willtong93", FromFavorite: true, TypeList: true},
		},
	}
	vars := TemplateVars_Upgrade(models.MediaItem{Title: "A Knight of the Seven Kingdoms"}, set, DownloadOutcome{})
	// The types ranked by their own lists say so
	want := "Moved Poster from willtong93 to Recker_Man, who ranks higher in your favorite creators.\n" +
		"Moved Season Posters and Titlecards from willtong93 to Recker_Man, who ranks higher in your favorite creators for Season Posters and Titlecards."
	if !strings.HasPrefix(vars["Reason"], want) {
		t.Errorf("reason %q", vars["Reason"])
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

func TestTemplateVarsNewSetsAvailableForIgnoredItems(t *testing.T) {
	config.AppName = "aura"
	item := models.MediaItem{Title: "Dune"}
	set := func(creator string) models.SetRef {
		return models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Title: "Dune Set", Creator: creator}}}
	}
	one := []models.SetRef{set("r3draid3r04")}
	seven := []models.SetRef{}
	for i := range 7 {
		seven = append(seven, set(fmt.Sprintf("creator%d", i)))
	}

	vars := TemplateVars_NewSetsAvailableForIgnoredItems(item, one, false)
	if vars["ReasonTitle"] != "Sets Now Available" || vars["Reason"] != "Dune now has 1 set on MediUX. You ignored it until a set was available, so aura is no longer ignoring it.\n\nSet:\n- Dune Set by r3draid3r04" {
		t.Errorf("until a set = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	vars = TemplateVars_NewSetsAvailableForIgnoredItems(item, seven, true)
	if vars["ReasonTitle"] != "New Sets Available" || !strings.HasPrefix(vars["Reason"], "Dune has 7 new sets on MediUX since you ignored it, so aura is no longer ignoring it.\n\nNew Sets:\n- Dune Set by creator0") ||
		!strings.HasSuffix(vars["Reason"], "- Dune Set by creator4\n- and 2 more") {
		t.Errorf("until a new set = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
}

func TestTemplateVarsNewSetsAvailableForSavedItems(t *testing.T) {
	config.AppName = "aura"
	set := func(title, creator string) models.SetRef {
		return models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Title: title, Creator: creator}}}
	}
	item := models.MediaItem{Title: "Game of Thrones"}
	newSets := []models.SetRef{set("GoT Set", "r3draid3r04")}

	vars := TemplateVars_NewSetsAvailableForSavedItems(item, newSets, []models.SetRef{set("GoT Set", "willtong93")})
	want := "Game of Thrones has 1 new set on MediUX since aura last checked.\n\nNew Set:\n- GoT Set by r3draid3r04\n\nSaved: GoT Set by willtong93"
	if vars["ReasonTitle"] != "New Sets Available" || vars["Reason"] != want {
		t.Errorf("one saved set = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	vars = TemplateVars_NewSetsAvailableForSavedItems(item, newSets, []models.SetRef{set("GoT Set", "willtong93"), set("GoT Titlecards", "lizardply")})
	if !strings.HasSuffix(vars["Reason"], "Saved:\n- GoT Set by willtong93\n- GoT Titlecards by lizardply") {
		t.Errorf("two saved sets = %q", vars["Reason"])
	}
}

func TestTemplateVarsCheckForMediaItemChangesJob(t *testing.T) {
	config.AppName, config.MediaServerName = "aura", "MooseBoxx"
	item := models.MediaItem{Title: "Dune", LibraryTitle: "Movies"}
	saved := []models.SetRef{{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Title: "Dune Set", Creator: "r3draid3r04"}}}}

	vars := TemplateVars_CheckForMediaItemChangesJob(item, saved, false)
	want := "Dune wasn't found in Movies on MooseBoxx. It has saved sets, so aura is keeping them. Check that it still exists. If it was removed, delete its saved sets on the Saved Items page.\n\nSaved: Dune Set by r3draid3r04"
	if vars["ReasonTitle"] != "Item Missing from Media Server" || vars["Reason"] != want {
		t.Errorf("saved = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	vars = TemplateVars_CheckForMediaItemChangesJob(item, nil, true)
	if vars["Reason"] != "Dune wasn't found in Movies on MooseBoxx, so aura stopped ignoring it. If it comes back and you still want it ignored, ignore it again." {
		t.Errorf("ignored = %q", vars["Reason"])
	}
}
