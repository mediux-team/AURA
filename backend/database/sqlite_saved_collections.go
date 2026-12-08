package database

import (
	"aura/config"
	"aura/logging"
	"context"
	"database/sql"
	"time"
)

// SavedCollection is a collection image saved from a MediUX collection set, a collection's poster or backdrop.
// A collection is found by its TMDB collection ID and library, not the media server's ID, which changes when a collection is recreated.
type SavedCollection struct {
	ID                int64     `json:"id"`
	LibraryTitle      string    `json:"library_title"`
	CollectionTMDB_ID string    `json:"collection_tmdb_id"` // The TMDB collection, empty until it's looked up on MediUX
	CollectionTitle   string    `json:"collection_title"`
	ImageType         string    `json:"image_type"` // collection_poster or collection_backdrop
	SetID             string    `json:"set_id"`
	SetTitle          string    `json:"set_title"`
	SetCreator        string    `json:"set_creator"`
	ImageID           string    `json:"image_id"`
	AutoDownload      bool      `json:"auto_download"`
	LastDownloaded    time.Time `json:"last_downloaded"`
	ServerRatingKey   string    `json:"server_rating_key"` // The media server collection the image was last applied to
}

// savedCollectionsTableSQL creates the table, for new installs and the v25 to v26 migration
const savedCollectionsTableSQL = `
CREATE TABLE IF NOT EXISTS SavedCollections (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    library_title TEXT NOT NULL,
    collection_tmdb_id TEXT NOT NULL DEFAULT '',
    collection_title TEXT NOT NULL,
    image_type TEXT NOT NULL CHECK (image_type IN ('collection_poster','collection_backdrop')),
    set_id TEXT NOT NULL,
    set_title TEXT NOT NULL DEFAULT '',
    set_creator TEXT NOT NULL DEFAULT '',
    image_id TEXT NOT NULL DEFAULT '',
    auto_download INTEGER NOT NULL DEFAULT 1 CHECK (auto_download IN (0,1)),
    last_downloaded TIMESTAMP NOT NULL,
    server_rating_key TEXT NOT NULL DEFAULT '',
    UNIQUE (library_title, set_id, image_type)
);
CREATE INDEX IF NOT EXISTS idx_savedcollections_collection ON SavedCollections(library_title, collection_tmdb_id);
CREATE INDEX IF NOT EXISTS idx_savedcollections_set ON SavedCollections(set_id);`

func v26_CreateSavedCollectionsTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating SavedCollections Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, savedCollectionsTableSQL); err != nil {
		logAction.SetError("Failed to create the SavedCollections table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateSavedCollectionsTable is for the v25 to v26 migration. It saves the collection images downloaded before,
// from the download statistics, with their latest download.
func CreateSavedCollectionsTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if Err := v26_CreateSavedCollectionsTable(ctx, conn); Err.Message != "" {
		return Err
	}
	return saveEarlierCollectionImages(ctx, conn, config.Current.UserPreferences.DefaultCollectionAutoDownload)
}

// saveEarlierCollectionImages saves the collection images in the download statistics, each collection's latest set of each type
func saveEarlierCollectionImages(ctx context.Context, conn *sql.DB, autoDownload bool) logging.LogErrorInfo {
	_, err := conn.ExecContext(ctx, `
INSERT OR IGNORE INTO SavedCollections (library_title, collection_tmdb_id, collection_title, image_type, set_id, set_title, set_creator, auto_download, last_downloaded)
SELECT e.library_title, MAX(e.tmdb_id), MAX(e.media_item_title), t.key, e.set_id, MAX(e.set_title), MAX(e.set_creator), ?, MAX(e.created_at)
FROM DownloadEvents e, json_each(e.image_types) t
WHERE e.media_item_type = 'collection' AND e.set_id != '' AND t.key IN ('collection_poster', 'collection_backdrop') AND t.value > 0
GROUP BY e.library_title, e.set_id, t.key;`, autoDownload)
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the collection images downloaded before", Detail: map[string]any{"error": err.Error()}}
	}
	// A collection keeps only its latest set for each image type
	_, err = conn.ExecContext(ctx, `
DELETE FROM SavedCollections WHERE EXISTS (
    SELECT 1 FROM SavedCollections newer
    WHERE newer.library_title = SavedCollections.library_title AND newer.collection_title = SavedCollections.collection_title
        AND newer.image_type = SavedCollections.image_type AND newer.last_downloaded > SavedCollections.last_downloaded
);`)
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to keep the latest collection images", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

const savedCollectionColumns = `id, library_title, collection_tmdb_id, collection_title, image_type, set_id, set_title, set_creator,
	image_id, auto_download, last_downloaded, server_rating_key`

// sameCollection matches the rows of a collection in a library, by its TMDB collection ID or, before that's known, its title
const sameCollection = `library_title = ? AND ((? != '' AND collection_tmdb_id = ?) OR collection_title = ?)`

func sameCollectionArgs(libraryTitle, collectionTMDB_ID, collectionTitle string) []any {
	return []any{libraryTitle, collectionTMDB_ID, collectionTMDB_ID, collectionTitle}
}

// SaveCollectionImage saves a collection image after it was applied. It replaces the collection's image of that type from
// another set, and keeps the collection's Auto Download setting, or uses the default for a new collection.
func SaveCollectionImage(ctx context.Context, c SavedCollection) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	fail := func(message string, err error) logging.LogErrorInfo {
		return logging.LogErrorInfo{Message: message, Detail: map[string]any{"error": err.Error(), "collection": c.CollectionTitle}}
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fail("Failed to save the collection image", err)
	}
	defer func() { _ = tx.Rollback() }()

	args := sameCollectionArgs(c.LibraryTitle, c.CollectionTMDB_ID, c.CollectionTitle)
	var autoDownload sql.NullBool
	_ = tx.QueryRowContext(ctx, `SELECT auto_download FROM SavedCollections WHERE `+sameCollection+` LIMIT 1;`, args...).Scan(&autoDownload)
	c.AutoDownload = config.Current.UserPreferences.DefaultCollectionAutoDownload
	if autoDownload.Valid {
		c.AutoDownload = autoDownload.Bool
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM SavedCollections WHERE `+sameCollection+` AND image_type = ?;`, append(args, c.ImageType)...); err != nil {
		return fail("Failed to replace the collection image", err)
	}
	if c.LastDownloaded.IsZero() {
		c.LastDownloaded = time.Now()
	}
	_, err = tx.ExecContext(ctx, `
INSERT INTO SavedCollections (library_title, collection_tmdb_id, collection_title, image_type, set_id, set_title, set_creator, image_id, auto_download, last_downloaded, server_rating_key)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(library_title, set_id, image_type) DO UPDATE SET
    collection_tmdb_id = excluded.collection_tmdb_id, collection_title = excluded.collection_title, set_title = excluded.set_title,
    set_creator = excluded.set_creator, image_id = excluded.image_id, auto_download = excluded.auto_download,
    last_downloaded = excluded.last_downloaded, server_rating_key = excluded.server_rating_key;`,
		c.LibraryTitle, c.CollectionTMDB_ID, c.CollectionTitle, c.ImageType, c.SetID, c.SetTitle, c.SetCreator, c.ImageID, c.AutoDownload,
		c.LastDownloaded.UTC(), c.ServerRatingKey)
	if err != nil {
		return fail("Failed to save the collection image", err)
	}
	// The collection's other image gets the same TMDB ID once it's known
	if c.CollectionTMDB_ID != "" {
		if _, err := tx.ExecContext(ctx, `UPDATE SavedCollections SET collection_tmdb_id = ? WHERE library_title = ? AND collection_title = ? AND collection_tmdb_id = '';`,
			c.CollectionTMDB_ID, c.LibraryTitle, c.CollectionTitle); err != nil {
			return fail("Failed to save the collection's TMDB ID", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fail("Failed to save the collection image", err)
	}
	return logging.LogErrorInfo{}
}

// ListSavedCollections is every saved collection image, by library and collection
func ListSavedCollections(ctx context.Context) ([]SavedCollection, logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return nil, Err
	}
	rows, err := conn.QueryContext(ctx, `SELECT `+savedCollectionColumns+` FROM SavedCollections ORDER BY library_title, collection_title, image_type;`)
	if err != nil {
		return nil, logging.LogErrorInfo{Message: "Failed to get the saved collections", Detail: map[string]any{"error": err.Error()}}
	}
	defer rows.Close()
	saved := []SavedCollection{}
	for rows.Next() {
		var c SavedCollection
		if err := rows.Scan(&c.ID, &c.LibraryTitle, &c.CollectionTMDB_ID, &c.CollectionTitle, &c.ImageType, &c.SetID, &c.SetTitle, &c.SetCreator,
			&c.ImageID, &c.AutoDownload, &c.LastDownloaded, &c.ServerRatingKey); err != nil {
			return nil, logging.LogErrorInfo{Message: "Failed to read a saved collection", Detail: map[string]any{"error": err.Error()}}
		}
		saved = append(saved, c)
	}
	return saved, logging.LogErrorInfo{}
}

// execSavedCollections runs a change to the saved collections
func execSavedCollections(ctx context.Context, message, query string, args ...any) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if _, err := conn.ExecContext(ctx, query, args...); err != nil {
		return logging.LogErrorInfo{Message: message, Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// SetSavedCollectionAutoDownload turns Auto Download on or off for a collection's saved images
func SetSavedCollectionAutoDownload(ctx context.Context, libraryTitle, collectionTMDB_ID, collectionTitle string, on bool) logging.LogErrorInfo {
	return execSavedCollections(ctx, "Failed to change the collection's Auto Download",
		`UPDATE SavedCollections SET auto_download = ? WHERE `+sameCollection+`;`, append([]any{on}, sameCollectionArgs(libraryTitle, collectionTMDB_ID, collectionTitle)...)...)
}

// DeleteSavedCollection removes a collection's saved images, the images stay on the media server
func DeleteSavedCollection(ctx context.Context, libraryTitle, collectionTMDB_ID, collectionTitle string) logging.LogErrorInfo {
	return execSavedCollections(ctx, "Failed to delete the saved collection",
		`DELETE FROM SavedCollections WHERE `+sameCollection+`;`, sameCollectionArgs(libraryTitle, collectionTMDB_ID, collectionTitle)...)
}

// SavedCollectionKey is a saved collection, by its library and its TMDB ID or title
type SavedCollectionKey struct {
	LibraryTitle      string `json:"library_title"`
	CollectionTMDB_ID string `json:"collection_tmdb_id"`
	CollectionTitle   string `json:"collection_title"`
}

// DeleteSavedCollections removes many collections' saved images at once, the images stay on the media server.
// It's how many saved images were removed.
func DeleteSavedCollections(ctx context.Context, collections []SavedCollectionKey) (int64, logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return 0, Err
	}
	fail := func(err error) (int64, logging.LogErrorInfo) {
		return 0, logging.LogErrorInfo{Message: "Failed to delete the saved collections", Detail: map[string]any{"error": err.Error()}}
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer func() { _ = tx.Rollback() }()
	var deleted int64
	for _, c := range collections {
		result, err := tx.ExecContext(ctx, `DELETE FROM SavedCollections WHERE `+sameCollection+`;`, sameCollectionArgs(c.LibraryTitle, c.CollectionTMDB_ID, c.CollectionTitle)...)
		if err != nil {
			return fail(err)
		}
		n, _ := result.RowsAffected()
		deleted += n
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return deleted, logging.LogErrorInfo{}
}

// SetSavedCollectionMatch keeps the collection's TMDB ID once it's looked up, and the media server collection it matched
func SetSavedCollectionMatch(ctx context.Context, libraryTitle, collectionTitle, collectionTMDB_ID, serverRatingKey string) logging.LogErrorInfo {
	return execSavedCollections(ctx, "Failed to save the collection's match",
		`UPDATE SavedCollections SET collection_tmdb_id = ?, server_rating_key = ? WHERE library_title = ? AND collection_title = ?;`,
		collectionTMDB_ID, serverRatingKey, libraryTitle, collectionTitle)
}

// SavedCollectionImageTypes is the collection image types saved from each set, for the Saved badge
func SavedCollectionImageTypes(ctx context.Context) (map[string][]string, logging.LogErrorInfo) {
	saved, Err := ListSavedCollections(ctx)
	if Err.Message != "" {
		return nil, Err
	}
	types := map[string][]string{}
	for _, c := range saved {
		types[c.SetID] = append(types[c.SetID], c.ImageType)
	}
	return types, logging.LogErrorInfo{}
}
