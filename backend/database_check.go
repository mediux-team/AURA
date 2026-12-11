package main

import (
	"aura/database"
	"aura/logging"
	"context"
	"fmt"
	"strings"
)

// How many times damaged indexes are rebuilt before the damage is reported
const maxIndexRebuilds = 3

// checkDatabase checks the database for damage and logs what it finds, so a user can share the log line instead of the database
func checkDatabase() {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Database Check")
	defer ld.Log()
	logAction := ld.AddAction("Checking the Database", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer logAction.Complete()

	check, Err := database.CheckDatabase(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}

	// Damaged indexes are rebuilt from their tables, nothing is lost.
	// Only the first problems are listed, so more indexes can show up when it's checked again.
	rebuilt := []string{}
	for range maxIndexRebuilds {
		indexes, onlyIndexes := database.DamagedIndexes(check.Problems)
		if !onlyIndexes {
			break
		}
		if Err := database.RebuildIndexes(ctx, indexes); Err.Message != "" {
			logAction.AppendWarning("rebuild_indexes", Err.Message)
			break
		}
		rebuilt = append(rebuilt, indexes...)
		if check, Err = database.CheckDatabase(ctx); Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return
		}
	}
	if len(rebuilt) > 0 {
		logAction.AppendResult("rebuilt_indexes", rebuilt)
		if len(check.Problems) == 0 {
			logAction.AppendWarning("message", "Some of the database's indexes were damaged and have been rebuilt, nothing was lost. "+
				"If this keeps happening, keep /config on a local disk, not a network share or Unraid's /mnt/user.")
		}
	}

	if len(check.Problems) > 0 {
		logAction.SetError("The database file is damaged",
			"Restore a recent backup from Settings > Backups. A database on a network share, or on Unraid's /mnt/user, can be damaged, so keep /config on a local disk like /mnt/cache.",
			map[string]any{"problems": check.Problems})
	}
	if len(check.DamagedJSON) > 0 {
		names := []string{}
		for _, damaged := range check.DamagedJSON {
			names = append(names, fmt.Sprintf("%s.%s (%d)", damaged.Table, damaged.Column, damaged.Count))
		}
		logAction.AppendWarning("damaged_rows", check.DamagedJSON)
		logAction.AppendWarning("message", "Some saved data is damaged: "+strings.Join(names, ", "))
	}
	if len(check.Problems) == 0 && len(check.DamagedJSON) == 0 {
		if len(rebuilt) > 0 {
			logAction.Done("rebuilt damaged indexes: " + strings.Join(rebuilt, ", "))
		} else {
			logAction.Done("no damage found")
		}
	}
}
