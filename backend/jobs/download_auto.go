package jobs

import (
	"aura/config"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/mediux"
	"context"
)

func runAutoDownloadJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyAutoDownload)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "AutoDownload Check")
	defer ld.Recover()
	action := ld.AddAction("AutoDownload Check", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	Err := autodownload.CheckAllItems(ctx)
	endJob(ctx, action, JobKeyAutoDownload, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartAutoDownloadJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyAutoDownload)

	enabled, spec := config.Current.Jobs.AutoDownload.Resolve(config.JobDefaults.AutoDownload)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyAutoDownload, spec, func() {
		runAutoDownloadJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunAutoDownloadJobNow() {
	go func() {
		defer logging.RecoverPanic("Auto Download Job")
		recordManualRun(JobKeyAutoDownload)
		runAutoDownloadJobBody(withManualRun(context.Background()))
	}()
}
