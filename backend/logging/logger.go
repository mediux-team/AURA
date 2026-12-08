package logging

import (
	"time"
)

// Complete finalizes LogData before logging.
func (ld *LogData) Complete() {
	if ld.Status == "" {
		ld.Status = StatusSuccess
	}
	ld.ElapsedMicroseconds = time.Since(ld.Timestamp).Microseconds()

	// Complete all actions
	for _, action := range ld.Actions {
		completeAllSubActions(action)
	}
}

func completeAllSubActions(action *LogAction) {
	action.Complete()
	for _, sub := range action.SubActions {
		sub.Complete()
		if len(sub.SubActions) > 0 {
			completeAllSubActions(sub)
		}
	}
}

// Log writes the structured log using zerolog.
func (ld *LogData) Log() {
	ld.mu.Lock()
	closed := ld.closed
	ld.mu.Unlock()
	if closed {
		return
	}
	untrackRun(ld)
	ld.write()
}

// write writes the run's line
func (ld *LogData) write() {
	ld.Complete()

	highestLevel := runLevel(ld.Actions)
	if ld.parent != nil {
		ld.parent.countItem(itemStatus(ld, highestLevel))
	}

	// Skip logging if below global log level and no route info
	if int(LogLevel) > LogLevelToInt(highestLevel) && ld.Route == nil {
		return
	}

	// Steps below the log level are left out, unless the run failed
	hasWarn := ld.Status != StatusError && checkActionsForWarnings(ld.Actions)
	if ld.Status != StatusError {
		ld.Actions = filterSteps(ld.Actions, LevelError)
	}
	capResults(ld.Actions)

	// Select zerolog event level
	level := LevelDebug
	event := runLogger.Debug()
	if !hasWarn {
		switch highestLevel {
		case LevelError:
			event, level = runLogger.Error(), LevelError
			ld.Status = StatusError
		case LevelWarn:
			event, level = runLogger.Warn(), LevelWarn
		case LevelInfo:
			event, level = runLogger.Info(), LevelInfo
		case LevelDebug:
			event, level = runLogger.Debug(), LevelDebug
		case LevelTrace:
			event, level = runLogger.Trace(), LevelTrace
		}
	} else {
		if highestLevel != LevelError {
			event, level = runLogger.Warn(), LevelWarn
		} else {
			event, level = runLogger.Error(), LevelError
			ld.Status = StatusError
		}
	}

	// Add fields to log event
	event.Timestamp().
		Str("status", ld.Status).
		Int64("elapsed_us", ld.ElapsedMicroseconds)
	if ld.ID != "" {
		event.Str("run_id", ld.ID)
	}
	if ld.ParentID != "" {
		event.Str("parent_run_id", ld.ParentID)
	}
	if ld.ParentName != "" {
		event.Str("parent_run", ld.ParentName)
	}

	if len(ld.Actions) > 0 {
		event.Interface("actions", ld.Actions)
	}
	if ld.Route != nil {
		event.Interface("route", ld.Route)
	}
	ld.mu.Lock()
	if len(ld.Items) > 0 {
		event.Interface("items", ld.Items)
	}
	ld.mu.Unlock()

	// Only the entries written to the log file, the ones below the log level aren't
	written := event.Enabled()
	event.Msg(ld.Message)
	if written {
		publishWritten(ld)
		printRun(ld, level)
	}
}

func checkActionsForWarnings(actions []*LogAction) bool {
	for _, action := range actions {
		if action.Level == LevelWarn {
			return true
		}
		if len(action.SubActions) > 0 {
			if checkActionsForWarnings(action.SubActions) {
				return true
			}
		}
	}
	return false
}

// getHighestActionLevel recursively finds the highest log level among actions and sub-actions.
func getHighestActionLevel(actions []*LogAction) string {
	highest := LevelDebug
	for _, action := range actions {
		if LogLevelToInt(action.Level) > LogLevelToInt(highest) {
			highest = action.Level
		}
		if len(action.SubActions) > 0 {
			subHighest := getHighestActionLevel(action.SubActions)
			if LogLevelToInt(subHighest) > LogLevelToInt(highest) {
				highest = subHighest
			}
		}
	}
	return highest
}

// filterSteps leaves out the steps below the log level. A step is kept when it failed or warned,
// or when a step in it is kept, so the path to it is still there. within is the level of the step they're in.
func filterSteps(actions []*LogAction, within string) []*LogAction {
	var kept []*LogAction
	for _, action := range actions {
		if action.hidden {
			continue
		}
		level := cappedLevel(action.Level, within)
		action.SubActions = filterSteps(action.SubActions, level)
		if levelShown(level) || action.Status == StatusError || action.Status == StatusWarn ||
			len(action.Warnings) > 0 || len(action.SubActions) > 0 {
			kept = append(kept, action)
		}
	}
	return kept
}

// cappedLevel is a step's level, no higher than the step it's in, unless it warned or failed
func cappedLevel(level, within string) string {
	level = ifEmpty(level, LevelDebug)
	if level == LevelWarn || level == LevelError || within == "" {
		return level
	}
	if LogLevelToInt(within) < LogLevelToInt(level) {
		return within
	}
	return level
}

// stepLevel is the step's level, capped by the steps it's in
func stepLevel(a *LogAction) string {
	within := LevelError
	if a.parent != nil {
		within = stepLevel(a.parent)
	}
	return cappedLevel(a.Level, within)
}

// runLevel is the level of a run's own steps, raised when a step in them warned or failed
func runLevel(actions []*LogAction) string {
	level := LevelDebug
	for _, action := range actions {
		if LogLevelToInt(action.Level) > LogLevelToInt(level) {
			level = action.Level
		}
	}
	if deepest := getHighestActionLevel(actions); deepest == LevelError || (deepest == LevelWarn && level != LevelError) {
		level = deepest
	}
	return level
}
