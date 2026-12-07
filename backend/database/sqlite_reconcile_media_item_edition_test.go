package database

import (
	"aura/models"
	"testing"
)

func TestReconcileMediaItemEditionMergesIntoTheSavedNewEdition(t *testing.T) {
	db := openTestMediaDB(t)
	ctx := testContext()
	// The library load already saved the new edition, which broke the old UPDATE
	oldRowID := seedMediaItem(t, db.conn, "1", "Movies", "", "100", "movie", 1)
	exec(t, db.conn, `INSERT INTO Movies (media_item_id, path, size, duration) VALUES (?, '/movie.mkv', 1, 1);`, oldRowID)
	exec(t, db.conn, `INSERT INTO WatchedItems (tmdb_id, library_title, edition, known_sets, created_at) VALUES ('1', 'Movies', '', '[]', CURRENT_TIMESTAMP);`)
	seedMediaItem(t, db.conn, "1", "Movies", "Directors Cut", "200", "movie")

	newItem := models.MediaItem{Edition: "Directors Cut", RatingKey: "200", Type: "movie", Title: "Title", Year: 2024}
	if Err := db.ReconcileMediaItemEdition(ctx, "1", "Movies", "", newItem); Err.Message != "" {
		t.Fatal(Err.Message)
	}

	if n := count(t, db.conn, `SELECT COUNT(*) FROM MediaItems WHERE tmdb_id = '1';`); n != 1 {
		t.Errorf("media items = %d, want only the new edition", n)
	}
	if n := count(t, db.conn, `SELECT COUNT(*) FROM MediaItems WHERE tmdb_id = '1' AND edition = 'Directors Cut' AND rating_key = '200';`); n != 1 {
		t.Error("the new edition should be kept")
	}
	for _, table := range []string{"SavedItems", "WatchedItems"} {
		if n := count(t, db.conn, `SELECT COUNT(*) FROM `+table+` WHERE tmdb_id = '1' AND edition = 'Directors Cut';`); n != 1 {
			t.Errorf("%s rows on the new edition = %d, want 1", table, n)
		}
	}
	if n := count(t, db.conn, `SELECT COUNT(*) FROM Movies;`); n != 0 {
		t.Error("the old edition's file should be removed with it")
	}
}
