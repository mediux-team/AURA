package main

import (
	"aura/database"
	"aura/jobs"
	"aura/logging"
	"context"
	"time"
)

// How long to wait for requests and running jobs to finish before stopping anyway
const shutdownTimeout = 8 * time.Second

// shutdown stops taking requests, waits for running jobs, then closes the database
func shutdown() {
	logging.LOGGER.Info().Timestamp().Msg("Shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := apiServer.Shutdown(ctx); err != nil {
		logging.LOGGER.Warn().Timestamp().Err(err).Msg("Stopped waiting for requests to finish")
	}
	jobs.StopJobs(ctx)
	jobs.StopDownloadQueueWorker(ctx)

	// The runs still going are written as they are
	unfinished := logging.FlushOpenRuns("aura shut down")

	// Closing the database removes AURA.db-wal and AURA.db-shm
	logCtx, ld := logging.CreateLoggingContext(context.Background(), "Shutdown")
	logAction := ld.AddAction("Shutdown", logging.LevelInfo)
	logCtx = logging.WithCurrentAction(logCtx, logAction)
	database.Close(logCtx)
	logAction.Donef("%d unfinished runs written", unfinished)
	ld.Log()

	logging.LOGGER.Info().Timestamp().Msg("Shut down")
}
