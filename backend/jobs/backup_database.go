package jobs

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"context"
)

func runBackupDatabaseJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyBackupDatabase)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Backup Database")
	defer ld.Recover()
	action := ld.AddAction("Backup Database", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	backup, Err := database.CreateBackup(ctx, config.Current.Backups.Keep)
	if Err.Message == "" {
		action.SetOutcomef("%s, %s", backup.Name, logging.FormatBytes(backup.Size))
	}
	endJob(ctx, action, JobKeyBackupDatabase, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartBackupDatabaseJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyBackupDatabase)

	enabled, spec := config.Current.Jobs.BackupDatabase.Resolve(config.JobDefaults.BackupDatabase)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyBackupDatabase, spec, func() {
		runBackupDatabaseJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunBackupDatabaseJobNow() {
	go func() {
		defer logging.RecoverPanic("Backup Database Job")
		recordManualRun(JobKeyBackupDatabase)
		runBackupDatabaseJobBody(withManualRun(context.Background()))
	}()
}
