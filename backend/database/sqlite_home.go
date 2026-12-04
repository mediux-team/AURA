package database

import (
	"aura/logging"
	"aura/models"
	"context"
	"time"
)

// GetRecentDownloadEvents returns the newest downloads, without the ones counted from the saved sets
func GetRecentDownloadEvents(ctx context.Context, limit int) (events []models.DownloadEvent, Err logging.LogErrorInfo) {
	rows, Err := statisticsQuery(ctx, `
SELECT tmdb_id, library_title, edition, media_item_title, media_item_type, set_id, set_title, set_type, set_creator,
       source, kind, images_succeeded, images_failed, bytes, created_at
FROM DownloadEvents WHERE estimated = 0
ORDER BY created_at DESC, id DESC
LIMIT ?;`, limit)
	if Err.Message != "" {
		return nil, Err
	}
	defer rows.Close()
	events = []models.DownloadEvent{}
	for rows.Next() {
		var event models.DownloadEvent
		var createdAt string
		if err := rows.Scan(&event.TMDB_ID, &event.LibraryTitle, &event.Edition, &event.MediaItemTitle, &event.MediaItemType,
			&event.SetID, &event.SetTitle, &event.SetType, &event.SetCreator, &event.Source, &event.Kind,
			&event.ImagesSucceeded, &event.ImagesFailed, &event.Bytes, &createdAt); err != nil {
			return nil, logging.LogErrorInfo{Message: "Failed to read the recent downloads", Detail: map[string]any{"error": err.Error()}}
		}
		event.CreatedAt = parseEventTime(createdAt)
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, logging.LogErrorInfo{Message: "Failed to read the recent downloads", Detail: map[string]any{"error": err.Error()}}
	}
	return events, logging.LogErrorInfo{}
}

// GetSourceDownloadTotals returns the sets and images a source downloaded since a time
func GetSourceDownloadTotals(ctx context.Context, source string, since time.Time) (sets, images, failed int, Err logging.LogErrorInfo) {
	where, args := sinceSQL(since)
	rows, Err := statisticsQuery(ctx, `
SELECT COUNT(*), COALESCE(SUM(images_succeeded), 0), COALESCE(SUM(images_failed), 0)
FROM DownloadEvents WHERE source = ? AND estimated = 0 AND `+where+`;`, append([]any{source}, args...)...)
	if Err.Message != "" {
		return 0, 0, 0, Err
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&sets, &images, &failed); err != nil {
			return 0, 0, 0, logging.LogErrorInfo{Message: "Failed to read the download totals", Detail: map[string]any{"error": err.Error()}}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, 0, 0, logging.LogErrorInfo{Message: "Failed to read the download totals", Detail: map[string]any{"error": err.Error()}}
	}
	return sets, images, failed, logging.LogErrorInfo{}
}

// GetImagesDownloadedSince returns the images downloaded since a time, without the ones counted from the saved sets
func GetImagesDownloadedSince(ctx context.Context, since time.Time) (images int, Err logging.LogErrorInfo) {
	where, args := sinceSQL(since)
	rows, Err := statisticsQuery(ctx, `
SELECT COALESCE(SUM(images_succeeded), 0) FROM DownloadEvents WHERE estimated = 0 AND `+where+`;`, args...)
	if Err.Message != "" {
		return 0, Err
	}
	defer rows.Close()
	if rows.Next() {
		if err := rows.Scan(&images); err != nil {
			return 0, logging.LogErrorInfo{Message: "Failed to read the images downloaded", Detail: map[string]any{"error": err.Error()}}
		}
	}
	if err := rows.Err(); err != nil {
		return 0, logging.LogErrorInfo{Message: "Failed to read the images downloaded", Detail: map[string]any{"error": err.Error()}}
	}
	return images, logging.LogErrorInfo{}
}

// parseEventTime reads a created_at, which is saved in UTC
func parseEventTime(value string) time.Time {
	for _, layout := range []string{"2006-01-02 15:04:05", time.RFC3339Nano, "2006-01-02T15:04:05Z"} {
		if t, err := time.ParseInLocation(layout, value, time.UTC); err == nil {
			return t
		}
	}
	return time.Time{}
}
