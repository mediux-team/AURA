package jobs

import (
	"aura/config"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"context"
)

func runCheckForMediaItemChangesJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyCheckForMediaItemChanges)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Check for Media Item Changes")
	defer ld.Recover()
	action := ld.AddAction("Check for Media Item Changes", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	Err := mediaserver.CheckForMediaItemChanges(ctx)
	endJob(ctx, action, JobKeyCheckForMediaItemChanges, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartCheckForMediaItemChangesJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyCheckForMediaItemChanges)

	enabled, spec := config.Current.Jobs.CheckForMediaItemChanges.Resolve(config.JobDefaults.CheckForMediaItemChanges)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyCheckForMediaItemChanges, spec, func() {
		runCheckForMediaItemChangesJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunCheckForMediaItemChangesJobNow() {
	go func() {
		defer logging.RecoverPanic("Check for Media Item Changes Job")
		recordManualRun(JobKeyCheckForMediaItemChanges)
		runCheckForMediaItemChangesJobBody(withManualRun(context.Background()))
	}()
}
