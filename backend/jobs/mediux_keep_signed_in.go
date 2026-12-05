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
	defer func() {
		if r := recover(); r != nil {
			logging.LOGGER.Error().Timestamp().Interface("recover", r).Msg("PANIC: in KeepMediuxSignedInJob")
		}
	}()
	ctx, ld := logging.CreateLoggingContext(ctx, "Cron Job")
	action := ld.AddAction("Keep MediUX Signed In", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	signedIn, Err := keepSignedIn(ctx)
	switch {
	case Err.Message != "":
		logging.LOGGER.Error().Timestamp().Str("error", Err.Message).
			Str("next_run", nextRunString(JobKeyKeepMediuxSignedIn)).
			Msg("Error running Keep MediUX Signed In Job")
	case !signedIn:
		action.AppendResult("signed_in", false)
	default:
		action.AppendResult("signed_in", true)
	}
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
		logging.LOGGER.Info().Timestamp().Msg("Keep MediUX Signed In Job Stopped")
		return nil
	}

	if err := addScheduledJob(JobKeyKeepMediuxSignedIn, spec, func() {
		runKeepMediuxSignedInJobBody(context.Background())
	}); err != nil {
		return err
	}

	logging.LOGGER.Info().Timestamp().
		Str("cron", spec).
		Msg("Keep MediUX Signed In Job Started")
	return nil
}

func RunKeepMediuxSignedInJobNow() {
	go func() {
		defer logging.RecoverPanic("Keep MediUX Signed In Job")
		recordManualRun(JobKeyKeepMediuxSignedIn)
		runKeepMediuxSignedInJobBody(context.Background())
	}()
}
