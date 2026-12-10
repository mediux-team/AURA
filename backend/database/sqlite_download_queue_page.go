package database

import (
	"aura/logging"
	"aura/models"
	"context"
	"database/sql"
	"encoding/json"
	"strings"
)

// DownloadQueuePage is one page of the Download Queue
type DownloadQueuePage struct {
	Jobs       []DownloadQueueJob `json:"jobs"`        // The page's jobs, downloading first then in the order they download
	Total      int                `json:"total"`       // The jobs of the chosen source
	AllTotal   int                `json:"all_total"`   // Every job in the queue
	Processing []DownloadQueueJob `json:"processing"`  // The jobs downloading now, without their item
	NextJobID  int64              `json:"next_job_id"` // The job that downloads next, 0 when none is waiting
	Sources    map[string]int     `json:"sources"`     // How many jobs each source added
}

// queueJobSource is a job's source. One that doesn't say and the old Add to Queue are the Download Window, like models.DownloadSource.
const queueJobSource = `CASE WHEN source IN ('', '` + models.SourceDownloadQueue + `') THEN '` + models.SourceDownloadWindow + `' ELSE source END`

const queueJobColumns = `id, tmdb_id, library_title, edition, media_item_title, payload, status,
       result_message, result_errors, result_warnings, created_at, started_at, finished_at`

// queueJobMatches matches a job whose item, library, set title or set creator contains the search, or every job when it's empty.
// The sets are only searched in a payload that reads, as json_each can fail the whole query on a damaged one.
const queueJobMatches = `(? = '' OR media_item_title LIKE ? ESCAPE '\' OR library_title LIKE ? ESCAPE '\' OR CASE WHEN json_valid(payload) THEN EXISTS (
	SELECT 1 FROM json_each(payload, '$.poster_sets')
	WHERE json_extract(value, '$.title') LIKE ? ESCAPE '\' OR json_extract(value, '$.creator') LIKE ? ESCAPE '\') ELSE 0 END)`

// queueJobMatchArgs are the arguments of queueJobMatches
func queueJobMatchArgs(search string) []any {
	pattern := likeContains(search)
	return []any{strings.TrimSpace(search), pattern, pattern, pattern, pattern}
}

// GetDownloadQueuePage gets one page of the Download Queue. source is a source to show only its jobs, or empty for every job.
// search shows only the jobs matching it. Sources and AllTotal are always of the whole queue. limit -1 is every job.
func (s *SQliteDB) GetDownloadQueuePage(ctx context.Context, source, search string, limit, offset int) (page DownloadQueuePage, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get a Page of the Download Queue", logging.LevelTrace)
	defer logAction.Complete()

	page = DownloadQueuePage{Jobs: []DownloadQueueJob{}, Processing: []DownloadQueueJob{}, Sources: map[string]int{}}
	if s == nil || s.conn == nil {
		logAction.SetError("DB: connection is nil", "", map[string]any{})
		return page, *logAction.Error
	}

	// How many jobs each source added
	rows, err := s.conn.QueryContext(ctx, `
SELECT `+queueJobSource+` AS job_source, COUNT(*)
FROM DownloadQueueJobs
WHERE status IN ('pending', 'processing')
GROUP BY job_source;`)
	if err != nil {
		logAction.SetError("DB: count Download Queue sources failed", err.Error(), map[string]any{"error": err.Error()})
		return page, *logAction.Error
	}
	for rows.Next() {
		var jobSource string
		var count int
		if err := rows.Scan(&jobSource, &count); err != nil {
			rows.Close()
			logAction.SetError("DB: scan Download Queue sources failed", err.Error(), map[string]any{"error": err.Error()})
			return page, *logAction.Error
		}
		page.Sources[jobSource] = count
		page.AllTotal += count
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		logAction.SetError("DB: reading Download Queue sources failed", rowsErr.Error(), map[string]any{"error": rowsErr.Error()})
		return page, *logAction.Error
	}

	switch {
	case strings.TrimSpace(search) != "":
		args := append([]any{source, source}, queueJobMatchArgs(search)...)
		if err := s.conn.QueryRowContext(ctx, `
SELECT COUNT(*) FROM DownloadQueueJobs
WHERE status IN ('pending', 'processing') AND (? = '' OR `+queueJobSource+` = ?) AND `+queueJobMatches+`;`, args...).Scan(&page.Total); err != nil {
			logAction.SetError("DB: count the matching Download Queue jobs failed", err.Error(), map[string]any{"error": err.Error()})
			return page, *logAction.Error
		}
	case source == "":
		page.Total = page.AllTotal
	default:
		page.Total = page.Sources[source]
	}

	// The page's jobs
	q := `
SELECT ` + queueJobColumns + `
FROM DownloadQueueJobs
WHERE status IN ('pending', 'processing') AND (? = '' OR ` + queueJobSource + ` = ?) AND ` + queueJobMatches + `
ORDER BY CASE status WHEN 'processing' THEN 0 ELSE 1 END, created_at ASC, id ASC
LIMIT ? OFFSET ?;`
	args := append([]any{source, source}, queueJobMatchArgs(search)...)
	if page.Jobs, Err = s.queryDownloadQueueJobs(ctx, q, append(args, limit, max(0, offset))...); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return page, *logAction.Error
	}

	// The jobs downloading now, shown above every page. Their item isn't needed.
	processingRows, err := s.conn.QueryContext(ctx, `
SELECT id, media_item_title, `+queueJobSource+`, created_at, started_at
FROM DownloadQueueJobs
WHERE status = 'processing'
ORDER BY started_at ASC, id ASC;`)
	if err != nil {
		logAction.SetError("DB: get the downloading Download Queue jobs failed", err.Error(), map[string]any{"error": err.Error()})
		return page, *logAction.Error
	}
	for processingRows.Next() {
		job := DownloadQueueJob{Status: "processing"}
		if err := processingRows.Scan(&job.ID, &job.MediaItemTitle, &job.Payload.Source, &job.CreatedAt, &job.StartedAt); err != nil {
			processingRows.Close()
			logAction.SetError("DB: scan the downloading Download Queue jobs failed", err.Error(), map[string]any{"error": err.Error()})
			return page, *logAction.Error
		}
		page.Processing = append(page.Processing, job)
	}
	processingErr := processingRows.Err()
	processingRows.Close()
	if processingErr != nil {
		logAction.SetError("DB: reading the downloading Download Queue jobs failed", processingErr.Error(), map[string]any{"error": processingErr.Error()})
		return page, *logAction.Error
	}

	// The job that downloads next
	err = s.conn.QueryRowContext(ctx, `
SELECT id FROM DownloadQueueJobs
WHERE status = 'pending'
ORDER BY created_at ASC, id ASC
LIMIT 1;`).Scan(&page.NextJobID)
	if err != nil && err != sql.ErrNoRows {
		logAction.SetError("DB: get the next Download Queue job failed", err.Error(), map[string]any{"error": err.Error()})
		return page, *logAction.Error
	}

	logAction.AppendResult("total", page.Total)
	logAction.AppendResult("page_jobs", len(page.Jobs))
	return page, logging.LogErrorInfo{}
}

// GetDownloadQueueJobIDs gets the IDs of the jobs in the Download Queue
func (s *SQliteDB) GetDownloadQueueJobIDs(ctx context.Context) (ids []int64, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get the Download Queue Job IDs", logging.LevelTrace)
	defer logAction.Complete()

	ids = []int64{}
	if s == nil || s.conn == nil {
		logAction.SetError("DB: connection is nil", "", map[string]any{})
		return ids, *logAction.Error
	}
	rows, err := s.conn.QueryContext(ctx, `SELECT id FROM DownloadQueueJobs ORDER BY created_at ASC, id ASC;`)
	if err != nil {
		logAction.SetError("DB: SELECT Download Queue Job IDs failed", err.Error(), map[string]any{"error": err.Error()})
		return ids, *logAction.Error
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			logAction.SetError("DB: scan Download Queue Job IDs failed", err.Error(), map[string]any{"error": err.Error()})
			return ids, *logAction.Error
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		logAction.SetError("DB: reading Download Queue Job IDs failed", err.Error(), map[string]any{"error": err.Error()})
		return ids, *logAction.Error
	}
	logAction.SetOutcomef("%d jobs", len(ids))
	return ids, logging.LogErrorInfo{}
}

// queryDownloadQueueJobs runs a query for the queue job columns, and reads each job with its item
func (s *SQliteDB) queryDownloadQueueJobs(ctx context.Context, q string, args ...any) (jobs []DownloadQueueJob, Err logging.LogErrorInfo) {
	jobs = []DownloadQueueJob{}
	rows, err := s.conn.QueryContext(ctx, q, args...)
	if err != nil {
		return jobs, logging.LogErrorInfo{Message: "DB: SELECT DownloadQueueJobs failed", Detail: map[string]any{"error": err.Error()}}
	}
	defer rows.Close()
	for rows.Next() {
		var job DownloadQueueJob
		var payload, errsJSON, warningsJSON string
		if err := rows.Scan(
			&job.ID, &job.TMDB_ID, &job.LibraryTitle, &job.Edition, &job.MediaItemTitle,
			&payload, &job.Status, &job.ResultMessage, &errsJSON, &warningsJSON,
			&job.CreatedAt, &job.StartedAt, &job.FinishedAt,
		); err != nil {
			return jobs, logging.LogErrorInfo{Message: "DB: scan DownloadQueueJobs failed", Detail: map[string]any{"error": err.Error()}}
		}
		// A damaged job is still listed, so it can be removed
		_ = decodeJobPayload(&job, payload)
		_ = json.Unmarshal([]byte(errsJSON), &job.ResultErrors)
		_ = json.Unmarshal([]byte(warningsJSON), &job.ResultWarnings)
		jobs = append(jobs, job)
	}
	if err := rows.Err(); err != nil {
		return jobs, logging.LogErrorInfo{Message: "DB: reading DownloadQueueJobs failed", Detail: map[string]any{"error": err.Error()}}
	}
	return jobs, logging.LogErrorInfo{}
}
