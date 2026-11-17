package jobs

import (
	"aura/config"
	"aura/logging"
	"aura/mediux"
	"context"
)

func runRefreshMediuxCreatorsJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyRefreshMediuxCreators)(&result)
	defer func() {
		if r := recover(); r != nil {
			logging.LOGGER.Error().Timestamp().Interface("recover", r).Msg("PANIC: in RefreshMediuxCreatorsJob")
		}
	}()
	ctx, ld := logging.CreateLoggingContext(ctx, "Cron Job")
	action := ld.AddAction("Refresh MediUX Creators", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	_, Err := mediux.GetAllCreators(ctx)
	if Err.Message != "" {
		logging.LOGGER.Error().Timestamp().Str("error", Err.Message).
			Str("next_run", nextRunString(JobKeyRefreshMediuxCreators)).
			Msg("Error running Refresh MediUX Creators Job")
	} else {
		logging.LOGGER.Info().Timestamp().
			Str("next_run", nextRunString(JobKeyRefreshMediuxCreators)).
			Msg("Refresh MediUX Creators Job Completed")
	}
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartRefreshMediuxCreatorsJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyRefreshMediuxCreators)

	enabled, spec := config.Current.Jobs.RefreshMediuxCreators.Resolve(config.JobDefaults.RefreshMediuxCreators)
	if !enabled {
		logging.LOGGER.Info().Timestamp().Msg("Refresh MediUX Creators Job Stopped")
		return nil
	}

	if err := addScheduledJob(JobKeyRefreshMediuxCreators, spec, func() {
		runRefreshMediuxCreatorsJobBody(context.Background())
	}); err != nil {
		return err
	}

	logging.LOGGER.Info().Timestamp().
		Str("cron", spec).
		Msg("Refresh MediUX Creators Job Started")
	return nil
}

func RunRefreshMediuxCreatorsJobNow() {
	go func() {
		defer logging.RecoverPanic("Refresh MediUX Creators Job")
		recordManualRun(JobKeyRefreshMediuxCreators)
		runRefreshMediuxCreatorsJobBody(context.Background())
	}()
}
