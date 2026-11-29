package silo

import (
	"aura/config"
	"aura/models"
	"context"
	"testing"
)

func TestItemPageURL(t *testing.T) {
	s := &Silo{Config: config.Config_MediaServer{URL: "https://silo.test/"}}
	got, Err := s.ItemPageURL(context.Background(), models.MediaItem{RatingKey: "series-tvdb-454109"})
	if want := "https://silo.test/item/series-tvdb-454109"; Err.Message != "" || got != want {
		t.Errorf("url = %q, %s, want %q", got, Err.Message, want)
	}
}

func TestItemPageURLAtTheExternalURL(t *testing.T) {
	s := &Silo{Config: config.Config_MediaServer{URL: "http://silo:8090", ExternalURL: "https://silo.example.com"}}
	got, _ := s.ItemPageURL(context.Background(), models.MediaItem{RatingKey: "movie-tmdb-1"})
	if want := "https://silo.example.com/item/movie-tmdb-1"; got != want {
		t.Errorf("url = %q, want %q", got, want)
	}
}
