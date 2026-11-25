package database

import "testing"

func TestCreatedCollections(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	ctx := testContext()

	if _, found, Err := GetCreatedCollection(ctx, "plex", "Movies", "119"); Err.Message != "" || found {
		t.Fatalf("found = %v, %s, want none", found, Err.Message)
	}
	collection := CreatedCollection{ServerID: "plex", LibraryTitle: "Movies", TMDB_ID: "119", RatingKey: "900", Title: "The Lord of the Rings Collection"}
	if Err := SaveCreatedCollection(ctx, collection); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// Saving the same TMDB collection again replaces it
	collection.RatingKey = "901"
	if Err := SaveCreatedCollection(ctx, collection); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got, found, Err := GetCreatedCollection(ctx, "plex", "Movies", "119")
	if Err.Message != "" || !found || got.RatingKey != "901" || got.Title != collection.Title || got.CreatedAt.IsZero() {
		t.Fatalf("collection = %+v, %v, %s", got, found, Err.Message)
	}
	// Another library or server is another collection
	if _, found, _ := GetCreatedCollection(ctx, "plex", "4K Movies", "119"); found {
		t.Error("want none in another library")
	}

	if list, Err := ListCreatedCollections(ctx, "plex"); Err.Message != "" || len(list) != 1 || list[0].RatingKey != "901" {
		t.Errorf("list = %+v %q", list, Err.Message)
	}
	if list, _ := ListCreatedCollections(ctx, "silo"); len(list) != 0 {
		t.Errorf("another server's list = %+v", list)
	}

	if Err := DeleteCreatedCollection(ctx, "plex", "901"); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if _, found, _ := GetCreatedCollection(ctx, "plex", "Movies", "119"); found {
		t.Error("want none after deleting")
	}
}
