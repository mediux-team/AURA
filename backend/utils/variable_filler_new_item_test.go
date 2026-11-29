package utils

import (
	"aura/models"
	"strings"
	"testing"
)

func TestTemplateVarsNewItemAutoDownload(t *testing.T) {
	item := models.MediaItem{Title: "Animals", LibraryTitle: "Movies"}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "123", Creator: "willtong93"}}}
	applied := DownloadOutcome{Applied: []models.ImageFile{{ID: "p", Type: "poster"}}}

	vars := TemplateVars_NewItemAutoDownload(item, set, applied, true)
	want := "Animals is new in Movies, and willtong93 is your highest ranked favorite creator with a set for it.\n\nPoster was successfully downloaded."
	if vars["ReasonTitle"] != "1 Image Downloaded" || vars["Reason"] != want {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["SetID"] != "123" || vars["SetCreator"] != "willtong93" || vars["MediaItemTitle"] != "Animals" {
		t.Errorf("vars = %+v", vars)
	}

	// Run for All Items, with warnings
	applied.Warnings = []string{"Poster: not found"}
	vars = TemplateVars_NewItemAutoDownload(item, set, applied, false)
	if vars["ReasonTitle"] != "1 Image Downloaded With Warnings" || !strings.HasPrefix(vars["Reason"], "Animals had no saved set, and willtong93 is your highest") || !strings.HasSuffix(vars["Reason"], "Warnings:\n- Poster: not found") {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}

	// A creator you follow, and sets that fill in the types the first set doesn't have
	for _, tc := range []struct {
		pick  models.FavoritePick
		types models.SelectedTypes
		want  string
	}{
		{models.FavoritePick{Followed: true}, models.SelectedTypes{Poster: true}, "Animals is new in Movies, and willtong93, a creator you follow on MediUX, has a set for it."},
		{models.FavoritePick{FillsFor: "r3draid3r04"}, models.SelectedTypes{SeasonPoster: true, Titlecard: true}, "r3draid3r04's set doesn't have Season Posters and Titlecards, so they came from willtong93, the next creator with them."},
		{models.FavoritePick{FillsFor: "r3draid3r04"}, models.SelectedTypes{Backdrop: true}, "r3draid3r04's set doesn't have a Backdrop, so it came from willtong93, the next creator with one."},
	} {
		set.FavoritePick, set.SelectedTypes = &tc.pick, tc.types
		if got := favoritePickWhy(item, set, true); got != tc.want {
			t.Errorf("why = %q, want %q", got, tc.want)
		}
	}
}
