package jobs

import (
	"aura/config"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/mediux"
	"context"
)

func runUpgradeSavedSetsJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyUpgradeSavedSets)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Upgrade Saved Sets")
	defer ld.Recover()
	action := ld.AddAction("Upgrade Saved Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	upgrade, Err := autodownload.UpgradeSavedSets(ctx)
	if Err.Message == "" {
		action.SetOutcomef("%d saved items checked, %d upgraded", upgrade.Checked, upgrade.Upgraded)
	}
	endJob(ctx, action, JobKeyUpgradeSavedSets, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartUpgradeSavedSetsJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyUpgradeSavedSets)

	enabled, spec := config.Current.Jobs.UpgradeSavedSets.Resolve(config.JobDefaults.UpgradeSavedSets)
	if !enabled {
		return nil
	}

	if err := addScheduledJob(JobKeyUpgradeSavedSets, spec, func() {
		runUpgradeSavedSetsJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunUpgradeSavedSetsJobNow() {
	go func() {
		defer logging.RecoverPanic("Upgrade Saved Sets Job")
		recordManualRun(JobKeyUpgradeSavedSets)
		runUpgradeSavedSetsJobBody(withManualRun(context.Background()))
	}()
}
