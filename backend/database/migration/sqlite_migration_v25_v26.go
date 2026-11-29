package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_25_to_26 adds the table of saved collection images, with the ones downloaded before
func migrate_25_to_26(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v25 to v26", logging.LevelInfo)
	defer logAction.Complete()
	logging.LOGGER.Info().Timestamp().Int("From Version", 25).Int("To Version", 26).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 25, 26)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateSavedCollectionsTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v25.0 to v26.0 completed successfully")
	return logging.LogErrorInfo{}
}
