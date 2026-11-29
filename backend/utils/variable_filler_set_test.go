package utils

import (
	"aura/models"
	"fmt"
	"strings"
	"testing"
)

func TestTemplateVarsAutodownloadSet(t *testing.T) {
	item := models.MediaItem{Title: "Show", LibraryTitle: "Series", Type: "show"}
	season := func(n int) *int { return &n }
	poster := models.ImageFile{ID: "p", Type: "poster"}
	backdrop := models.ImageFile{ID: "b", Type: "backdrop"}
	titlecard := models.ImageFile{ID: "e1", Type: "titlecard", SeasonNumber: season(1), EpisodeNumber: season(1)}
	changed := models.ImageFile{ID: "e3", Type: "titlecard", SeasonNumber: season(1), EpisodeNumber: season(3)}
	seasonPoster := models.ImageFile{ID: "s3", Type: "season_poster", SeasonNumber: season(3)}
	specials := models.ImageFile{ID: "s0", Type: "season_poster", SeasonNumber: season(0)}
	set := models.DBPosterSetDetail{
		PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set", Creator: "willtong93"}},
		OnlyImages: []models.QueuedImage{
			{ID: "p", Type: "poster", ReasonTitle: "Image Updated"},
			{ID: "b", Type: "backdrop", ReasonTitle: "Image Updated Since Last Download"},
			{ID: "e1", Type: "titlecard", ReasonTitle: "Episode Added"},
			{ID: "e3", Type: "titlecard", ReasonTitle: "Episode Changed", Changes: []string{"file path", "file size"}},
			{ID: "s3", Type: "season_poster", ReasonTitle: "Season Added"},
			{ID: "s0", Type: "season_poster", ReasonTitle: "Special Season Added"},
		},
	}

	// Each reason has a line, the images with the same reason share one
	vars := TemplateVars_AutodownloadSet(item, set, DownloadOutcome{Applied: []models.ImageFile{poster, backdrop, titlecard, changed, seasonPoster}})
	want := "willtong93 updated the Poster and Backdrop on MediUX.\n" +
		"Season 1 Episode 1 was added to Show.\n" +
		"Season 1 Episode 3 changed on your media server (file path and file size changed).\n" +
		"Season 3 was added to Show.\n\n" +
		"Poster, Backdrop, Season Poster and 2 Titlecards were successfully downloaded."
	if vars["ReasonTitle"] != "5 Images Downloaded" || vars["Reason"] != want {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["ImageType"] != "poster, backdrop, titlecard, season_poster" || vars["ImageName"] != "Poster, Backdrop, S01E01 Titlecard, S01E03 Titlecard, Season 03 Poster" {
		t.Errorf("ImageType = %q, ImageName = %q, want every image", vars["ImageType"], vars["ImageName"])
	}

	// Specials, a new image in the set, a new collection item, and a movie's file
	set.OnlyImages = append(set.OnlyImages,
		models.QueuedImage{ID: "n", Type: "poster", ReasonTitle: "New Image in Set"},
		models.QueuedImage{ID: "c", Type: "poster", ReasonTitle: "New Collection Item"},
		models.QueuedImage{ID: "m", Type: "poster", ReasonTitle: "Movie Info Changed", Changes: []string{"file path"}})
	for _, tc := range []struct {
		image models.ImageFile
		want  string
	}{
		{specials, "Specials were added to Show."},
		{models.ImageFile{ID: "n", Type: "poster"}, "willtong93 added the Poster to the set on MediUX."},
		{models.ImageFile{ID: "c", Type: "poster"}, "Show is new in Series, and this collection set has its images."},
		{models.ImageFile{ID: "m", Type: "poster"}, "Show changed on your media server (file path changed)."},
	} {
		if why := autodownloadWhy(item, set, []models.ImageFile{tc.image}); len(why) != 1 || why[0] != tc.want {
			t.Errorf("why = %q, want %q", why, tc.want)
		}
	}

	// One applied and one failed
	vars = TemplateVars_AutodownloadSet(item, set, DownloadOutcome{
		Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{titlecard}, FailedReasons: []string{"failed"}, Errors: []string{"S01E01 Titlecard: failed"}, Retrying: true,
	})
	if vars["ReasonTitle"] != "1 Image Downloaded, 1 Image Failed" || !strings.HasPrefix(vars["Reason"], "willtong93 updated the Poster on MediUX.\nSeason 1 Episode 1 was added to Show.\n\nPoster was successfully downloaded.\n\nTitlecard failed to download.\n\nReason: failed") {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
}

func TestTemplateVarsSonarrSet(t *testing.T) {
	item := models.MediaItem{Title: "Show"}
	n := func(v int) *int { return &v }
	episode := func(season, number int) models.ImageFile {
		return models.ImageFile{ID: fmt.Sprintf("e%d-%d", season, number), Type: "titlecard", SeasonNumber: n(season), EpisodeNumber: n(number)}
	}
	seasonPoster := models.ImageFile{ID: "s2", Type: "season_poster", SeasonNumber: n(2)}
	specials := models.ImageFile{ID: "s0", Type: "season_poster", SeasonNumber: n(0)}
	queued := func(reasonTitle string, images ...models.ImageFile) models.DBPosterSetDetail {
		set := models.DBPosterSetDetail{}
		for _, image := range images {
			set.OnlyImages = append(set.OnlyImages, models.QueuedImage{ID: image.ID, Type: image.Type, ReasonTitle: reasonTitle})
		}
		return set
	}

	for _, tc := range []struct {
		reasonTitle   string
		images        []models.ImageFile
		title, reason string
		label         string
	}{
		{"New Download", []models.ImageFile{episode(1, 3)}, "1 Image Downloaded",
			"Sonarr downloaded Season 1 Episode 3, so aura applied its titlecard.\n\nTitlecard was successfully downloaded.", "Sonarr, New Download"},
		{"New Download", []models.ImageFile{episode(1, 3), episode(1, 4)}, "2 Images Downloaded",
			"Sonarr downloaded Season 1 Episodes 3 and 4, so aura applied their titlecards.\n\n2 Titlecards were successfully downloaded.", "Sonarr, New Download"},
		{"New Download", []models.ImageFile{episode(2, 1), seasonPoster}, "2 Images Downloaded",
			"Sonarr downloaded Season 2 Episode 1, so aura applied its titlecard.\nSeason 2 is new, so aura applied its season poster too.\n\nSeason Poster and Titlecard were successfully downloaded.", "Sonarr, New Download"},
		{"New Download", []models.ImageFile{specials}, "1 Image Downloaded",
			"Specials are new, so aura applied the Specials poster.\n\nSpecials Poster was successfully downloaded.", "Sonarr, New Download"},
		{"Upgrade", []models.ImageFile{episode(1, 3)}, "1 Image Applied Again",
			"Sonarr upgraded Season 1 Episode 3's file, so aura applied its titlecard again.\n\nTitlecard was successfully applied again.", "Sonarr, Upgrade"},
		{"Upgrade", []models.ImageFile{episode(1, 9), episode(2, 1)}, "2 Images Applied Again",
			"Sonarr upgraded the files of Season 1 Episode 9 and Season 2 Episode 1, so aura applied their titlecards again.\n\n2 Titlecards were successfully applied again.", "Sonarr, Upgrade"},
	} {
		set := queued(tc.reasonTitle, tc.images...)
		vars := TemplateVars_SonarrSet(item, set, DownloadOutcome{Applied: tc.images})
		if vars["ReasonTitle"] != tc.title || vars["Reason"] != tc.reason || SonarrSourceLabel(set) != tc.label || vars["Result"] != "Success" {
			t.Errorf("title %q, reason %q, label %q", vars["ReasonTitle"], vars["Reason"], SonarrSourceLabel(set))
		}
	}

	// Nothing applied, and it isn't tried again
	set := queued("Upgrade", episode(1, 1))
	vars := TemplateVars_SonarrSet(item, set, DownloadOutcome{Failed: []models.ImageFile{episode(1, 1)}, FailedReasons: []string{"failed"}, Errors: []string{"S01E01 Titlecard: failed"}})
	if vars["ReasonTitle"] != "1 Image Failed to Apply Again" || !strings.HasSuffix(vars["Reason"], "Retry it from the Failed tab on the Download Queue page.") || !strings.HasPrefix(vars["Result"], "Error") || vars["ImageName"] != "S01E01 Titlecard" {
		t.Errorf("vars = %+v, want the error", vars)
	}
}

func TestTemplateVarsDownloadQueue(t *testing.T) {
	item := models.MediaItem{Title: "Game of Thrones"}
	images := []models.ImageFile{{ID: "1", Type: "poster"}, {ID: "2", Type: "backdrop"}, {ID: "3", Type: "poster"}}

	vars := TemplateVars_DownloadQueue(item, models.DBPosterSetDetail{}, DownloadOutcome{Applied: images})
	if vars["ReasonTitle"] != "Set Applied" || vars["Reason"] != "All 3 images were applied." {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}

	failed := DownloadOutcome{Applied: images[:1], Failed: images[1:], Errors: []string{"Backdrop: 502", "Poster: 502"}, Warnings: []string{"slow"}, Retrying: true}
	vars = TemplateVars_DownloadQueue(item, models.DBPosterSetDetail{}, failed)
	want := "Failed:\n- Backdrop: 502\n- Poster: 502\n\nWarnings:\n- slow\n\naura will try them again automatically."
	if vars["ReasonTitle"] != "2 of 3 Images Failed" || vars["Reason"] != want || failed.Result() != ResultError {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}

	// Every image failed
	failed.Applied = nil
	if title := TemplateVars_DownloadQueue(item, models.DBPosterSetDetail{}, failed)["ReasonTitle"]; title != "All 2 Images Failed" {
		t.Errorf("title = %q", title)
	}
}

func TestDownloadOutcomeOnlyImage(t *testing.T) {
	poster := models.ImageFile{ID: "poster", Type: "poster"}
	backdrop := models.ImageFile{ID: "backdrop", Type: "backdrop"}
	cases := []struct {
		name    string
		outcome DownloadOutcome
		want    string
	}{
		{"one applied", DownloadOutcome{Applied: []models.ImageFile{poster}}, "poster"},
		{"one failed", DownloadOutcome{Failed: []models.ImageFile{backdrop}}, "backdrop"},
		{"two applied", DownloadOutcome{Applied: []models.ImageFile{poster, backdrop}}, ""},
		{"one of each", DownloadOutcome{Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{backdrop}}, ""},
		{"none", DownloadOutcome{}, ""},
	}
	for _, c := range cases {
		image, ok := c.outcome.OnlyImage()
		if image.ID != c.want || ok != (c.want != "") {
			t.Errorf("%s: got %q, %v", c.name, image.ID, ok)
		}
	}
}
