package logging

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// The console shows each step of a background task as it ends, and one line for each request
var (
	consoleOut   io.Writer = os.Stdout
	consoleMu    sync.Mutex
	consoleColor = os.Getenv("NO_COLOR") == ""                        // NO_COLOR turns the colors off
	consoleJSON  = strings.EqualFold(os.Getenv("LOG_FORMAT"), "json") // LOG_FORMAT=json prints the log file's lines instead
)

const consoleTimeFormat = "2006/01/02 15:04:05"

// How much of a step's details fit on its line
const (
	consoleValueLength  = 60
	consoleFieldsLength = 240
	consolePathLength   = 5
	consoleEmptySteps   = 5 // Steps listed in a run's line about the steps without an outcome
)

type quietKeyType struct{}

// WithQuiet marks the runs started in ctx as not shown on the console, like a request that isn't logged
func WithQuiet(ctx context.Context) context.Context {
	return context.WithValue(ctx, quietKeyType{}, true)
}

// Show prints a quiet run's next steps and its line on the console, like a check that found something to do
func (ld *LogData) Show() {
	ld.setQuiet(false)
}

func isQuiet(ctx context.Context) bool {
	quiet, _ := ctx.Value(quietKeyType{}).(bool)
	return quiet
}

// printStep shows a background task's step on the console as it ends. It's called with the step locked.
func printStep(a *LogAction) {
	run := a.run
	level := stepLevel(a)
	if consoleJSON || run == nil || run.quiet.Load() || run.Route != nil || a.Name == "" || !levelShown(level) {
		return
	}
	// The run's line says what its step of the same name did
	if a.parent == nil && a.Name == run.Message {
		return
	}
	names := []string{}
	for step := a; step != nil; step = step.parent {
		if step.parent == nil && step.Name == run.Message {
			break
		}
		// A step named like the one it's in is shown once
		if len(names) > 0 && names[len(names)-1] == step.Name {
			continue
		}
		names = append(names, step.Name)
	}
	if len(names) == 0 || names[len(names)-1] != run.Message {
		names = append(names, run.Message)
	}
	if run.parent != nil {
		names = append(names, run.parent.Message)
	}
	slices.Reverse(names)

	duration := time.Duration(0)
	if a.Kind != KindEvent {
		duration = time.Duration(a.ElapsedMicroseconds) * time.Microsecond
	}
	printLine(a.Timestamp.Add(duration), level, names, a.Outcome, a.Result, a.Warnings, a.Status, stepError(a), duration)
}

// printRun shows the line for a run that was just written
func printRun(ld *LogData, level string) {
	level = consoleRequestLevel(ld, level)
	if consoleJSON || ld.quiet.Load() || !levelShown(level) {
		return
	}
	names := []string{ld.Message}
	if ld.parent != nil {
		names = []string{ld.parent.Message, ld.Message}
	}
	outcome := ""
	var result map[string]any
	ld.mu.Lock()
	for status, count := range ld.Items {
		if result == nil {
			result = map[string]any{}
		}
		result["items_"+status] = count
	}
	ld.mu.Unlock()
	if ld.Route != nil {
		names = []string{ld.Route.Method + " " + ld.Route.Path}
		if ld.Route.ResponseBytes > 0 {
			if result == nil {
				result = map[string]any{}
			}
			result["size"] = FormatBytes(int64(ld.Route.ResponseBytes))
		}
	}
	for _, action := range ld.Actions {
		if action.Name == ld.Message {
			outcome = action.Outcome
		}
	}
	status := ld.Status
	runError := firstError(ld.Actions)
	if runError != nil {
		status = StatusError
	}
	warnings := map[string]any{}
	if count := countWarnings(ld.Actions); count > 0 {
		warnings["steps"] = count
	}
	duration := time.Duration(ld.ElapsedMicroseconds) * time.Microsecond
	printLine(ld.Timestamp.Add(duration), level, names, outcome, result, warnings, status, runError, duration)

	ld.mu.Lock()
	empty := ld.emptySteps
	ld.mu.Unlock()
	if len(empty) > 0 {
		steps := "steps"
		if len(empty) == 1 {
			steps = "step"
		}
		shown := empty
		if len(shown) > consoleEmptySteps {
			shown = append(slices.Clone(shown[:consoleEmptySteps]), fmt.Sprintf("and %d more", len(empty)-consoleEmptySteps))
		}
		printLine(ld.Timestamp.Add(duration), LevelTrace, names, fmt.Sprintf("%d %s ended without an outcome: %s",
			len(empty), steps, strings.Join(shown, ", ")), nil, nil, StatusSuccess, nil, 0)
	}
}

// slowRequest is how long a read takes before the console shows it at its own level
const slowRequest = time.Second

// consoleRequestLevel is a request's level on the console. A read that went fine and fast, like the pages
// asking for the Download Queue, is shown at debug. Changes, slow reads and problems keep their level.
func consoleRequestLevel(ld *LogData, level string) string {
	if ld.Route == nil || level != LevelInfo || ld.Status != StatusSuccess {
		return level
	}
	switch ld.Route.Method {
	case "GET", "HEAD", "OPTIONS":
		if time.Duration(ld.ElapsedMicroseconds)*time.Microsecond < slowRequest {
			return LevelDebug
		}
	}
	return level
}

// stepError is the step's own error. One it got from a step of its own was already shown with that step.
func stepError(a *LogAction) *LogErrorInfo {
	if a.Error == nil || a.Status != StatusError {
		return nil
	}
	for _, sub := range a.SubActions {
		if sub.Error == a.Error {
			return &LogErrorInfo{Message: "a step failed"}
		}
	}
	return a.Error
}

// firstError is the first error of the steps, the deepest one that failed
func firstError(actions []*LogAction) *LogErrorInfo {
	for _, action := range actions {
		if action.Status != StatusError {
			continue
		}
		if deeper := firstError(action.SubActions); deeper != nil {
			return deeper
		}
		if action.Error != nil {
			return action.Error
		}
	}
	return nil
}

// countWarnings counts the steps with warnings
func countWarnings(actions []*LogAction) int {
	count := 0
	for _, action := range actions {
		if action.Status == StatusWarn || len(action.Warnings) > 0 {
			count++
		}
		count += countWarnings(action.SubActions)
	}
	return count
}

// levelShown is whether the log level setting shows the level
func levelShown(level string) bool {
	return LogLevelToInt(ifEmpty(level, LevelDebug)) >= int(LogLevel)
}

// printLine writes one console line: time, level, the step's path, what it did, its details and how long it took
func printLine(at time.Time, level string, names []string, outcome string, result, warnings map[string]any,
	status string, stepErr *LogErrorInfo, duration time.Duration) {
	var line strings.Builder
	line.WriteString(paint("90", at.Format(consoleTimeFormat)))
	line.WriteString(" ")
	shownLevel := level
	switch {
	case stepErr != nil:
		shownLevel = LevelError
	case status == StatusWarn && LogLevelToInt(level) < LogLevelToInt(LevelWarn):
		shownLevel = LevelWarn
	}
	line.WriteString(levelLabel(shownLevel))
	line.WriteString(" ")

	// A long path keeps the run and the last steps
	if len(names) > consolePathLength {
		names = append([]string{names[0], "…"}, names[len(names)-(consolePathLength-2):]...)
	}
	for i, name := range names {
		if i == len(names)-1 {
			line.WriteString(paint("1", name))
			break
		}
		line.WriteString(name)
		line.WriteString(paint("90", " › "))
	}

	if outcome != "" {
		line.WriteString(": ")
		line.WriteString(outcome)
	}
	if stepErr != nil {
		line.WriteString(paint("31", ": failed: "+stepErr.Message))
		if stepErr.Help != "" {
			line.WriteString(paint("31", " ("+stepErr.Help+")"))
		}
	}
	if fields := formatFields(result); fields != "" {
		line.WriteString("  ")
		line.WriteString(fields)
	}
	if fields := formatFields(warnings); fields != "" {
		line.WriteString(paint("33", "  warnings: ") + fields)
	}
	if duration >= time.Millisecond {
		line.WriteString(paint("90", " ("+formatDuration(duration)+")"))
	}
	line.WriteString("\n")

	consoleMu.Lock()
	defer consoleMu.Unlock()
	_, _ = io.WriteString(consoleOut, line.String())
}

// levelLabel is the level as the console shows it, like [INFO], padded so the lines after it line up
func levelLabel(level string) string {
	label := "[" + strings.ToUpper(ifEmpty(level, LevelDebug)) + "]"
	padding := strings.Repeat(" ", max(0, len("[DEBUG]")-len(label)))
	switch level {
	case LevelError:
		label = paint("31", label)
	case LevelWarn:
		label = paint("33", label)
	case LevelInfo:
		label = paint("32", label)
	case LevelDebug:
		label = paint("36", label)
	case LevelTrace:
		label = paint("35", label)
	}
	return label + padding
}

// paint colors the text, unless NO_COLOR is set
func paint(code, text string) string {
	if !consoleColor || text == "" {
		return text
	}
	return "\033[" + code + "m" + text + "\033[0m"
}

// formatFields is the details as key=value, sorted, with long values cut short
func formatFields(fields map[string]any) string {
	if len(fields) == 0 {
		return ""
	}
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	var out strings.Builder
	for _, key := range keys {
		pair := paint("36", key+"=") + formatValue(fields[key])
		if out.Len() > 0 {
			if out.Len()+len(pair) > consoleFieldsLength {
				out.WriteString(" …")
				break
			}
			out.WriteString(" ")
		}
		out.WriteString(pair)
	}
	return out.String()
}

// formatValue is one detail's value on a console line
func formatValue(value any) string {
	text := ""
	switch v := value.(type) {
	case string:
		text = v
		if text == "" || strings.ContainsAny(text, " \t\"=") {
			text = fmt.Sprintf("%q", text)
		}
	case fmt.Stringer:
		text = v.String()
	case int, int64, int32, uint, uint64, float64, float32, bool:
		text = fmt.Sprint(v)
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			text = fmt.Sprint(v)
		} else {
			text = string(encoded)
		}
	}
	if len([]rune(text)) > consoleValueLength {
		text = string([]rune(text)[:consoleValueLength-1]) + "…"
	}
	return text
}

// formatDuration is a duration in its largest unit, like 12ms, 1.2s or 3m5s
func formatDuration(d time.Duration) string {
	switch {
	case d < time.Second:
		return fmt.Sprintf("%dms", d.Milliseconds())
	case d < time.Minute:
		return fmt.Sprintf("%.1fs", d.Seconds())
	default:
		return d.Round(time.Second).String()
	}
}
