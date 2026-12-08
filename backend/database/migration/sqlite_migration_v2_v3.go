package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

func migrate_2_to_3(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v2 to v3", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 2, "To Version": 3})

	Err = logging.LogErrorInfo{}

	// Create a backup of the current database
	backupErr := database.Backup(ctx, 2, 3)
	if backupErr.Message != "" {
		return backupErr
	}

	// Get DB connection
	conn, _, getDBConnErr := database.GetDBConnection(ctx)
	if getDBConnErr.Message != "" {
		return getDBConnErr
	}

	// Check if the "on_server" column already exists to avoid duplicate column error
	onServerColumnExists, checkColumnErr := checkColumnExists(ctx, "MediaItems", "on_server")
	if checkColumnErr.Message != "" {
		return checkColumnErr
	}

	if !onServerColumnExists {
		// Add a new column "on_server" to the MediaItems table with a default value of 0 (false)
		alterTableQuery := `ALTER TABLE MediaItems ADD COLUMN on_server INTEGER NOT NULL DEFAULT 0;`
		_, err := conn.ExecContext(ctx, alterTableQuery)
		if err != nil {
			logAction.SetError("Failed to alter MediaItems table to add on_server column", "", map[string]any{"error": err.Error()})
			return *logAction.Error
		}
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v2.0 to v3.0 completed successfully", nil)
	return Err
}
