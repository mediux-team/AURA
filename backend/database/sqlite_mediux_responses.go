package database

import (
	"aura/logging"
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"
)

// MediuxResponse is a MediUX API response kept with its ETag, so MediUX can answer 304 after a restart
type MediuxResponse struct {
	URL     string // The API address and path
	ETag    string
	Body    []byte // Gzipped
	Version string // An index chunk's updatedAt, empty for other responses
}

// mediuxResponsesTableSQL creates the table, for new installs and the v23 to v24 migration
const mediuxResponsesTableSQL = `
CREATE TABLE IF NOT EXISTS MediuxResponses (
    url TEXT PRIMARY KEY,
    etag TEXT NOT NULL,
    body BLOB NOT NULL,
    size INTEGER NOT NULL,
    version TEXT NOT NULL DEFAULT '',
    used_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_mediux_responses_used_at ON MediuxResponses(used_at);`

func v24_CreateMediuxResponsesTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating MediuxResponses Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, mediuxResponsesTableSQL); err != nil {
		logAction.SetError("Failed to create the MediuxResponses table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateMediuxResponsesTable is for the v23 to v24 migration
func CreateMediuxResponsesTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v24_CreateMediuxResponsesTable(ctx, conn)
}

// GetMediuxResponse is the kept response for a URL, found is false when there's none
func GetMediuxResponse(ctx context.Context, url string) (response MediuxResponse, found bool, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return response, false, Err
	}
	err := conn.QueryRowContext(ctx, `SELECT url, etag, body, version FROM MediuxResponses WHERE url = ?;`, url).
		Scan(&response.URL, &response.ETag, &response.Body, &response.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return MediuxResponse{}, false, logging.LogErrorInfo{}
	}
	if err != nil {
		return MediuxResponse{}, false, logging.LogErrorInfo{Message: "Failed to read a kept MediUX response", Detail: map[string]any{"error": err.Error()}}
	}
	return response, true, logging.LogErrorInfo{}
}

// SaveMediuxResponses keeps responses, replacing the ones for the same URLs, and marks the used ones as used now
func SaveMediuxResponses(ctx context.Context, responses []MediuxResponse, used []string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to keep the MediUX responses", Detail: map[string]any{"error": err.Error()}}
	}
	defer func() { _ = tx.Rollback() }()

	now := time.Now().UTC()
	for _, response := range responses {
		if _, err := tx.ExecContext(ctx, `
INSERT INTO MediuxResponses (url, etag, body, size, version, used_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(url) DO UPDATE SET
    etag = excluded.etag, body = excluded.body, size = excluded.size, version = excluded.version, used_at = excluded.used_at;`,
			response.URL, response.ETag, response.Body, len(response.Body), response.Version, now); err != nil {
			return logging.LogErrorInfo{Message: "Failed to keep a MediUX response", Detail: map[string]any{"error": err.Error(), "url": response.URL}}
		}
	}
	// A few hundred at a time, under SQLite's limit on variables
	for start := 0; start < len(used); start += 500 {
		batch := used[start:min(start+500, len(used))]
		args := []any{now}
		for _, url := range batch {
			args = append(args, url)
		}
		query := `UPDATE MediuxResponses SET used_at = ? WHERE url IN (?` + strings.Repeat(", ?", len(batch)-1) + `);`
		if _, err := tx.ExecContext(ctx, query, args...); err != nil {
			return logging.LogErrorInfo{Message: "Failed to mark the MediUX responses as used", Detail: map[string]any{"error": err.Error()}}
		}
	}
	if err := tx.Commit(); err != nil {
		return logging.LogErrorInfo{Message: "Failed to keep the MediUX responses", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// TrimMediuxResponses removes the least recently used responses until the kept ones are at most maxBytes
func TrimMediuxResponses(ctx context.Context, maxBytes int64) (removed int, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return 0, Err
	}
	rows, err := conn.QueryContext(ctx, `SELECT url, size FROM MediuxResponses ORDER BY used_at DESC, url;`)
	if err != nil {
		return 0, logging.LogErrorInfo{Message: "Failed to read the kept MediUX responses", Detail: map[string]any{"error": err.Error()}}
	}
	var total int64
	over := []string{}
	for rows.Next() {
		var url string
		var size int64
		if err := rows.Scan(&url, &size); err != nil {
			rows.Close()
			return 0, logging.LogErrorInfo{Message: "Failed to read the kept MediUX responses", Detail: map[string]any{"error": err.Error()}}
		}
		total += size
		if total > maxBytes {
			over = append(over, url)
		}
	}
	rows.Close()

	for start := 0; start < len(over); start += 500 {
		batch := over[start:min(start+500, len(over))]
		args := []any{}
		for _, url := range batch {
			args = append(args, url)
		}
		query := `DELETE FROM MediuxResponses WHERE url IN (?` + strings.Repeat(", ?", len(batch)-1) + `);`
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			return removed, logging.LogErrorInfo{Message: "Failed to remove kept MediUX responses", Detail: map[string]any{"error": err.Error()}}
		}
		removed += len(batch)
	}
	return removed, logging.LogErrorInfo{}
}
