package config

import (
	"aura/logging"
	"context"
	"slices"
	"strings"
	"testing"
)

func TestValidateUserPreferencesFavoriteCreators(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))

	prefs := Config_UserPreferences{FavoriteCreators: []string{" willtong93 ", "", "benno", "WillTong93", "Pejamas"}}
	if !ValidateUserPreferences(ctx, &prefs) {
		t.Fatal("the preferences should be valid")
	}
	// Blank and repeated names go, each keeps its best rank
	if want := []string{"willtong93", "benno", "Pejamas"}; !slices.Equal(prefs.FavoriteCreators, want) {
		t.Errorf("favorite creators = %q, want %q", prefs.FavoriteCreators, want)
	}
}

func TestValidateUserPreferencesFavoriteCreatorsByType(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))

	prefs := Config_UserPreferences{FavoriteCreatorsByType: map[string][]string{
		"titlecard": {" benno ", "", "Benno", "willtong93"},
		"poster":    {" "},
		"logo":      {"benno"},
	}}
	if !ValidateUserPreferences(ctx, &prefs) {
		t.Fatal("the preferences should be valid")
	}
	// Blank and repeated names go, an empty list and an unknown type are removed
	if len(prefs.FavoriteCreatorsByType) != 1 || !slices.Equal(prefs.FavoriteCreatorsByType["titlecard"], []string{"benno", "willtong93"}) {
		t.Errorf("favorite creators by type = %q", prefs.FavoriteCreatorsByType)
	}
}

func TestValidateUserPreferencesPageViews(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))

	home := map[string]any{"sortOption": "title", "sortOrder": "asc", "filteredLibraries": []any{"Movies"}}
	prefs := Config_UserPreferences{PageViews: map[string]map[string]any{
		"home":     home,
		"unknown":  {"sortOption": "title"},
		"logs":     {"levelsFilter": strings.Repeat("x", maxPageViewSize)},
		"user_set": {"sortOption": "title"},
	}}
	if !ValidateUserPreferences(ctx, &prefs) {
		t.Fatal("the preferences should be valid")
	}
	// Known pages are kept, unknown pages and views that are too large are removed
	if len(prefs.PageViews) != 1 || prefs.PageViews["home"]["sortOption"] != "title" {
		t.Errorf("page views = %v", prefs.PageViews)
	}
}

func TestValidateUserPreferencesLibraryDownloadDefaults(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))

	prefs := Config_UserPreferences{
		DownloadDefaults: []string{"poster"},
		LibraryDownloadDefaults: map[string][]string{
			"Movies":    {"poster", "unknown", "poster", "collection_poster"},
			"Series":    {"collection_backdrop"},
			"4K Movies": {},
			"":          {"poster"},
		},
	}
	if !ValidateUserPreferences(ctx, &prefs) {
		t.Fatal("the preferences should be valid")
	}
	// Unknown, repeated and collection types go, and libraries left without any types use the main Download Defaults
	if len(prefs.LibraryDownloadDefaults) != 1 || !slices.Equal(prefs.LibraryDownloadDefaults["Movies"], []string{"poster"}) {
		t.Errorf("library download defaults = %v", prefs.LibraryDownloadDefaults)
	}
}

func TestDownloadDefaultsFor(t *testing.T) {
	prefs := Config_UserPreferences{
		DownloadDefaults:        []string{"poster", "backdrop", "season_poster", "collection_poster"},
		LibraryDownloadDefaults: map[string][]string{"Movies": {"poster"}},
	}
	// A library with its own Download Defaults keeps the collection types from the main ones
	if got, want := prefs.DownloadDefaultsFor("Movies"), []string{"poster", "collection_poster"}; !slices.Equal(got, want) {
		t.Errorf("Movies = %q, want %q", got, want)
	}
	// Other libraries use the main Download Defaults
	if got := prefs.DownloadDefaultsFor("Series"); !slices.Equal(got, prefs.DownloadDefaults) {
		t.Errorf("Series = %q, want %q", got, prefs.DownloadDefaults)
	}
}

func TestValidateUserPreferencesHomePage(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))

	// Missing and unknown pages use the Dashboard, known pages are kept
	for homePage, want := range map[string]string{"": "dashboard", "home": "dashboard", "jobs": "jobs", "saved_sets": "saved_sets"} {
		prefs := Config_UserPreferences{HomePage: homePage}
		if !ValidateUserPreferences(ctx, &prefs) {
			t.Fatal("the preferences should be valid")
		}
		if prefs.HomePage != want {
			t.Errorf("home page %q = %q, want %q", homePage, prefs.HomePage, want)
		}
	}
}
