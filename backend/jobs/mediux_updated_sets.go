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
	step := logging.CurrentActionFromContext(ctx)
	if truncated && step != nil {
		step.AppendWarning("truncated", "MediUX's list of updated sets left some out, AutoDownload checks them on its own schedule")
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
	// With items checked, the check says how they went
	if checkedItems == 0 && step != nil {
		step.SetOutcomef("%d sets changed on MediUX, none of them saved with auto download", len(setIDs))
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
	ctx, ld := logging.CreateLoggingContext(ctx, "Check MediUX for Updated Sets")
	defer ld.Recover()
	action := ld.AddAction("Check MediUX for Updated Sets", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	// Each MediUX path is asked for once per run
	ctx = mediux.OncePerRun(ctx)
	_, Err := checkUpdatedSets(ctx, time.Now())
	endJob(ctx, action, JobKeyCheckMediuxForUpdatedSets, Err)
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
		return nil
	}

	if err := addScheduledJob(JobKeyCheckMediuxForUpdatedSets, spec, func() {
		runCheckMediuxForUpdatedSetsJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunCheckMediuxForUpdatedSetsJobNow() {
	go func() {
		defer logging.RecoverPanic("Check MediUX for Updated Sets Job")
		recordManualRun(JobKeyCheckMediuxForUpdatedSets)
		runCheckMediuxForUpdatedSetsJobBody(withManualRun(context.Background()))
	}()
}
