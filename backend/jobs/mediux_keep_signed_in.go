package jobs

import (
	"aura/config"
	"aura/logging"
	"aura/mediux"
	"context"
)

func runKeepMediuxSignedInJobBody(ctx context.Context) {
	// Running until it returns, then how it went
	result := runResult{err: jobStoppedUnexpectedly}
	defer startRun(JobKeyKeepMediuxSignedIn)(&result)
	ctx, ld := logging.CreateLoggingContext(ctx, "Keep MediUX Signed In")
	defer ld.Recover()
	action := ld.AddAction("Keep MediUX Signed In", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	signedIn, Err := keepSignedIn(ctx)
	switch {
	case Err.Message != "":
	case !signedIn:
		action.SetOutcome("not signed in to MediUX, nothing to do")
	default:
		action.SetOutcome("sign in refreshed")
	}
	endJob(ctx, action, JobKeyKeepMediuxSignedIn, Err)
	result = resultOf(ld, Err.Message)
	ld.Log()
}

// Refreshes the MediUX sign in, replaced in tests
var keepSignedIn = mediux.KeepSignedIn

// Whether aura is signed in to MediUX, replaced in tests
var mediuxSignedIn = func() bool { return mediux.IsSignedIn(context.Background()) }

// The job only runs while aura is signed in to MediUX
func init() {
	mediux.SignInChanged = func() {
		if err := StartKeepMediuxSignedInJob(); err != nil {
			logging.LOGGER.Error().Timestamp().Err(err).Msg("Failed to schedule Keep MediUX Signed In cron job")
		}
	}
}

func StartKeepMediuxSignedInJob() error {
	mu.Lock()
	defer mu.Unlock()

	if c == nil {
		logging.LOGGER.Error().Timestamp().Msg("Cron Jobs Scheduler is not initialized")
		return nil
	}

	removeScheduledJob(JobKeyKeepMediuxSignedIn)

	enabled, spec := config.Current.Jobs.KeepMediuxSignedIn.Resolve(config.JobDefaults.KeepMediuxSignedIn)
	if !enabled || !mediuxSignedIn() {
		return nil
	}

	if err := addScheduledJob(JobKeyKeepMediuxSignedIn, spec, func() {
		runKeepMediuxSignedInJobBody(context.Background())
	}); err != nil {
		return err
	}

	return nil
}

func RunKeepMediuxSignedInJobNow() {
	go func() {
		defer logging.RecoverPanic("Keep MediUX Signed In Job")
		recordManualRun(JobKeyKeepMediuxSignedIn)
		runKeepMediuxSignedInJobBody(withManualRun(context.Background()))
	}()
}
