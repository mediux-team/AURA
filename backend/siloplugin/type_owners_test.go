package siloplugin

import (
	"aura/models"
	"slices"
	"testing"
)

func TestTypeOwnersByType(t *testing.T) {
	season := 1
	set := func(id, creator string) models.SetRef {
		return models.SetRef{PosterSet: models.PosterSet{
			BaseSetInfo: models.BaseSetInfo{ID: id, Creator: creator, Type: "show"},
			Images: []models.ImageFile{
				{ID: id + "-poster", Type: "poster"},
				{ID: id + "-titlecard", Type: "titlecard", SeasonNumber: &season},
			},
		}}
	}
	sets := []models.SetRef{set("first-set", "first"), set("second-set", "second")}
	wanted := models.SelectedTypes{Poster: true, Titlecard: true}

	// The titlecards come from the titlecard list, the poster from the main list
	order := models.FavoriteOrder{Main: []string{"first", "second"}, ByType: map[string][]string{"titlecard": {"second"}}}
	owners := typeOwners(models.MediaItem{Type: "show"}, sets, nil, order, wanted)
	if owners["poster"] != "first-set" || owners["titlecard"] != "second-set" {
		t.Errorf("owners = %v", owners)
	}

	// A saved set keeps its types
	owners = typeOwners(models.MediaItem{Type: "show"}, sets, map[string]models.SelectedTypes{"first-set": wanted}, order, wanted)
	if owners["poster"] != "first-set" || owners["titlecard"] != "first-set" {
		t.Errorf("owners with a saved set = %v", owners)
	}
}

func TestRankImagesByType(t *testing.T) {
	sets := []models.SetRef{
		{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "first-set", Creator: "first", Type: "movie"}}},
		{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: "second-set", Creator: "second", Type: "movie"}}},
	}
	images := []Image{
		{ID: "first-poster", Kind: "poster", SetID: "first-set", SetRank: 1},
		{ID: "first-backdrop", Kind: "backdrop", SetID: "first-set", SetRank: 1},
		{ID: "second-poster", Kind: "poster", SetID: "second-set", SetRank: 2},
		{ID: "second-backdrop", Kind: "backdrop", SetID: "second-set", SetRank: 2},
	}

	// The backdrops follow the backdrop list, the posters keep the main order
	order := models.FavoriteOrder{Main: []string{"first", "second"}, ByType: map[string][]string{"backdrop": {"second", "first"}}}
	rankImagesByType(models.MediaItem{Type: "movie"}, sets, images, order)
	got := []string{}
	for _, image := range images {
		got = append(got, image.ID)
	}
	want := []string{"first-poster", "second-backdrop", "second-poster", "first-backdrop"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
	if images[1].SetRank != 1 || images[3].SetRank != 2 {
		t.Errorf("backdrop ranks = %d, %d", images[1].SetRank, images[3].SetRank)
	}
}
