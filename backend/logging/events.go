package logging

import (
	"context"
	"fmt"
	"regexp"
	"sync"
)

// SetOutcome says what the step did, in a few words, like "3 images downloaded"
func (a *LogAction) SetOutcome(outcome string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Outcome = outcome
}

// SetOutcomef is SetOutcome with a format
func (a *LogAction) SetOutcomef(format string, args ...any) {
	a.SetOutcome(fmt.Sprintf(format, args...))
}

// Done says what the step did and completes it
func (a *LogAction) Done(outcome string) {
	a.SetOutcome(outcome)
	a.Complete()
}

// Donef is Done with a format
func (a *LogAction) Donef(format string, args ...any) {
	a.Done(fmt.Sprintf(format, args...))
}

// Event logs something that happened, with its details, as a step of the current step.
// Outside of a run, it's written as a run of its own.
func Event(ctx context.Context, level, message string, fields map[string]any) {
	parent := CurrentActionFromContext(ctx)
	if parent == nil {
		ld := LogDataFromContext(ctx)
		if ld == nil {
			ld = NewLogData(message)
			addEvent(ld.AddAction(message, level), level, fields)
			ld.Log()
			return
		}
		parent = ld.AddAction(message, level)
		addEvent(parent, level, fields)
		return
	}
	addEvent(parent.AddSubAction(message, level), level, fields)
}

// addEvent makes the step an event with these details
func addEvent(event *LogAction, level string, fields map[string]any) {
	event.Kind = KindEvent
	if event.Result == nil {
		event.Result = make(map[string]any, len(fields))
	}
	for key, value := range fields {
		event.Result[key] = value
	}
	switch level {
	case LevelError:
		event.Status, event.Error = StatusError, &LogErrorInfo{Message: event.Name, Detail: fields}
	case LevelWarn:
		event.Status = StatusWarn
	}
	event.Complete()
}

// The names of the steps already reported in dev mode as having no outcome
var emptySteps sync.Map

// warnEmptyStep reports in dev mode, once for each name, a step that ended without saying what it did
func warnEmptyStep(a *LogAction) {
	if !devMode.Load() || a.Name == "" || a.Kind == KindEvent || a.Outcome != "" || len(a.Result) > 0 || len(a.Warnings) > 0 ||
		a.Error != nil || len(a.SubActions) > 0 {
		return
	}
	// Steps named the same but for an ID or a title are reported once
	name := stepPattern(a.Name)
	if _, reported := emptySteps.LoadOrStore(name, true); reported {
		return
	}
	// The log file gets a line for each, the console one line for the run
	if runLogger != nil {
		runLogger.Trace().Timestamp().Str("dev", "aura").Msgf("The step '%s' ended without an outcome or result", name)
	}
	if a.run != nil {
		a.run.mu.Lock()
		a.run.emptySteps = append(a.run.emptySteps, name)
		a.run.mu.Unlock()
	}
}

// The parts of a step's name that change from one item to the next: quoted titles, bracketed details and numbers
var stepNameDetails = regexp.MustCompile(`'[^']*'|"[^"]*"|\[[^\]]*\]|\d+`)

// stepPattern is the step's name with its titles, IDs and numbers as …, like "MediUX: GET /movies/…"
func stepPattern(name string) string {
	return stepNameDetails.ReplaceAllString(name, "…")
}
