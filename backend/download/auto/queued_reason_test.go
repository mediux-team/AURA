package autodownload

import (
	"aura/models"
	"testing"
)

func TestQueuedReason(t *testing.T) {
	season := 1
	episode := func(n int) *int { return &n }
	images := []ImageFileWithReason{
		{ImageFile: models.ImageFile{Type: "poster"}, ReasonTitle: "Image Updated"},
		{ImageFile: models.ImageFile{Type: "titlecard", SeasonNumber: &season, EpisodeNumber: episode(4)}, ReasonTitle: "New Image in Set"},
		{ImageFile: models.ImageFile{Type: "season_poster", SeasonNumber: &season}, ReasonTitle: "Image Updated"},
	}
	want := "3 images queued to download\n" +
		"Image Updated: Poster and Season 01 Poster\n" +
		"New Image in Set: S01E04 Titlecard"
	if got := queuedReason(images); got != want {
		t.Errorf("reason = %q, want %q", got, want)
	}

	// A long list ends with how many more
	many := []ImageFileWithReason{}
	for n := 1; n <= 7; n++ {
		many = append(many, ImageFileWithReason{ImageFile: models.ImageFile{Type: "titlecard", SeasonNumber: &season, EpisodeNumber: episode(n)}, ReasonTitle: "Image Updated"})
	}
	want = "7 images queued to download\nImage Updated: S01E01 Titlecard, S01E02 Titlecard, S01E03 Titlecard, S01E04 Titlecard and 3 more"
	if got := queuedReason(many); got != want {
		t.Errorf("long reason = %q, want %q", got, want)
	}
}
