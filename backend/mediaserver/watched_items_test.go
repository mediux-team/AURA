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
