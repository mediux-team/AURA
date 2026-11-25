package utils

import (
	"aura/models"
	"strings"
	"testing"
)

func TestTemplateVarsSiloPlugin(t *testing.T) {
	item := models.MediaItem{Title: "Carrie"}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "59977", Creator: "willtong93"}}}

	vars := TemplateVars_SiloPlugin(item, set, DownloadOutcome{Applied: []models.ImageFile{{ID: "p", Type: "poster"}}})
	if vars["ReasonTitle"] != "Set Saved" || !strings.HasPrefix(vars["Reason"], "Silo used an image from this set through the aura plugin") {
		t.Errorf("reason = %q, %q", vars["ReasonTitle"], vars["Reason"])
	}
	if vars["SetID"] != "59977" || vars["MediaItemTitle"] != "Carrie" {
		t.Errorf("vars = %+v", vars)
	}

	vars = TemplateVars_SiloPlugin(item, set, DownloadOutcome{Failed: []models.ImageFile{{ID: "p", Type: "poster"}}, Errors: []string{"Poster: failed"}, Warnings: []string{"Backdrop: slow"}})
	if vars["ReasonTitle"] != "Image Failed" || !strings.Contains(vars["Reason"], "- Poster: failed") || !strings.Contains(vars["Reason"], "- Backdrop: slow") {
		t.Errorf("errors = %q %q", vars["ReasonTitle"], vars["Reason"])
	}
}
