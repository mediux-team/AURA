// Package logging writes what aura does as runs: a job, a request or one item of a job.
//
// A run is one line in the log file, with all its steps, written when it ends, so a whole run
// can be shared to debug it. The console shows each step of a background run as it ends, and
// one line for each request. LOG_FORMAT=json prints the file's lines instead, NO_COLOR turns
// the colors off.
//
// Starting and ending a run:
//
//	ctx, ld := logging.CreateLoggingContext(ctx, "Refresh MediUX Creators") // the job's name
//	defer ld.Recover()                                                   // a panic is written as the run's error
//	step := ld.AddAction("Refresh MediUX Creators", logging.LevelInfo)    // the run's own step, said by the run's line
//	ctx = logging.WithCurrentAction(ctx, step)
//	...
//	step.Donef("%d creators with sets", count) // what it did, in a few words
//	ld.Log()
//
// A run that turns out to have nothing worth writing, like a check that found nothing, calls
// ld.Discard. A check that runs often starts with logging.WithQuiet and calls ld.Show once it
// has something to do. Each item of a job, like one movie it checks, gets its own run from
// logging.ItemRun, written as soon as the item ends and linked to the job by parent_run_id.
// Something that happened, rather than a step that took time, is a logging.Event.
//
// Every step says what it did with Done or SetOutcome, or has a result, warnings or an error.
// In dev mode the steps that don't are listed on the console once per run.
//
// Levels:
//
//   - error: it failed, and the user has to do something about it
//   - warn: something was skipped or only partly worked, and aura carried on
//   - info: what the user would want to know happened, like a job, an item it changed or a request
//   - debug: the steps inside those, like a library or a set being read
//   - trace: the raw calls, like each request to a media server or MediUX, or each database query
//
// Steps below the log level are left out of the file, unless the run failed or a step in them
// warned. Long results are cut to their first 50 items or 2000 characters.
package logging
