package logging

import "context"

// ItemRun starts a run for one item of the run in ctx, like one movie a job checks. It's written on its own line
// as soon as it ends, linked to the job's run by parent_run_id, and the job's run counts how its items went.
func ItemRun(ctx context.Context, name string) (context.Context, *LogData) {
	ld := NewLogData(name)
	if parent := LogDataFromContext(ctx); parent != nil {
		ld.ParentID = parent.ID
		ld.ParentName = parent.Message
		ld.parent = parent
		ld.setQuiet(parent.quiet.Load())
	}
	return WithCurrentAction(WithLogData(ctx, ld), nil), ld
}

// countItem adds an item run that ended to its job's counts
func (ld *LogData) countItem(status string) {
	ld.mu.Lock()
	defer ld.mu.Unlock()
	if ld.Items == nil {
		ld.Items = map[string]int{}
	}
	ld.Items[status]++
}

// itemStatus is how an item run went: success, warn or error
func itemStatus(ld *LogData, highestLevel string) string {
	switch {
	case ld.Status == StatusError || highestLevel == LevelError:
		return StatusError
	case ld.Status == StatusWarn || highestLevel == LevelWarn || checkActionsForWarnings(ld.Actions):
		return StatusWarn
	}
	return StatusSuccess
}
