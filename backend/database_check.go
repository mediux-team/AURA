package main

import (
	"aura/database"
	"aura/logging"
	"context"
	"fmt"
	"strings"
)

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
		logAction.Done("no damage found")
	}
}
