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
	titlecard := models.ImageFile{ID: "e1", Type: "titlecard", SeasonNumber: season(1), EpisodeNumber: season(1)}
	set := models.DBPosterSetDetail{
		PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "set", Creator: "willtong93"}},
		OnlyImages: []models.QueuedImage{
			{ID: "p", Type: "poster", ReasonTitle: "Image Updated", Reason: "Newer image"},
			{ID: "e1", Type: "titlecard", ReasonTitle: "Episode Added", Reason: "Sonarr downloaded the episode"},
		},
	}

	vars := TemplateVars_AutodownloadSet(item, set, DownloadOutcome{Applied: []models.ImageFile{poster, titlecard}})
	if vars["ReasonTitle"] != "Updated" || vars["Reason"] != "willtong93 updated this set on MediUX. Show changed on your media server.\n\nApplied:\n- Poster (Image Updated)\n- S01E01 Titlecard (Episode Added)" {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["ImageType"] != "poster, titlecard" || vars["ImageName"] != "Poster, S01E01 Titlecard" {
		t.Errorf("ImageType = %q, ImageName = %q, want both images", vars["ImageType"], vars["ImageName"])
	}

	// Only the episode changed, the set didn't
	vars = TemplateVars_AutodownloadSet(item, set, DownloadOutcome{Applied: []models.ImageFile{titlecard}})
	if vars["Reason"] != "Show changed on your media server.\n\nApplied:\n- S01E01 Titlecard (Episode Added)" {
		t.Errorf("reason = %q", vars["Reason"])
	}

	// One applied and one failed
	vars = TemplateVars_AutodownloadSet(item, set, DownloadOutcome{
		Applied: []models.ImageFile{poster}, Failed: []models.ImageFile{titlecard}, Errors: []string{"S01E01 Titlecard: failed"}, Retrying: true,
	})
	if vars["ReasonTitle"] != "1 of 2 Updates Failed" || vars["Reason"] != "willtong93 updated this set on MediUX. Show changed on your media server.\n\nApplied:\n- Poster (Image Updated)\n\nFailed:\n- S01E01 Titlecard: failed\n\naura will try it again automatically." {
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
