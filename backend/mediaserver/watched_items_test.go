package mediaserver

import (
	"aura/models"
	"slices"
	"testing"
)

func TestNewWatchedSets(t *testing.T) {
	set := func(id, creator string) models.SetRef {
		return models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Creator: creator}}}
	}
	sets := []models.SetRef{set("1", "a"), set("2", "b"), set("3", "hidden"), set("4", "c")}

	newSets, known := newWatchedSets([]string{"1", "2"}, sets, map[string]bool{"hidden": true})
	if len(newSets) != 1 || newSets[0].ID != "4" {
		t.Errorf("new sets = %+v, want only 4, a hidden creator's set isn't new to you", newSets)
	}
	if !slices.Equal(known, []string{"1", "2", "3", "4"}) {
		t.Errorf("known = %v, want every set", known)
	}

	// Nothing new the next time
	if newSets, again := newWatchedSets(known, sets, nil); len(newSets) != 0 || len(again) != len(known) {
		t.Errorf("new sets = %+v, known = %v", newSets, again)
	}
}

func TestSavedSets(t *testing.T) {
	item := models.MediaItem{DBSavedSets: []models.DBSavedSet{{ID: "1", Creator: "willtong93"}, {ID: "9", Creator: "gone"}}}
	sets := []models.SetRef{{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "1", Title: "GoT Set", Creator: "willtong93"}}}}
	saved := SavedSets(item, sets)
	if len(saved) != 2 || saved[0].Title != "GoT Set" || saved[1].Title != "Set 9" || saved[1].Creator != "gone" {
		t.Errorf("saved = %+v", saved)
	}
}
