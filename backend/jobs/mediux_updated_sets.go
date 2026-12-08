package jobs

import (
	"aura/config"
	autodownload "aura/download/auto"
	"aura/logging"
	"aura/mediux"
	"context"
	"sync"
	"time"
)

// MediUX stores feed pages for up to an hour, so each check also looks at the hour before the last one
const updatedSetsOverlap = time.Hour

// How far back the first check after aura starts looks
const updatedSetsFirstCheck = 24 * time.Hour

var updatedSets = struct {
	sync.Mutex
	lastCheck time.Time
	checked   map[string]time.Time // The update of each set that was already checked
}{checked: map[string]time.Time{}}

var (
	getChangedSets     = mediux.GetChangedSets
	checkItemsWithSets = autodownload.CheckItemsWithSets
)

// checkUpdatedSets runs the AutoDownload check for the saved sets updated on MediUX since the last check
func checkUpdatedSets(ctx context.Context, now time.Time) (checkedItems int, Err logging.LogErrorInfo) {
	updatedSets.Lock()
	defer updatedSets.Unlock()

	since := updatedSets.lastCheck.Add(-updatedSetsOverlap)
	if updatedSets.lastCheck.IsZero() {
		since = now.Add(-updatedSetsFirstCheck)
	}

	sets, truncated, Err := getChangedSets(ctx, since)
	if Err.Message != "" {
		return 0, Err
	}
	if truncated {
		logging.LOGGER.Warn().Timestamp().Msg("MediUX's list of updated sets left some out, AutoDownload checks them on its own schedule")
	}

	setIDs := map[string]bool{}
	for _, set := range sets {
		if updatedSets.checked[set.ID].Equal(set.UpdatedAt) {
			continue
		}
		setIDs[set.ID] = true
	}

	if len(setIDs) > 0 {
		checkedItems, Err = checkItemsWithSets(ctx, setIDs)
		if Err.Message != "" {
			return checkedItems, Err
		}
	}

	for _, set := range sets {
		updatedSets.checked[set.ID] = set.UpdatedAt
	}
	// Sets older than the next check's window aren't needed
	for id, updatedAt := range updatedSets.checked {
		if updatedAt.Before(now.Add(-updatedSetsOverlap)) {
			delete(updatedSets.checked, id)
		}
	}
	updatedSets.lastCheck = now
	return checkedItems, logging.LogErrorInfo{}
}

func runCheckMediuxForUpdatedSetsJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyCheckMediuxForUpdatedSets)(&result)
	defer func() {
		if r := recover(); r != nil {
			logging.LOGGER.Error().Timestamp().Interface("recover", r).Msg("PANIC: in CheckMediuxForUpdatedSetsJob")
		}
	}()
	ctx, ld := logging.CreateLoggingContext(ctx, "Cron Job")
	action := ld.AddAction("Check MediUX for Updated Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	checkedItems, Err := checkUpdatedSets(ctx, time.Now())
	if Err.Message != "" {
		logging.LOGGER.Error().Timestamp().Str("error", Err.Message).
			Str("next_run", nextRunString(JobKeyCheckMediuxForUpdatedSets)).
			Msg("Error running Check MediUX for Updated Sets Job")
	} else {
		action.AppendResult("checked_items", checkedItems)
		logging.LOGGER.Info().Timestamp().
			Int("checked_items", checkedItems).
			Str("next_run", nextRunString(JobKeyCheckMediuxForUpdatedSets)).
			Msg("Check MediUX for Updated Sets Job Completed")
	}
	result = resultOf(ld, Err.Message)
	ld.Log()
}

func StartCheckMediuxForUpdatedSetsJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyCheckMediuxForUpdatedSets)

	enabled, spec := config.Current.Jobs.CheckMediuxForUpdatedSets.Resolve(config.JobDefaults.CheckMediuxForUpdatedSets)
	if !enabled {
		logging.LOGGER.Info().Timestamp().Msg("Check MediUX for Updated Sets Job Stopped")
		return nil
	}

	if err := addScheduledJob(JobKeyCheckMediuxForUpdatedSets, spec, func() {
		runCheckMediuxForUpdatedSetsJobBody(context.Background())
	}); err != nil {
		return err
	}

	logging.LOGGER.Info().Timestamp().
		Str("cron", spec).
		Msg("Check MediUX for Updated Sets Job Started")
	return nil
}

func RunCheckMediuxForUpdatedSetsJobNow() {
	go func() {
		defer logging.RecoverPanic("Check MediUX for Updated Sets Job")
		recordManualRun(JobKeyCheckMediuxForUpdatedSets)
		runCheckMediuxForUpdatedSetsJobBody(context.Background())
	}()
}
