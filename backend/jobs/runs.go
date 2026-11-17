package jobs

import (
	"aura/logging"
	"sync"
	"time"
)

// jobStoppedUnexpectedly is a run's error until it finishes, so a panic shows as a failed run
const jobStoppedUnexpectedly = "The job stopped unexpectedly"

// JobRun is how a job's last run went
type JobRun struct {
	StartedAt  string `json:"started_at"`
	FinishedAt string `json:"finished_at"`
	Error      string `json:"error,omitempty"`    // Why the job failed
	Problems   int    `json:"problems,omitempty"` // How many of its steps had an error, when it still finished
}

// runResult is how a run ended
type runResult struct {
	err      string
	problems int
}

var (
	runsMu       sync.Mutex
	lastRuns     = map[JobKey]JobRun{}
	runningSince = map[JobKey]time.Time{}
)

// startRun marks a job as running. The function it returns, deferred in the job, records how the run went.
func startRun(key JobKey) func(result *runResult) {
	started := time.Now()
	runsMu.Lock()
	runningSince[key] = started
	runsMu.Unlock()
	return func(result *runResult) {
		runsMu.Lock()
		defer runsMu.Unlock()
		delete(runningSince, key)
		lastRuns[key] = JobRun{
			StartedAt:  started.Format(time.RFC3339),
			FinishedAt: time.Now().Format(time.RFC3339),
			Error:      result.err,
			Problems:   result.problems,
		}
	}
}

// resultOf is how a run went, from the job's own error and the steps in its log that had one
func resultOf(ld *logging.LogData, message string) runResult {
	return runResult{err: message, problems: countErrors(ld.Actions)}
}

// countErrors is how many of the steps had an error, with their sub-steps
func countErrors(actions []*logging.LogAction) int {
	count := 0
	for _, action := range actions {
		if action.Error != nil {
			count++
		}
		count += countErrors(action.SubActions)
	}
	return count
}

// runState is whether a job is running, since when, and its last run
func runState(key JobKey) (running bool, since string, last *JobRun) {
	runsMu.Lock()
	defer runsMu.Unlock()
	if started, ok := runningSince[key]; ok {
		running, since = true, started.Format(time.RFC3339)
	}
	if run, ok := lastRuns[key]; ok {
		last = &run
	}
	return running, since, last
}
