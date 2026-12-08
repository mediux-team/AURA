package database

import (
	"aura/logging"
	"context"
)

func (s *SQliteDB) GetAllUniqueCreators(ctx context.Context) (creators []string, logErr logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting All Unique Creators from Saved Sets", logging.LevelTrace)
	defer logAction.Complete()

	creators = []string{}

	// Make the query to get unique creators
	query := `
	SELECT DISTINCT creator
	FROM PosterSets;
	`
	rows, err := s.conn.QueryContext(ctx, query)
	if err != nil {
		logAction.SetError("Failed to query unique creators", "", map[string]any{"error": err.Error(), "query": query})
		return creators, *logAction.Error
	}
	defer rows.Close()

	// Iterate through the rows and collect unique creators
	for rows.Next() {
		var creator string
		if err := rows.Scan(&creator); err != nil {
			logAction.SetError("Failed to scan unique creator row", "", map[string]any{"error": err.Error()})
			return creators, *logAction.Error
		}
		creators = append(creators, creator)
	}
	if err := rows.Err(); err != nil {
		logAction.SetError("Failed while iterating over unique creator rows", "", map[string]any{"error": err.Error()})
		return creators, *logAction.Error
	}

	logAction.SetOutcomef("%d creators", len(creators))
	return creators, logErr
}
