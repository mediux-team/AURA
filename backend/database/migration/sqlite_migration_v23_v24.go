package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_23_to_24 adds the table of kept MediUX responses
func migrate_23_to_24(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v23 to v24", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 23, "To Version": 24})

	backupErr := database.Backup(ctx, 23, 24)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateMediuxResponsesTable(ctx); Err.Message != "" {
		return Err
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v23.0 to v24.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
