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
	want := "Animals is new in Movies, and willtong93 is one of your favorite creators, so aura applied their set."
	if vars["ReasonTitle"] != "Set Applied" || vars["Reason"] != want {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["SetID"] != "123" || vars["SetCreator"] != "willtong93" || vars["MediaItemTitle"] != "Animals" {
		t.Errorf("vars = %+v", vars)
	}

	// Run for All Items, with warnings
	applied.Warnings = []string{"Poster: not found"}
	vars = TemplateVars_NewItemAutoDownload(item, set, applied, false)
	if vars["ReasonTitle"] != "Set Applied With Warnings" || !strings.HasPrefix(vars["Reason"], "Animals had no saved set") || !strings.HasSuffix(vars["Reason"], "Warnings:\n- Poster: not found") {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
}
