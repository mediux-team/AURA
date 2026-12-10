package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// Indexes that new databases get, but older ones never did.
// idx_saveditems_item repeats the primary key's start and made some queries slower.
var indexChanges = []string{
	"CREATE INDEX IF NOT EXISTS idx_saveditems_poster_set_id ON SavedItems(poster_set_id);",
	"CREATE INDEX IF NOT EXISTS idx_ignoreditems_mode ON IgnoredItems(mode);",
	"DROP INDEX IF EXISTS idx_saveditems_item;",
}

// migrate_28_to_29 adds the indexes older databases are missing, so saving sets is faster
func migrate_28_to_29(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v28 to v29", logging.LevelInfo)
	defer logAction.Complete()
	logging.Event(ctx, logging.LevelInfo, "Starting database migration", map[string]any{"From Version": 28, "To Version": 29})

	backupErr := database.Backup(ctx, 28, 29)
	if backupErr.Message != "" {
		return backupErr
	}

	conn, _, getDBConnErr := database.GetDBConnection(ctx)
	if getDBConnErr.Message != "" {
		return getDBConnErr
	}
	for _, change := range indexChanges {
		if _, err := conn.ExecContext(ctx, change); err != nil {
			logAction.SetError("Failed to update the indexes", "", map[string]any{"query": change, "error": err.Error()})
			return *logAction.Error
		}
	}

	logging.Event(ctx, logging.LevelInfo, "Database migration v28.0 to v29.0 completed successfully", nil)
	return logging.LogErrorInfo{}
}
