package utils

import (
	"aura/models"
	"testing"
)

func TestImageLabel(t *testing.T) {
	season, episode := 1, 2
	for _, test := range []struct {
		title   string
		year    int
		library string
		image   models.ImageFile
		want    string
	}{
		{"Star Wars", 1977, "Movies", models.ImageFile{Type: "poster"}, "Star Wars (1977) - Movies - Poster"},
		{"Dune (2021)", 0, "Movies 4K", models.ImageFile{Type: "backdrop"}, "Dune (2021) - Movies 4K - Backdrop"},
		{"Andor", 2022, "TV Shows", models.ImageFile{Type: "titlecard", SeasonNumber: &season, EpisodeNumber: &episode}, "Andor (2022) - TV Shows - S01E02 Titlecard"},
		{"Star Wars Collection", 0, "Movies", models.ImageFile{Type: "collection_backdrop"}, "Star Wars Collection - Movies - Collection Backdrop"},
		{"TMDB 5", 0, "", models.ImageFile{}, "TMDB 5 - Image"},
	} {
		if got := ImageLabel(test.title, test.year, test.library, test.image); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
}
