package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_22_to_23 adds the table of collections aura created
func migrate_22_to_23(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v22 to v23", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 22, "To Version": 23})

	backupErr := database.Backup(ctx, 22, 23)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateCreatedCollectionsTable(ctx); Err.Message != "" {
		return Err
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v22.0 to v23.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
