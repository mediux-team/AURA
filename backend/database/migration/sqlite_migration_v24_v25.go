package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_24_to_25 adds the table of items you're notified about when they get a new set
func migrate_24_to_25(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v24 to v25", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 24, "To Version": 25})

	backupErr := database.Backup(ctx, 24, 25)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateWatchedItemsTable(ctx); Err.Message != "" {
		return Err
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v24.0 to v25.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
