package jobs

import (
	"aura/config"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"context"
)

func runHandleTempIgnoredItemsJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyHandleTempIgnoredItems)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Check Items for New Sets")
	defer ld.Recover()
	action := ld.AddAction("Check Items for New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	Err := mediaserver.HandleTempIgnoredItems(ctx)
	// Saved items set to Notify on New Sets
	if watchErr := mediaserver.CheckWatchedItems(ctx); Err.Message == "" {
		Err = watchErr
	}
	endJob(ctx, action, JobKeyHandleTempIgnoredItems, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartHandleTempIgnoredItemsJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyHandleTempIgnoredItems)

	enabled, spec := config.Current.Jobs.HandleTempIgnoredItems.Resolve(config.JobDefaults.HandleTempIgnoredItems)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyHandleTempIgnoredItems, spec, func() {
		runHandleTempIgnoredItemsJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunHandleTempIgnoredItemsJobNow() {
	go func() {
		defer logging.RecoverPanic("Check Items for New Sets Job")
		recordManualRun(JobKeyHandleTempIgnoredItems)
		runHandleTempIgnoredItemsJobBody(withManualRun(context.Background()))
	}()
}
