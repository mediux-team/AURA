package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_19_to_20 renames the PosterSets user column to creator, and the set's creator in the Download Queue jobs
func migrate_19_to_20(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v19 to v20", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 19, "To Version": 20})

	backupErr := database.Backup(ctx, 19, 20)
	if backupErr.Message != "" {
		return backupErr
	}

	conn, _, Err := database.GetDBConnection(ctx)
	if Err.Message != "" {
		return Err
	}

	exists, Err := checkColumnExists(ctx, "PosterSets", "user")
	if Err.Message != "" {
		return Err
	}
	if exists {
		if _, err := conn.ExecContext(ctx, `ALTER TABLE PosterSets RENAME COLUMN user TO creator;`); err != nil {
			logAction.SetError("Failed to rename the PosterSets user column to creator", err.Error(), nil)
			return *logAction.Error
		}
	}

	// The jobs keep their sets as JSON, with the creator under its old name
	if _, err := conn.ExecContext(ctx, `
UPDATE DownloadQueueJobs SET payload = replace(payload, '"user_created":', '"creator":')
WHERE payload LIKE '%"user_created":%';`); err != nil {
		logAction.SetError("Failed to rename the creator in the Download Queue jobs", err.Error(), nil)
		return *logAction.Error
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v19.0 to v20.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
