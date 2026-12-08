package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_18_to_19 adds what added each Download Queue job, so the queue can be paged and filtered by it
func migrate_18_to_19(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v18 to v19", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 18, "To Version": 19})

	backupErr := database.Backup(ctx, 18, 19)
	if backupErr.Message != "" {
		return backupErr
	}

	exists, Err := checkColumnExists(ctx, "DownloadQueueJobs", "source")
	if Err.Message != "" {
		return Err
	}
	if !exists {
		conn, _, Err := database.GetDBConnection(ctx)
		if Err.Message != "" {
			return Err
		}
		if _, err := conn.ExecContext(ctx, `ALTER TABLE DownloadQueueJobs ADD COLUMN source TEXT NOT NULL DEFAULT '';`); err != nil {
			logAction.SetError("Failed to add the source to the Download Queue", err.Error(), nil)
			return *logAction.Error
		}
		// The jobs already in the queue get their source from their payload
		if _, err := conn.ExecContext(ctx, `UPDATE DownloadQueueJobs SET source = COALESCE(json_extract(payload, '$.source'), '');`); err != nil {
			logAction.SetError("Failed to fill in the source of the Download Queue jobs", err.Error(), nil)
			return *logAction.Error
		}
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v18.0 to v19.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
