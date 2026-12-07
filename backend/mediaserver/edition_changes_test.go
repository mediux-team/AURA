package mediaserver

import (
	"aura/database"
	"aura/models"
	"testing"
)

func TestFindEditionChanges(t *testing.T) {
	saved := func(edition string) database.MediaItemWithFlags {
		return database.MediaItemWithFlags{TMDB_ID: "1", LibraryTitle: "Movies", Edition: edition, Type: "movie", Title: "Movie", HasSavedSet: true}
	}
	unsaved := func(edition string) database.MediaItemWithFlags {
		return database.MediaItemWithFlags{TMDB_ID: "1", LibraryTitle: "Movies", Edition: edition, Type: "movie", Title: "Movie"}
	}
	item := func(edition string) models.MediaItem {
		return models.MediaItem{TMDB_ID: "1", LibraryTitle: "Movies", Edition: edition, Type: "movie", RatingKey: "key-" + edition}
	}

	withKey := func(row database.MediaItemWithFlags, ratingKey string) database.MediaItemWithFlags {
		row.RatingKey = ratingKey
		return row
	}

	tests := []struct {
		name     string
		dbItems  []database.MediaItemWithFlags
		editions []models.MediaItem
		gone     map[string]bool // By edition
		want     string          // The new edition, "-" for no change
	}{
		{"replaced by another edition", []database.MediaItemWithFlags{saved(""), unsaved("Directors Cut")},
			[]models.MediaItem{item("Directors Cut")}, map[string]bool{"": true}, "Directors Cut"},
		{"ignored movie", []database.MediaItemWithFlags{{TMDB_ID: "1", LibraryTitle: "Movies", Type: "movie", IsIgnored: true}},
			[]models.MediaItem{item("Extended")}, map[string]bool{"": true}, "Extended"},
		{"edition back to no edition", []database.MediaItemWithFlags{saved("Extended")},
			[]models.MediaItem{item("")}, map[string]bool{"Extended": true}, ""},
		{"old edition still cached but gone", []database.MediaItemWithFlags{saved("")},
			[]models.MediaItem{item(""), item("Directors Cut")}, map[string]bool{"": true}, "Directors Cut"},
		{"both editions kept", []database.MediaItemWithFlags{saved("")},
			[]models.MediaItem{item(""), item("Directors Cut")}, map[string]bool{}, "-"},
		{"two new editions", []database.MediaItemWithFlags{saved("")},
			[]models.MediaItem{item("Directors Cut"), item("Extended")}, map[string]bool{"": true}, "-"},
		{"new edition already saved", []database.MediaItemWithFlags{saved(""), saved("Directors Cut")},
			[]models.MediaItem{item("Directors Cut")}, map[string]bool{"": true}, "-"},
		{"same item changed edition in Plex, already saved by its refresh",
			[]database.MediaItemWithFlags{withKey(saved(""), "key-Directors Cut"), withKey(saved("Directors Cut"), "key-Directors Cut")},
			[]models.MediaItem{item("Directors Cut")}, map[string]bool{"": true}, "Directors Cut"},
		{"two saved editions gone", []database.MediaItemWithFlags{saved(""), saved("Extended")},
			[]models.MediaItem{item("Directors Cut")}, map[string]bool{"": true, "Extended": true}, "-"},
		{"movie gone with no new edition", []database.MediaItemWithFlags{saved("")},
			[]models.MediaItem{}, map[string]bool{"": true}, "-"},
		{"unsaved movie", []database.MediaItemWithFlags{unsaved("")},
			[]models.MediaItem{item("Directors Cut")}, map[string]bool{"": true}, "-"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			editions := func(libraryTitle, tmdbID string) []models.MediaItem {
				return append([]models.MediaItem{}, test.editions...)
			}
			gone := func(item database.MediaItemWithFlags) bool { return test.gone[item.Edition] }
			changes := findEditionChanges(test.dbItems, editions, gone)
			if test.want == "-" {
				if len(changes) != 0 {
					t.Fatalf("changes = %+v, want none", changes)
				}
				return
			}
			if len(changes) != 1 || changes[0].new.Edition != test.want {
				t.Fatalf("changes = %+v, want one to %q", changes, test.want)
			}
			// Only the same item keeps its images
			if want := test.dbItems[0].RatingKey == changes[0].new.RatingKey; changes[0].sameItem != want {
				t.Errorf("sameItem = %v, want %v", changes[0].sameItem, want)
			}
		})
	}
}

func TestFindEditionChangesSkipsShows(t *testing.T) {
	dbItems := []database.MediaItemWithFlags{{TMDB_ID: "1", LibraryTitle: "Shows", Type: "show", HasSavedSet: true}}
	editions := func(string, string) []models.MediaItem {
		return []models.MediaItem{{TMDB_ID: "1", LibraryTitle: "Shows", Edition: "Other", Type: "show"}}
	}
	if changes := findEditionChanges(dbItems, editions, func(database.MediaItemWithFlags) bool { return true }); len(changes) != 0 {
		t.Fatalf("changes = %+v, want none for a show", changes)
	}
}
