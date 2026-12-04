package migration

import (
	"aura/database"
	"aura/logging"
	"context"
)

// migrate_26_to_27 adds the table that keeps the last Auto Download check, so the Home page shows it after a restart
func migrate_26_to_27(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Migrating Database from v26 to v27", logging.LevelInfo)
	defer logAction.Complete()
	logging.LOGGER.Info().Timestamp().Int("From Version", 26).Int("To Version", 27).Msg("Starting database migration")

	backupErr := database.Backup(ctx, 26, 27)
	if backupErr.Message != "" {
		return backupErr
	}
	if Err := database.CreateAutoDownloadCheckTable(ctx); Err.Message != "" {
		return Err
	}

	logging.LOGGER.Info().Timestamp().Msg("Database migration v26.0 to v27.0 completed successfully")
	return logging.LogErrorInfo{}
}
