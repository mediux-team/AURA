package jobs

import (
	"aura/config"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/statistics"
	"context"
)

func runRefreshMediaItemsAndCollectionsJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyRefreshMediaItemsAndCollections)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Refresh Media Items and Collections")
	defer ld.Recover()
	action := ld.AddAction("Refresh Media Items and Collections", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	loaded := mediaserver.GetAllLibrarySectionsAndItems(ctx, true)
	if loaded {
		statistics.RecordLibrarySnapshot(ctx)
	}
	Err := logging.LogErrorInfo{}
	if !loaded {
		Err = logging.LogErrorInfo{Message: "The libraries couldn't be loaded from the media server"}
	}
	endJob(ctx, action, JobKeyRefreshMediaItemsAndCollections, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartRefreshMediaItemsAndCollectionsJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyRefreshMediaItemsAndCollections)

	enabled, spec := config.Current.Jobs.RefreshMediaItemsAndCollections.Resolve(config.JobDefaults.RefreshMediaItemsAndCollections)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyRefreshMediaItemsAndCollections, spec, func() {
		runRefreshMediaItemsAndCollectionsJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunRefreshMediaItemsAndCollectionsJobNow() {
	go func() {
		defer logging.RecoverPanic("Refresh Media Items and Collections Job")
		recordManualRun(JobKeyRefreshMediaItemsAndCollections)
		runRefreshMediaItemsAndCollectionsJobBody(withManualRun(context.Background()))
	}()
}
