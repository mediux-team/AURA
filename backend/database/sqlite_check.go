package database

import (
	"aura/logging"
	"context"
	"fmt"
	"regexp"
	"slices"
)

// jsonColumns are the columns that hold JSON. SQLite's integrity check doesn't read inside values, so they're checked on their own.
// rowID is the column that names a damaged row.
var jsonColumns = []struct{ table, column, rowID string }{
	{"MediaItems", "guids", "rowid"},
	{"DownloadQueueJobs", "payload", "id"},
	{"DownloadQueueJobs", "result_errors", "id"},
	{"DownloadQueueJobs", "result_warnings", "id"},
	{"DownloadHistory", "failed_images", "id"},
	{"DownloadHistory", "selected_types", "id"},
	{"DownloadEvents", "image_types", "rowid"},
	{"StatisticsSnapshots", "data", "rowid"},
	{"WatchedItems", "known_sets", "tmdb_id || ' ' || library_title"},
	{"AutoDownloadCheck", "data", "rowid"},
}

// Most problems and damaged rows listed, so a badly damaged database doesn't fill the log
const checkListLimit = 20

// DamagedJSON is a column with rows whose JSON doesn't read
type DamagedJSON struct {
	Table  string   `json:"table"`
	Column string   `json:"column"`
	Count  int      `json:"count"`
	Rows   []string `json:"rows"` // The first rows, by their ID
}

// DatabaseCheck is what CheckDatabase found
type DatabaseCheck struct {
	Problems    []string      // From SQLite's integrity check, empty when the file is fine
	DamagedJSON []DamagedJSON // Columns with JSON that doesn't read
}

// CheckDatabase checks the database file with SQLite's integrity check, and the JSON in each column that holds it
func (s *SQliteDB) CheckDatabase(ctx context.Context) (check DatabaseCheck, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Check the Database", logging.LevelDebug)
	defer logAction.Complete()

	if s == nil || s.conn == nil {
		logAction.SetError("DB: connection is nil", "", map[string]any{})
		return check, *logAction.Error
	}

	rows, err := s.conn.QueryContext(ctx, fmt.Sprintf("PRAGMA integrity_check(%d);", checkListLimit))
	if err != nil {
		logAction.SetError("DB: integrity check failed", err.Error(), map[string]any{"error": err.Error()})
		return check, *logAction.Error
	}
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			rows.Close()
			logAction.SetError("DB: reading the integrity check failed", err.Error(), map[string]any{"error": err.Error()})
			return check, *logAction.Error
		}
		if line != "ok" {
			check.Problems = append(check.Problems, line)
		}
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		logAction.SetError("DB: reading the integrity check failed", rowsErr.Error(), map[string]any{"error": rowsErr.Error()})
		return check, *logAction.Error
	}

	for _, c := range jsonColumns {
		// A table an older database doesn't have yet is skipped
		var exists int
		if err := s.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?;`, c.table, c.column).Scan(&exists); err != nil {
			logAction.SetError("DB: reading a table's columns failed", err.Error(), map[string]any{"error": err.Error(), "table": c.table})
			return check, *logAction.Error
		}
		if exists == 0 {
			continue
		}

		damaged := DamagedJSON{Table: c.table, Column: c.column, Rows: []string{}}
		where := fmt.Sprintf(`WHERE json_valid("%s") = 0`, c.column)
		if err := s.conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM "%s" %s;`, c.table, where)).Scan(&damaged.Count); err != nil {
			logAction.SetError("DB: checking a column's JSON failed", err.Error(), map[string]any{"error": err.Error(), "table": c.table, "column": c.column})
			return check, *logAction.Error
		}
		if damaged.Count == 0 {
			continue
		}
		idRows, err := s.conn.QueryContext(ctx, fmt.Sprintf(`SELECT CAST(%s AS TEXT) FROM "%s" %s LIMIT %d;`, c.rowID, c.table, where, checkListLimit))
		if err != nil {
			logAction.SetError("DB: listing the damaged rows failed", err.Error(), map[string]any{"error": err.Error(), "table": c.table, "column": c.column})
			return check, *logAction.Error
		}
		for idRows.Next() {
			var id string
			if err := idRows.Scan(&id); err == nil {
				damaged.Rows = append(damaged.Rows, id)
			}
		}
		idRows.Close()
		check.DamagedJSON = append(check.DamagedJSON, damaged)
	}

	logAction.AppendResult("problems", len(check.Problems))
	logAction.AppendResult("damaged_json_columns", len(check.DamagedJSON))
	return check, logging.LogErrorInfo{}
}

// indexProblem names the index in a problem about one, like "row 5 missing from index idx_name"
var indexProblem = regexp.MustCompile(`(?:missing from index|wrong # of entries in index|non-unique entry in index) ([A-Za-z0-9_]+)$`)

// DamagedIndexes returns the indexes the problems are about, and false when a problem isn't about an index
func DamagedIndexes(problems []string) (indexes []string, onlyIndexes bool) {
	for _, problem := range problems {
		match := indexProblem.FindStringSubmatch(problem)
		if match == nil {
			return nil, false
		}
		if !slices.Contains(indexes, match[1]) {
			indexes = append(indexes, match[1])
		}
	}
	return indexes, len(indexes) > 0
}

// RebuildIndexes rebuilds indexes from their tables' rows, which fixes a damaged index without losing anything
func (s *SQliteDB) RebuildIndexes(ctx context.Context, indexes []string) (Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Rebuild Indexes", logging.LevelDebug)
	defer logAction.Complete()

	if s == nil || s.conn == nil {
		logAction.SetError("DB: connection is nil", "", map[string]any{})
		return *logAction.Error
	}
	for _, index := range indexes {
		if _, err := s.conn.ExecContext(ctx, fmt.Sprintf(`REINDEX "%s";`, index)); err != nil {
			logAction.SetError("DB: rebuilding an index failed", err.Error(), map[string]any{"error": err.Error(), "index": index})
			return *logAction.Error
		}
	}
	logAction.AppendResult("indexes", indexes)
	return logging.LogErrorInfo{}
}
