package database

import (
	"aura/logging"
	"context"
	"database/sql"
)

// creatorNamesTableSQL keeps each MediUX creator's username by their ID, so a later rename is noticed.
// Used by new installs and the v27 to v28 migration.
const creatorNamesTableSQL = `
CREATE TABLE IF NOT EXISTS MediuxCreatorNames (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);`

// The tables and columns that keep a creator's username
var creatorColumns = []struct{ table, column string }{
	{"PosterSets", "creator"},
	{"DownloadEvents", "set_creator"},
	{"SavedCollections", "set_creator"},
}

func v28_CreateCreatorNamesTable(ctx context.Context, conn *sql.DB) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Creating MediuxCreatorNames Table", logging.LevelTrace)
	defer logAction.Complete()
	if _, err := conn.ExecContext(ctx, creatorNamesTableSQL); err != nil {
		logAction.SetError("Failed to create the MediuxCreatorNames table", err.Error(), nil)
		return *logAction.Error
	}
	return logging.LogErrorInfo{}
}

// CreateCreatorNamesTable is for the v27 to v28 migration
func CreateCreatorNamesTable(ctx context.Context) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	return v28_CreateCreatorNamesTable(ctx, conn)
}

// GetCreatorNames is the username last seen for each MediUX creator, by their ID
func GetCreatorNames(ctx context.Context) (map[string]string, logging.LogErrorInfo) {
	names := map[string]string{}
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return names, Err
	}
	rows, err := conn.QueryContext(ctx, `SELECT id, username FROM MediuxCreatorNames;`)
	if err != nil {
		return names, dbError(ctx, "Getting the MediUX creator names", "Failed to get the MediUX creator names", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id, username string
		if err := rows.Scan(&id, &username); err != nil {
			return names, dbError(ctx, "Getting the MediUX creator names", "Failed to read a MediUX creator name", err)
		}
		names[id] = username
	}
	if err := rows.Err(); err != nil {
		return names, dbError(ctx, "Getting the MediUX creator names", "Failed to read the MediUX creator names", err)
	}
	return names, logging.LogErrorInfo{}
}

// SaveCreatorNames keeps these usernames by creator ID, in place of the ones before
func SaveCreatorNames(ctx context.Context, names map[string]string) logging.LogErrorInfo {
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return dbError(ctx, "Saving the MediUX creator names", "Failed to save the MediUX creator names", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, `DELETE FROM MediuxCreatorNames;`); err != nil {
		return dbError(ctx, "Saving the MediUX creator names", "Failed to save the MediUX creator names", err)
	}
	for id, username := range names {
		if _, err := tx.ExecContext(ctx, `INSERT INTO MediuxCreatorNames (id, username) VALUES (?, ?);`, id, username); err != nil {
			return dbError(ctx, "Saving the MediUX creator names", "Failed to save a MediUX creator name", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return dbError(ctx, "Saving the MediUX creator names", "Failed to save the MediUX creator names", err)
	}
	return logging.LogErrorInfo{}
}

// GetStoredCreators is every creator username kept with saved sets, saved collections and downloads
func GetStoredCreators(ctx context.Context) ([]string, logging.LogErrorInfo) {
	usernames := []string{}
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return usernames, Err
	}
	query := ""
	for i, c := range creatorColumns {
		if i > 0 {
			query += " UNION "
		}
		query += `SELECT ` + c.column + ` FROM ` + c.table + ` WHERE ` + c.column + ` != ''`
	}
	rows, err := conn.QueryContext(ctx, query+";")
	if err != nil {
		return usernames, dbError(ctx, "Getting the stored creators", "Failed to get the stored creators", err)
	}
	defer rows.Close()
	for rows.Next() {
		var username string
		if err := rows.Scan(&username); err != nil {
			return usernames, dbError(ctx, "Getting the stored creators", "Failed to read a stored creator", err)
		}
		usernames = append(usernames, username)
	}
	if err := rows.Err(); err != nil {
		return usernames, dbError(ctx, "Getting the stored creators", "Failed to read the stored creators", err)
	}
	return usernames, logging.LogErrorInfo{}
}

// RenameStoredCreators changes each old username to its new one, in saved sets, saved collections and downloads
func RenameStoredCreators(ctx context.Context, renames map[string]string) logging.LogErrorInfo {
	if len(renames) == 0 {
		return logging.LogErrorInfo{}
	}
	conn, _, Err := GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return dbError(ctx, "Renaming the stored creators", "Failed to rename the stored creators", err)
	}
	defer func() { _ = tx.Rollback() }()
	for old, renamed := range renames {
		for _, c := range creatorColumns {
			if _, err := tx.ExecContext(ctx, `UPDATE `+c.table+` SET `+c.column+` = ? WHERE `+c.column+` = ?;`, renamed, old); err != nil {
				return dbError(ctx, "Renaming the stored creators", "Failed to rename a stored creator", err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return dbError(ctx, "Renaming the stored creators", "Failed to rename the stored creators", err)
	}
	return logging.LogErrorInfo{}
}
