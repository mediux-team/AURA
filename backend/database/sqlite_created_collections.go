package database

import (
	"aura/logging"
	"context"
	"database/sql"
	"errors"
	"time"
)

// CreatedCollection is a media server collection aura created for a TMDB collection, new movies are added to it
type CreatedCollection struct {
	ServerID     string // The media server it's on
	LibraryTitle string
	TMDB_ID      string // The TMDB collection
	RatingKey    string // The collection on the media server
	Title        string
	CreatedAt    time.Time
}

// createdCollectionsTableSQL creates the table, for new installs and the v22 to v23 migration
const createdCollectionsTableSQL = `
CREATE TABLE IF NOT EXISTS CreatedCollections (
    server_id TEXT NOT NULL,
    library_title TEXT NOT NULL,
    tmdb_id TEXT NOT NULL,
    rating_key TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (server_id, library_title, tmdb_id)
);`

func v23_CreateCreatedCollectionsTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating CreatedCollections Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, createdCollectionsTableSQL); err != nil {
		logAction.SetError("Failed to create the CreatedCollections table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateCreatedCollectionsTable is for the v22 to v23 migration
func CreateCreatedCollectionsTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v23_CreateCreatedCollectionsTable(ctx, conn)
}

// SaveCreatedCollection keeps a collection aura created, replacing one for the same TMDB collection and library
func SaveCreatedCollection(ctx context.Context, collection CreatedCollection) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if collection.CreatedAt.IsZero() {
		collection.CreatedAt = time.Now()
	}
	_, err := conn.ExecContext(ctx, `
INSERT INTO CreatedCollections (server_id, library_title, tmdb_id, rating_key, title, created_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(server_id, library_title, tmdb_id) DO UPDATE SET
    rating_key = excluded.rating_key, title = excluded.title, created_at = excluded.created_at;`,
		collection.ServerID, collection.LibraryTitle, collection.TMDB_ID, collection.RatingKey, collection.Title, collection.CreatedAt.UTC())
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the created collection", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// GetCreatedCollection is the collection aura created for a TMDB collection in a library, found is false when there's none
func GetCreatedCollection(ctx context.Context, serverID, libraryTitle, tmdbID string) (collection CreatedCollection, found bool, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return collection, false, Err
	}
	err := conn.QueryRowContext(ctx, `
SELECT server_id, library_title, tmdb_id, rating_key, title, created_at
FROM CreatedCollections WHERE server_id = ? AND library_title = ? AND tmdb_id = ?;`, serverID, libraryTitle, tmdbID).
		Scan(&collection.ServerID, &collection.LibraryTitle, &collection.TMDB_ID, &collection.RatingKey, &collection.Title, &collection.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return collection, false, logging.LogErrorInfo{}
	}
	if err != nil {
		return collection, false, logging.LogErrorInfo{Message: "Failed to read the created collection", Detail: map[string]any{"error": err.Error()}}
	}
	return collection, true, logging.LogErrorInfo{}
}

// DeleteCreatedCollection forgets a collection aura created, like after it was deleted on the media server
func DeleteCreatedCollection(ctx context.Context, serverID, ratingKey string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM CreatedCollections WHERE server_id = ? AND rating_key = ?;`, serverID, ratingKey); err != nil {
		return logging.LogErrorInfo{Message: "Failed to delete the created collection", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// ListCreatedCollections are the collections aura created on a media server
func ListCreatedCollections(ctx context.Context, serverID string) (collections []CreatedCollection, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return nil, Err
	}
	rows, err := conn.QueryContext(ctx, `
SELECT server_id, library_title, tmdb_id, rating_key, title, created_at
FROM CreatedCollections WHERE server_id = ? ORDER BY library_title, title;`, serverID)
	if err != nil {
		return nil, logging.LogErrorInfo{Message: "Failed to list the created collections", Detail: map[string]any{"error": err.Error()}}
	}
	defer rows.Close()
	for rows.Next() {
		var collection CreatedCollection
		if err := rows.Scan(&collection.ServerID, &collection.LibraryTitle, &collection.TMDB_ID, &collection.RatingKey, &collection.Title, &collection.CreatedAt); err != nil {
			return nil, logging.LogErrorInfo{Message: "Failed to read a created collection", Detail: map[string]any{"error": err.Error()}}
		}
		collections = append(collections, collection)
	}
	return collections, logging.LogErrorInfo{}
}
