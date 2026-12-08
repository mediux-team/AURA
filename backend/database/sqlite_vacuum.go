package database

import (
	"aura/logging"
	"context"
)

func getDBSizeMiB(ctx context.Context, s *SQliteDB) (sizeMiB float64, err error) {
	var pageCount int64
	var pageSize int64

	err = s.conn.QueryRowContext(ctx, "PRAGMA page_count;").Scan(&pageCount)
	if err != nil {
		return 0, err
	}

	err = s.conn.QueryRowContext(ctx, "PRAGMA page_size;").Scan(&pageSize)
	if err != nil {
		return 0, err
	}

	return float64(pageCount*pageSize) / (1024.0 * 1024.0), nil
}

func (s *SQliteDB) Vacuum(ctx context.Context) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Running VACUUM on Database", logging.LevelDebug)
	defer logAction.Complete()

	dbSizeCurrent, err := getDBSizeMiB(ctx, s)
	if err != nil {
		logAction.SetError("Failed to get current database size", err.Error(), map[string]any{
			"error": err.Error(),
		})
		return *logAction.Error
	}

	// Check if freelist_count is greater than 5000
	var freeListCount int64
	err = s.conn.QueryRowContext(ctx, "PRAGMA freelist_count;").Scan(&freeListCount)
	if err != nil {
		logAction.SetError("Failed to get freelist_count", err.Error(), map[string]any{
			"error": err.Error(),
		})
		return *logAction.Error
	}

	if freeListCount < 5000 {
		logAction.SetOutcomef("not needed, %s with %d free pages", mibSize(dbSizeCurrent), freeListCount)
		return logging.LogErrorInfo{}
	}

	// Perform VACUUM
	_, err = s.conn.ExecContext(ctx, "VACUUM;")
	if err != nil {
		logAction.SetError("Failed to VACUUM database", err.Error(), map[string]any{
			"error": err.Error(),
		})
		return *logAction.Error
	}

	dbSizeNew, err := getDBSizeMiB(ctx, s)
	if err != nil {
		logAction.SetError("Failed to get new database size", err.Error(), map[string]any{
			"error": err.Error(),
		})
		return *logAction.Error
	}

	logAction.Level = logging.LevelInfo
	logAction.SetOutcomef("%s to %s, %d free pages removed", mibSize(dbSizeCurrent), mibSize(dbSizeNew), freeListCount)
	return logging.LogErrorInfo{}
}

// mibSize is a size in MiB as a readable size, like 26.4 MB
func mibSize(mib float64) string {
	return logging.FormatBytes(int64(mib * 1024 * 1024))
}
