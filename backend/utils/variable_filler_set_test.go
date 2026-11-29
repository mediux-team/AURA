package utils

import (
	"aura/models"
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
	season := func(n int) *int { return &n }
	titlecard := models.ImageFile{ID: "e1", Type: "titlecard", SeasonNumber: season(1), EpisodeNumber: season(1)}
	set := models.DBPosterSetDetail{OnlyImages: []models.QueuedImage{{ID: "e1", Type: "titlecard", Reason: "Sonarr upgraded the episode file, so aura applied its titlecard again."}}}

	vars := TemplateVars_SonarrSet(item, set, DownloadOutcome{Applied: []models.ImageFile{titlecard}})
	if vars["ReasonTitle"] != "Titlecard Applied Again" || !strings.HasPrefix(vars["Reason"], "Sonarr upgraded") || vars["Result"] != "Success" || vars["ImageName"] != "S01E01 Titlecard" {
		t.Errorf("vars = %+v", vars)
	}

	// Nothing applied, and it isn't tried again
	vars = TemplateVars_SonarrSet(item, set, DownloadOutcome{Failed: []models.ImageFile{titlecard}, Errors: []string{"S01E01 Titlecard: failed"}})
	if vars["ReasonTitle"] != "Titlecard Failed" || !strings.HasSuffix(vars["Reason"], "Retry it from the Failed tab on the Download Queue page.") || !strings.HasPrefix(vars["Result"], "Error") || vars["ImageName"] != "S01E01 Titlecard" {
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

func TestTemplateVarsNewSetsAvailableForSavedItems(t *testing.T) {
	set := func(title, creator string) models.SetRef {
		return models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Title: title, Creator: creator}}}
	}
	vars := TemplateVars_NewSetsAvailableForSavedItems(models.MediaItem{Title: "Show"}, []models.SetRef{set("Show (2020) Set", "a"), set("Show Set", "b")})
	if vars["SetCount"] != "2" || vars["SetCountText"] != "2 new sets" || vars["Reason"] != "2 new sets on MediUX:\n- Show (2020) Set by a\n- Show Set by b" {
		t.Errorf("vars = %q, %q, %q", vars["SetCount"], vars["SetCountText"], vars["Reason"])
	}
}
