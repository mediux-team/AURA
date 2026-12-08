package database

import (
	"slices"
	"testing"
)

func TestRenameStoredCreators(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	ctx := testContext()

	exec(t, db.conn, `INSERT INTO PosterSets (id, set_id, type, title, creator) VALUES (1, 1, 'movie', 'Set', 'look.shinji'), (2, 2, 'movie', 'Set', 'Other');`)
	exec(t, db.conn, `INSERT INTO DownloadEvents (tmdb_id, library_title, set_creator, source, kind) VALUES ('1', 'Movies', 'look.shinji', 'test', 'download');`)
	exec(t, db.conn, `INSERT INTO SavedCollections (library_title, collection_title, image_type, set_id, set_creator, last_downloaded) VALUES ('Movies', 'Dune Collection', 'collection_poster', '3', 'look.shinji', CURRENT_TIMESTAMP);`)

	stored, Err := GetStoredCreators(ctx)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	slices.Sort(stored)
	if !slices.Equal(stored, []string{"Other", "look.shinji"}) {
		t.Errorf("stored = %v, want each username once", stored)
	}

	if Err := RenameStoredCreators(ctx, map[string]string{"look.shinji": "lookshinji"}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	stored, _ = GetStoredCreators(ctx)
	slices.Sort(stored)
	if !slices.Equal(stored, []string{"Other", "lookshinji"}) {
		t.Errorf("stored = %v, want look.shinji renamed everywhere", stored)
	}

	// The names by ID are replaced each time
	if Err := SaveCreatorNames(ctx, map[string]string{"id-1": "lookshinji", "id-2": "Other"}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if Err := SaveCreatorNames(ctx, map[string]string{"id-1": "look_shinji"}); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	names, Err := GetCreatorNames(ctx)
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(names) != 1 || names["id-1"] != "look_shinji" {
		t.Errorf("names = %v", names)
	}
}
