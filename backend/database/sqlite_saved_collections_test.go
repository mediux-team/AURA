package database

import (
	"aura/config"
	"fmt"
	"testing"
	"time"
)

func TestSavedCollections(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient, previousPrefs := Client, config.Current.UserPreferences
	Client = db
	t.Cleanup(func() { Client, config.Current.UserPreferences = previousClient, previousPrefs })
	ctx := testContext()
	config.Current.UserPreferences.DefaultCollectionAutoDownload = true

	// The poster from one set, then the backdrop from another, before the TMDB ID is known
	dune := SavedCollection{LibraryTitle: "Movies", CollectionTitle: "Dune Collection", ImageType: "collection_poster", SetID: "1", SetCreator: "willtong93"}
	if Err := SaveCollectionImage(ctx, dune); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	backdrop := dune
	backdrop.ImageType, backdrop.SetID, backdrop.CollectionTMDB_ID = "collection_backdrop", "2", "726871"
	if Err := SaveCollectionImage(ctx, backdrop); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	saved, _ := ListSavedCollections(ctx)
	if len(saved) != 2 || saved[0].CollectionTMDB_ID != "726871" || saved[1].CollectionTMDB_ID != "726871" || !saved[0].AutoDownload {
		t.Fatalf("saved = %+v, want both images with the TMDB ID and Auto Download on", saved)
	}

	// Auto Download off is kept when a new poster replaces the old one
	if Err := SetSavedCollectionAutoDownload(ctx, "Movies", "726871", "Dune Collection", false); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	poster := dune
	poster.SetID, poster.CollectionTMDB_ID = "3", "726871"
	if Err := SaveCollectionImage(ctx, poster); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	saved, _ = ListSavedCollections(ctx)
	if len(saved) != 2 || saved[1].SetID != "3" || saved[1].AutoDownload {
		t.Errorf("saved = %+v, want set 3's poster with Auto Download still off", saved)
	}
	if types, _ := SavedCollectionImageTypes(ctx); len(types["3"]) != 1 || len(types["1"]) != 0 {
		t.Errorf("types = %v, want only set 3's poster and set 2's backdrop", types)
	}

	// Deleting many at once leaves the others
	for i, title := range []string{"Alien Collection", "Saw Collection"} {
		if Err := SaveCollectionImage(ctx, SavedCollection{LibraryTitle: "Movies", CollectionTitle: title, ImageType: "collection_poster", SetID: fmt.Sprint(10 + i)}); Err.Message != "" {
			t.Fatal(Err.Message)
		}
	}
	deleted, Err := DeleteSavedCollections(ctx, []SavedCollectionKey{{LibraryTitle: "Movies", CollectionTitle: "Alien Collection"}, {LibraryTitle: "Movies", CollectionTitle: "Saw Collection"}})
	if Err.Message != "" || deleted != 2 {
		t.Fatalf("deleted %d, %s", deleted, Err.Message)
	}
	if saved, _ = ListSavedCollections(ctx); len(saved) != 2 {
		t.Errorf("saved = %+v, want only Dune's images left", saved)
	}

	// The match, then deleting the collection
	if Err := SetSavedCollectionMatch(ctx, "Movies", "Dune Collection", "726871", "12345"); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if saved, _ = ListSavedCollections(ctx); saved[0].ServerRatingKey != "12345" {
		t.Errorf("rating key = %q", saved[0].ServerRatingKey)
	}
	if Err := DeleteSavedCollection(ctx, "Movies", "726871", "Dune Collection"); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if saved, _ = ListSavedCollections(ctx); len(saved) != 0 {
		t.Errorf("saved = %+v, want none", saved)
	}
}

func TestSaveEarlierCollectionImages(t *testing.T) {
	db := openTestMediaDB(t)
	ctx := testContext()
	day := time.Date(2026, 11, 26, 18, 0, 0, 0, time.UTC)
	add := func(set, types string, at time.Time) {
		exec(t, db.conn, `INSERT INTO DownloadEvents (tmdb_id, library_title, media_item_title, media_item_type, set_id, set_title, set_creator, source, kind, image_types, created_at)
VALUES ('', 'Movies', 'Alien Collection', 'collection', ?, 'Alien Collection Set', 'willtong93', 'download_window', 'download', ?, ?);`, set, types, at)
	}
	add("1", `{"collection_poster":1}`, day)
	add("1", `{"collection_backdrop":1}`, day)
	add("2", `{"collection_poster":1}`, day.Add(time.Hour)) // A newer poster from another set
	add("3", `{"poster":2}`, day)                           // Not a collection image

	if Err := saveEarlierCollectionImages(ctx, db.conn, false); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if n := count(t, db.conn, `SELECT COUNT(*) FROM SavedCollections;`); n != 2 {
		t.Errorf("saved = %d, want the backdrop from set 1 and the poster from set 2", n)
	}
	if n := count(t, db.conn, `SELECT COUNT(*) FROM SavedCollections WHERE image_type = 'collection_poster' AND set_id = '2' AND auto_download = 0;`); n != 1 {
		t.Error("the newer poster should be saved, with the default Auto Download")
	}

	// Dates written as text by the statistics read back
	exec(t, db.conn, `DELETE FROM SavedCollections;`)
	exec(t, db.conn, `UPDATE DownloadEvents SET created_at = '2026-11-26 18:44:21';`)
	if Err := saveEarlierCollectionImages(ctx, db.conn, true); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	saved, Err := ListSavedCollections(ctx)
	if Err.Message != "" || len(saved) == 0 || !saved[0].LastDownloaded.Equal(time.Date(2026, 11, 26, 18, 44, 21, 0, time.UTC)) {
		t.Errorf("saved = %+v, %s, want the text date read back", saved, Err.Message)
	}
}
