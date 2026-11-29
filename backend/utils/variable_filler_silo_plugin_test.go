package utils

import (
	"aura/config"
	"aura/models"
	"testing"
)

func TestTemplateVarsSiloPlugin(t *testing.T) {
	config.AppName = "aura"
	season := 2
	item := models.MediaItem{Title: "Show"}
	set := models.DBPosterSetDetail{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{Creator: "willtong93"}}}
	applied := DownloadOutcome{Applied: []models.ImageFile{{Type: "poster"}}}

	for _, tc := range []struct {
		pick       *models.SiloPick
		why, label string
	}{
		{&models.SiloPick{Image: models.ImageFile{Type: "poster"}}, "You picked the Poster from this set in Silo, so aura saved the set.", "Silo Plugin, Picked in Silo"},
		{&models.SiloPick{Image: models.ImageFile{Type: "season_poster", SeasonNumber: &season}, WholeSet: true},
			"You picked the Season 2 Poster from this set in Silo, so aura saved the set with your Download Defaults.", "Silo Plugin, Picked in Silo"},
		{&models.SiloPick{Image: models.ImageFile{Type: "backdrop"}, Refresh: true},
			"Silo used the Backdrop from this set on a refresh, and willtong93 is one of your favorite creators, so aura saved the set.", "Silo Plugin, Silo Refresh"},
		{nil, "Silo used an image from this set through the aura plugin, so aura saved the set.", "Silo Plugin"},
	} {
		set.SiloPick = tc.pick
		vars := TemplateVars_SiloPlugin(item, set, applied)
		if vars["ReasonTitle"] != "1 Image Downloaded" || vars["Reason"] != tc.why+"\n\nPoster was successfully downloaded." || SiloSourceLabel(set) != tc.label {
			t.Errorf("title %q, reason %q, label %q", vars["ReasonTitle"], vars["Reason"], SiloSourceLabel(set))
		}
	}
}
