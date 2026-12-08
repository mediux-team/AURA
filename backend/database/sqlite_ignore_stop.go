package database

import (
	"aura/logging"
	"context"
	"strings"
)

func (s *SQliteDB) StopIgnoringMediaItem(ctx context.Context, tmdbID, libraryTitle, edition string) (Err logging.LogErrorInfo) {
	Err = logging.LogErrorInfo{}

	if s == nil || s.conn == nil {
		return logging.LogErrorInfo{Message: "Database connection is nil"}
	}

	tmdbID = strings.TrimSpace(tmdbID)
	libraryTitle = strings.TrimSpace(libraryTitle)
	edition = strings.TrimSpace(edition)

	res, err := s.conn.ExecContext(ctx, `
        DELETE FROM IgnoredItems
        WHERE tmdb_id = ? AND library_title = ? AND edition = ?;
    `, tmdbID, libraryTitle, edition)
	if err != nil {
		_, logAction := logging.AddSubActionToContext(ctx, "Stopping ignore for media item", logging.LevelError)
		defer logAction.Complete()
		logAction.SetError("Failed to delete ignore entry from database", err.Error(), map[string]any{
			"error":         err.Error(),
			"tmdb_id":       tmdbID,
			"library_title": libraryTitle,
			"edition":       edition,
		})
		return *logAction.Error
	}

	n, _ := res.RowsAffected()
	logging.Event(ctx, logging.LevelDebug, "Stopped ignoring media item", map[string]any{"op": "DELETE", "table": "IgnoredItems", "count": n, "tmdb_id": tmdbID, "library_title": libraryTitle, "edition": edition})

	return Err
}
