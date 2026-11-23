package database

import (
	"testing"
	"time"
)

func TestMediuxConnection(t *testing.T) {
	db := openTestMediaDB(t)
	previousClient := Client
	Client = db
	t.Cleanup(func() { Client = previousClient })
	ctx := testContext()

	if _, found, Err := GetMediuxConnection(ctx); Err.Message != "" || found {
		t.Fatalf("found = %v, %s, want none before signing in", found, Err.Message)
	}

	expires := time.Date(2026, 11, 21, 15, 0, 0, 0, time.UTC)
	connection := MediuxConnection{UserID: "u1", Username: "Viewer", AvatarID: "av", Scopes: "relationships:read",
		AccessToken: "access", AccessExpires: expires, RefreshToken: "refresh", ConnectedAt: expires.Add(-time.Hour)}
	if Err := SaveMediuxConnection(ctx, connection); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	// Saving again replaces it
	connection.RefreshToken, connection.NeedsReconnect = "refresh-2", true
	if Err := SaveMediuxConnection(ctx, connection); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	got, found, Err := GetMediuxConnection(ctx)
	if Err.Message != "" || !found || got.RefreshToken != "refresh-2" || !got.NeedsReconnect || !got.AccessExpires.Equal(expires) || got.Username != "Viewer" {
		t.Fatalf("connection = %+v, %v, %s", got, found, Err.Message)
	}

	if Err := DeleteMediuxConnection(ctx); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if _, found, _ := GetMediuxConnection(ctx); found {
		t.Error("want no connection after signing out")
	}
}
