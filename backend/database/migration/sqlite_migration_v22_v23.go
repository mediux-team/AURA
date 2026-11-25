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
	logging.LOGGER.Info().Timestamp().Int("From Version", 22).Int("To Version", 23).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 22, 23)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateCreatedCollectionsTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v22.0 to v23.0 completed successfully")
	return logging.LogErrorInfo{}
}
