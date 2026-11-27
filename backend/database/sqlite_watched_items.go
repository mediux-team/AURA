package database

import (
	"aura/cache"
	"aura/logging"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"
)

// WatchedItem is an item you're notified about when MediUX has a new set for it
type WatchedItem struct {
	TMDB_ID      string
	LibraryTitle string
	Edition      string
	KnownSets    []string // The set IDs already on MediUX or already notified about
	CreatedAt    time.Time
}

// watchedItemsTableSQL creates the table, for new installs and the v24 to v25 migration
const watchedItemsTableSQL = `
CREATE TABLE IF NOT EXISTS WatchedItems (
    tmdb_id TEXT NOT NULL,
    library_title TEXT NOT NULL,
    edition TEXT NOT NULL DEFAULT '',
    known_sets TEXT NOT NULL DEFAULT '[]',
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tmdb_id, library_title, edition)
) WITHOUT ROWID;`

func v25_CreateWatchedItemsTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating WatchedItems Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, watchedItemsTableSQL); err != nil {
		logAction.SetError("Failed to create the WatchedItems table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateWatchedItemsTable is for the v24 to v25 migration
func CreateWatchedItemsTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v25_CreateWatchedItemsTable(ctx, conn)
}

// WatchItem saves an item to be notified about, replacing its known sets when it's already watched
func WatchItem(ctx context.Context, item WatchedItem) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if item.CreatedAt.IsZero() {
		item.CreatedAt = time.Now()
	}
	knownSets, err := json.Marshal(nonNilStrings(item.KnownSets))
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the watched item", Detail: map[string]any{"error": err.Error()}}
	}
	_, err = conn.ExecContext(ctx, `
INSERT INTO WatchedItems (tmdb_id, library_title, edition, known_sets, created_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(tmdb_id, library_title, edition) DO UPDATE SET known_sets = excluded.known_sets;`,
		item.TMDB_ID, item.LibraryTitle, item.Edition, string(knownSets), item.CreatedAt.UTC())
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the watched item", Detail: map[string]any{"error": err.Error()}}
	}
	cache.LibraryStore.UpdateMediaItemWatching(item.LibraryTitle, item.TMDB_ID, item.Edition, true)
	return logging.LogErrorInfo{}
}

// SetWatchedItemKnownSets keeps the set IDs a watched item was checked against
func SetWatchedItemKnownSets(ctx context.Context, tmdbID, libraryTitle, edition string, knownSets []string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	sets, err := json.Marshal(nonNilStrings(knownSets))
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to update the watched item", Detail: map[string]any{"error": err.Error()}}
	}
	if _, err := conn.ExecContext(ctx, `UPDATE WatchedItems SET known_sets = ? WHERE tmdb_id = ? AND library_title = ? AND edition = ?;`,
		string(sets), tmdbID, libraryTitle, edition); err != nil {
		return logging.LogErrorInfo{Message: "Failed to update the watched item", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// StopWatchingItem stops notifying about an item's new sets
func StopWatchingItem(ctx context.Context, tmdbID, libraryTitle, edition string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM WatchedItems WHERE tmdb_id = ? AND library_title = ? AND edition = ?;`, tmdbID, libraryTitle, edition); err != nil {
		return logging.LogErrorInfo{Message: "Failed to stop watching the item", Detail: map[string]any{"error": err.Error()}}
	}
	cache.LibraryStore.UpdateMediaItemWatching(libraryTitle, tmdbID, edition, false)
	return logging.LogErrorInfo{}
}

// IsItemWatched reports whether you're notified about an item's new sets
func IsItemWatched(ctx context.Context, tmdbID, libraryTitle, edition string) (bool, logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return false, Err
	}
	var found int
	err := conn.QueryRowContext(ctx, `SELECT 1 FROM WatchedItems WHERE tmdb_id = ? AND library_title = ? AND edition = ?;`, tmdbID, libraryTitle, edition).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return false, logging.LogErrorInfo{}
	}
	if err != nil {
		return false, logging.LogErrorInfo{Message: "Failed to read the watched item", Detail: map[string]any{"error": err.Error()}}
	}
	return true, logging.LogErrorInfo{}
}

// ListWatchedItems are the items you're notified about
func ListWatchedItems(ctx context.Context) (items []WatchedItem, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return nil, Err
	}
	rows, err := conn.QueryContext(ctx, `SELECT tmdb_id, library_title, edition, known_sets, created_at FROM WatchedItems ORDER BY created_at;`)
	if err != nil {
		return nil, logging.LogErrorInfo{Message: "Failed to list the watched items", Detail: map[string]any{"error": err.Error()}}
	}
	defer rows.Close()
	for rows.Next() {
		var item WatchedItem
		var knownSets string
		if err := rows.Scan(&item.TMDB_ID, &item.LibraryTitle, &item.Edition, &knownSets, &item.CreatedAt); err != nil {
			return nil, logging.LogErrorInfo{Message: "Failed to read a watched item", Detail: map[string]any{"error": err.Error()}}
		}
		if err := json.Unmarshal([]byte(knownSets), &item.KnownSets); err != nil {
			item.KnownSets = []string{}
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, logging.LogErrorInfo{Message: "Failed to list the watched items", Detail: map[string]any{"error": err.Error()}}
	}
	return items, logging.LogErrorInfo{}
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
