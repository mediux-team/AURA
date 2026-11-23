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
	logging.LOGGER.Info().Timestamp().Int("From Version", 21).Int("To Version", 22).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 21, 22)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateMediuxConnectionTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v21.0 to v22.0 completed successfully")
	return logging.LogErrorInfo{}
}
