package database

import (
	"aura/logging"
	"context"
	"database/sql"
	"errors"
	"time"
)

// MediuxConnection is the MediUX account aura is signed in to, and its tokens
type MediuxConnection struct {
	UserID         string
	Username       string
	AvatarID       string
	Scopes         string
	AccessToken    string
	AccessExpires  time.Time
	RefreshToken   string
	ConnectedAt    time.Time
	NeedsReconnect bool // MediUX stopped taking the tokens
}

// mediuxConnectionTableSQL creates the table, for new installs and the v21 to v22 migration
const mediuxConnectionTableSQL = `
CREATE TABLE IF NOT EXISTS MediuxConnection (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    user_id TEXT NOT NULL DEFAULT '',
    username TEXT NOT NULL DEFAULT '',
    avatar_id TEXT NOT NULL DEFAULT '',
    scopes TEXT NOT NULL DEFAULT '',
    access_token TEXT NOT NULL DEFAULT '',
    access_expires TIMESTAMP,
    refresh_token TEXT NOT NULL DEFAULT '',
    connected_at TIMESTAMP,
    needs_reconnect INTEGER NOT NULL DEFAULT 0
);`

func v22_CreateMediuxConnectionTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating MediuxConnection Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, mediuxConnectionTableSQL); err != nil {
		logAction.SetError("Failed to create the MediuxConnection table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateMediuxConnectionTable is for the v21 to v22 migration
func CreateMediuxConnectionTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v22_CreateMediuxConnectionTable(ctx, conn)
}

// GetMediuxConnection returns the MediUX account aura is signed in to, found is false when there's none
func GetMediuxConnection(ctx context.Context) (connection MediuxConnection, found bool, Err logging.LogErrorInfo) {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return connection, false, Err
	}
	var accessExpires, connectedAt sql.NullTime
	err := conn.QueryRowContext(ctx, `
SELECT user_id, username, avatar_id, scopes, access_token, access_expires, refresh_token, connected_at, needs_reconnect
FROM MediuxConnection WHERE id = 1;`).Scan(&connection.UserID, &connection.Username, &connection.AvatarID, &connection.Scopes,
		&connection.AccessToken, &accessExpires, &connection.RefreshToken, &connectedAt, &connection.NeedsReconnect)
	if errors.Is(err, sql.ErrNoRows) {
		return connection, false, logging.LogErrorInfo{}
	}
	if err != nil {
		return connection, false, logging.LogErrorInfo{Message: "Failed to read the MediUX connection", Detail: map[string]any{"error": err.Error()}}
	}
	connection.AccessExpires, connection.ConnectedAt = accessExpires.Time, connectedAt.Time
	return connection, true, logging.LogErrorInfo{}
}

// SaveMediuxConnection replaces the MediUX account aura is signed in to
func SaveMediuxConnection(ctx context.Context, connection MediuxConnection) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	_, err := conn.ExecContext(ctx, `
INSERT INTO MediuxConnection (id, user_id, username, avatar_id, scopes, access_token, access_expires, refresh_token, connected_at, needs_reconnect)
VALUES (1, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
    user_id = excluded.user_id, username = excluded.username, avatar_id = excluded.avatar_id, scopes = excluded.scopes,
    access_token = excluded.access_token, access_expires = excluded.access_expires, refresh_token = excluded.refresh_token,
    connected_at = excluded.connected_at, needs_reconnect = excluded.needs_reconnect;`,
		connection.UserID, connection.Username, connection.AvatarID, connection.Scopes, connection.AccessToken,
		connection.AccessExpires.UTC(), connection.RefreshToken, connection.ConnectedAt.UTC(), connection.NeedsReconnect)
	if err != nil {
		return logging.LogErrorInfo{Message: "Failed to save the MediUX connection", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}

// DeleteMediuxConnection signs aura out of MediUX
func DeleteMediuxConnection(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM MediuxConnection;`); err != nil {
		return logging.LogErrorInfo{Message: "Failed to delete the MediUX connection", Detail: map[string]any{"error": err.Error()}}
	}
	return logging.LogErrorInfo{}
}
