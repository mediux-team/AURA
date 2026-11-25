package silo

import (
	"aura/models"
	"slices"
	"testing"
)

func TestContentIDCandidates(t *testing.T) {
	movie := &models.MediaItem{Type: "movie", TMDB_ID: "1294189", RatingKey: "movie-imdb-tt13611778",
		Guids: []models.MediaItemGuid{{Provider: "imdb", ID: "tt13611778"}, {Provider: "tmdb", ID: "1294189"}}}
	if got, want := contentIDCandidates(movie), []string{"movie-tmdb-1294189"}; !slices.Equal(got, want) {
		t.Errorf("movie: got %v, want %v", got, want)
	}

	show := &models.MediaItem{Type: "show", TMDB_ID: "1399", RatingKey: "series-tmdb-1399",
		Guids: []models.MediaItemGuid{{Provider: "tvdb", ID: "121361"}, {Provider: "imdb", ID: "tt0944947"}}}
	if got, want := contentIDCandidates(show), []string{"series-tvdb-121361", "series-imdb-tt0944947"}; !slices.Equal(got, want) {
		t.Errorf("show: got %v, want %v", got, want)
	}

	if got := contentIDCandidates(&models.MediaItem{Type: "collection", TMDB_ID: "1"}); got != nil {
		t.Errorf("collection: got %v, want none", got)
	}
}
