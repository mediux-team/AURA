package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_20_to_21 adds the file extension of each saved image, MediUX needs it for the original image
func migrate_20_to_21(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v20 to v21", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 20, "To Version": 21})

	backupErr := database.Backup(ctx, 20, 21)
	if backupErr.Message != "" {
		return backupErr
	}

	conn, _, Err := database.GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}

	exists, Err := checkColumnExists(ctx, "ImageFiles", "image_extension")
	if Err.Message != "" {
		return Err
	}
	if !exists {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE ImageFiles ADD COLUMN image_extension TEXT NOT NULL DEFAULT '';`); err != nil {
			logAction.SetError("Failed to add the image_extension column to ImageFiles", err.Error(), nil)
			return *logAction.Error
		}
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v20.0 to v21.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
