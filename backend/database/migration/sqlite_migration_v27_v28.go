package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_27_to_28 adds the table that keeps each MediUX creator's username by their ID, so renames are noticed
func migrate_27_to_28(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v27 to v28", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 27, "To Version": 28})

	backupErr := database.Backup(ctx, 27, 28)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateCreatorNamesTable(ctx); Err.Message != "" {
		return Err
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v27.0 to v28.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
