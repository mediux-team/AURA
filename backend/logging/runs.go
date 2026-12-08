package logging

import (
	"context"
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"weak"
)

// The runs started and not yet written, and if they're reported when dropped. A run that is dropped without being written leaves on its own.
var (
	openMu   sync.Mutex
	openRuns = map[weak.Pointer[LogData]]bool{}
)

// The names of the runs dropped without being written, reported in dev mode when the next run starts
var droppedNames []string

// trackRun adds a new run to the open runs
func trackRun(ld *LogData) {
	key := weak.Make(ld)
	openMu.Lock()
	openRuns[key] = true
	dropped := droppedNames
	droppedNames = nil
	openMu.Unlock()
	runtime.AddCleanup(ld, droppedRun, droppedRunInfo{key: key, name: ld.Message})
	for _, name := range dropped {
		DevMsgf("The run '%s' was dropped without being written or discarded", name)
	}
}

type droppedRunInfo struct {
	key  weak.Pointer[LogData]
	name string
}

// droppedRun removes a run that was dropped without being written
func droppedRun(info droppedRunInfo) {
	openMu.Lock()
	defer openMu.Unlock()
	if report := openRuns[info.key]; report && devMode.Load() {
		droppedNames = append(droppedNames, info.name)
	}
	delete(openRuns, info.key)
}

// setQuiet hides the run from the console. A quiet run, like a request that isn't logged, isn't reported when dropped.
func (ld *LogData) setQuiet(quiet bool) {
	ld.quiet.Store(quiet)
	key := weak.Make(ld)
	openMu.Lock()
	if _, open := openRuns[key]; open {
		openRuns[key] = !quiet
	}
	openMu.Unlock()
}

// untrackRun removes a run from the open runs
func untrackRun(ld *LogData) {
	openMu.Lock()
	delete(openRuns, weak.Make(ld))
	openMu.Unlock()
}

// OpenRuns is the runs started and not yet written
func OpenRuns() []*LogData {
	openMu.Lock()
	defer openMu.Unlock()
	runs := make([]*LogData, 0, len(openRuns))
	for key := range openRuns {
		if ld := key.Value(); ld != nil {
			runs = append(runs, ld)
		}
	}
	return runs
}

// close stops the run from being written. It's false when it already was closed.
func (ld *LogData) close() bool {
	ld.mu.Lock()
	defer ld.mu.Unlock()
	if ld.closed {
		return false
	}
	ld.closed = true
	return true
}

// Discard drops the run without writing it, like a request that isn't logged
func (ld *LogData) Discard() {
	ld.close()
	untrackRun(ld)
}

// PageClosed is for a request whose page was closed before aura answered. Its failures become warnings,
// as they're from its work being stopped, and the run says the page was closed.
func (ld *LogData) PageClosed() {
	if !actionsHaveStatus(ld.Actions, StatusError) {
		return
	}
	failuresToWarnings(ld.Actions)
	if ld.Status == StatusError {
		ld.Status = StatusWarn
	}
	if len(ld.Actions) > 0 {
		ld.Actions[0].AppendWarning("request", "The page was closed before aura answered")
	}
}

// failuresToWarnings turns the failed steps into warnings that keep their error's details
func failuresToWarnings(actions []*LogAction) {
	for _, action := range actions {
		if action.Status == StatusError {
			action.Status, action.Level = StatusWarn, LevelWarn
			if action.Error != nil {
				action.AppendWarning("error", action.Error.Message)
			}
		}
		failuresToWarnings(action.SubActions)
	}
}

// FlushOpenRuns writes the runs that haven't finished, saying why they stopped. It returns how many there were.
func FlushOpenRuns(reason string) int {
	// Runs that were dropped without being written are collected first, so only the ones still going are left
	runtime.GC()
	runs := OpenRuns()
	for _, ld := range runs {
		if !ld.close() {
			continue
		}
		addEvent(ld.AddAction("Stopped before it finished", LevelWarn), LevelWarn, map[string]any{"reason": reason})
		ld.mu.Lock()
		if ld.Status != StatusError {
			ld.Status = StatusWarn
		}
		ld.mu.Unlock()
		ld.write()
	}
	return len(runs)
}

// Recover writes the run with the panic as its error, instead of aura stopping. Call it with defer.
func (ld *LogData) Recover() {
	if r := recover(); r != nil {
		ld.AddPanic(r, debug.Stack())
		ld.Log()
	}
}

// AddPanic adds the panic and its stack to the run as a failed step
func (ld *LogData) AddPanic(r any, stack []byte) {
	step := ld.AddAction("Panic", LevelError)
	step.Status, step.Level = StatusError, LevelError
	step.Error = &LogErrorInfo{
		Message: fmt.Sprint(r),
		Help:    "This is a bug in aura, please report it with this log",
		Detail:  map[string]any{"stack": string(stack)},
	}
	step.Complete()
}

// WritePanic writes a run of its own for a panic outside of a run
func WritePanic(name string, r any, stack []byte) {
	ld := NewLogData(name)
	ld.AddPanic(r, stack)
	ld.Log()
}

// PanicIn adds a recovered panic to the run in ctx, or writes it as a run of its own named name
func PanicIn(ctx context.Context, name string, r any, stack []byte) {
	if ld := LogDataFromContext(ctx); ld != nil {
		ld.AddPanic(r, stack)
		return
	}
	WritePanic(name, r, stack)
}
