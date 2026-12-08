package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_21_to_22 adds the table for the MediUX account aura signs in to
func migrate_21_to_22(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v21 to v22", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 21, "To Version": 22})

	backupErr := database.Backup(ctx, 21, 22)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateMediuxConnectionTable(ctx); Err.Message != "" {
		return Err
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v21.0 to v22.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
