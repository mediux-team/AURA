package database

import (
	"aura/logging"
	"context"
	"database/sql"
	"errors"
)

// autoDownloadCheckTableSQL creates the table that keeps the last Auto Download check, for new installs and the v26 to v27 migration
const autoDownloadCheckTableSQL = `
CREATE TABLE IF NOT EXISTS AutoDownloadCheck (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    data TEXT NOT NULL DEFAULT '{}',
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`

func v27_CreateAutoDownloadCheckTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating AutoDownloadCheck Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, autoDownloadCheckTableSQL); err != nil {
		logAction.SetError("Failed to create the AutoDownloadCheck table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateAutoDownloadCheckTable is for the v26 to v27 migration
func CreateAutoDownloadCheckTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v27_CreateAutoDownloadCheckTable(ctx, conn)
}

// SaveAutoDownloadCheck keeps the last Auto Download check, as JSON, in place of the one before
func SaveAutoDownloadCheck(ctx context.Context, data string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if _, err := conn.ExecContext(ctx, `
INSERT INTO AutoDownloadCheck (id, data, updated_at) VALUES (1, ?, CURRENT_TIMESTAMP)
ON CONFLICT(id) DO UPDATE SET data = excluded.data, updated_at = excluded.updated_at;`, data); err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the Auto Download check", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// GetAutoDownloadCheck returns the last Auto Download check as JSON, empty when it hasn't run
func GetAutoDownloadCheck(ctx context.Context) (data string, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return "", Err
	}
	err := conn.QueryRowContext(ctx, `SELECT data FROM AutoDownloadCheck WHERE id = 1;`).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return "", logging.LogErrorInfo{}
	}
	if err != nil {
		return "", logging.LogErrorInfo{Message: "Failed to get the Auto Download check", Detail: map[string]any{"error": err.Error()}}
	}
	return data, logging.LogErrorInfo{}
}
