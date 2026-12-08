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
	ctx, ld := logging.CreateLoggingContext(ctx, "Refresh MediUX Creators")
	defer ld.Recover()
	action := ld.AddAction("Refresh MediUX Creators", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	_, Err := mediux.GetAllCreators(ctx)
	endJob(ctx, action, JobKeyRefreshMediuxCreators, Err)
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
		return nil
	}

	if err := addScheduledJob(JobKeyRefreshMediuxCreators, spec, func() {
		runRefreshMediuxCreatorsJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunRefreshMediuxCreatorsJobNow() {
	go func() {
		defer logging.RecoverPanic("Refresh MediUX Creators Job")
		recordManualRun(JobKeyRefreshMediuxCreators)
		runRefreshMediuxCreatorsJobBody(withManualRun(context.Background()))
	}()
}
