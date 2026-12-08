package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_27_to_28 adds the table that keeps each MediUX creator's username by their ID, so renames are noticed
func migrate_27_to_28(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v27 to v28", logging.LevelInfo)
	defer logAction.Complete()
	logging.LOGGER.Info().Timestamp().Int("From Version", 27).Int("To Version", 28).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 27, 28)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateCreatorNamesTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v27.0 to v28.0 completed successfully")
	return logging.LogErrorInfo{}
}
