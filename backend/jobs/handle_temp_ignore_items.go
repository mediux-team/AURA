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
	defer func() {
		if r := recover(); r != nil {
			logging.LOGGER.Error().Timestamp().Interface("recover", r).Msg("PANIC: in HandleTempIgnoredItemsJob")
		}
	}()
	ctx, ld := logging.CreateLoggingContext(ctx, "Cron Job")
	action := ld.AddAction("Check Items for New Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	Err := mediaserver.HandleTempIgnoredItems(ctx)
	// Saved items set to Notify on New Sets
	if watchErr := mediaserver.CheckWatchedItems(ctx); Err.Message == "" {
		Err = watchErr
	}
	if Err.Message != "" {
		logging.LOGGER.Error().Timestamp().Str("error", Err.Message).
			Str("next_run", nextRunString(JobKeyHandleTempIgnoredItems)).
			Msg("Error running Check Items for New Sets Job")
	} else {
		logging.LOGGER.Info().Timestamp().
			Str("next_run", nextRunString(JobKeyHandleTempIgnoredItems)).
			Msg("Check Items for New Sets Job Completed")
	}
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
		logging.LOGGER.Info().Timestamp().Msg("Check Items for New Sets Job Stopped")
		return nil
	}

	if err := addScheduledJob(JobKeyHandleTempIgnoredItems, spec, func() {
		runHandleTempIgnoredItemsJobBody(context.Background())
	}); err != nil {
		return err
	}

	logging.LOGGER.Info().Timestamp().
		Str("cron", spec).
		Msg("Check Items for New Sets Job Started")
	return nil
}

func RunHandleTempIgnoredItemsJobNow() {
	go func() {
		defer logging.RecoverPanic("Check Items for New Sets Job")
		recordManualRun(JobKeyHandleTempIgnoredItems)
		runHandleTempIgnoredItemsJobBody(context.Background())
	}()
}
