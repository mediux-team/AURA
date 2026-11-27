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
	logging.LOGGER.Info().Timestamp().Int("From Version", 24).Int("To Version", 25).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 24, 25)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateWatchedItemsTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v24.0 to v25.0 completed successfully")
	return logging.LogErrorInfo{}
}
