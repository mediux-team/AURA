package mediux

import (
	"aura/logging"
	"context"
	"strconv"
	"time"
)

// ChangedSet is a Show, Movie or Collection Set that changed on MediUX
type ChangedSet struct {
	ID            string
	Type          string
	Title         string
	Creator       string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DownloadCount int
	ItemTMDB_ID   string // The TMDB ID of the movie, show or collection the set is for
	ItemTitle     string
	ItemYear      int
}

type apiFeedSet struct {
	apiSetSummary
	Kind   string `json:"kind"`
	Entity struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Year  int    `json:"year"`
	} `json:"entity"`
}

type apiFeedMeta struct {
	Date      string  `json:"date"`
	Truncated bool    `json:"truncated"`
	Previous  *string `json:"previous"`
}

// GetChangedSets gets the Sets changed since a time from MediUX's feed, newest first.
// The feed has one page for each UTC day, and keeps 14 days.
// truncated is true when a day had more Sets than its page lists.
func GetChangedSets(ctx context.Context, since time.Time) (sets []ChangedSet, truncated bool, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting Changed Sets from MediUX", logging.LevelDebug)
	defer logAction.Complete()

	sets = []ChangedSet{}
	sinceDay := since.UTC().Format(time.DateOnly)
	path := "/feeds/media-sets"
	for path != "" {
		var page []apiFeedSet
		var meta apiFeedMeta
		if _, Err := getAPI(ctx, path, &page, &meta); Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return sets, truncated, *logAction.Error
		}
		truncated = truncated || meta.Truncated

		for _, set := range page {
			if set.UpdatedAt.Before(since) {
				continue
			}
			setType, ok := setTypeOfKind[set.Kind]
			if !ok {
				continue
			}
			changed := ChangedSet{
				ID:            strconv.Itoa(set.ID),
				Type:          setType,
				Title:         set.Title,
				Creator:       set.Creator.Username,
				CreatedAt:     set.CreatedAt,
				UpdatedAt:     set.UpdatedAt,
				DownloadCount: set.DownloadCount,
				ItemTitle:     set.Entity.Title,
				ItemYear:      set.Entity.Year,
			}
			if set.Entity.ID != 0 {
				changed.ItemTMDB_ID = strconv.Itoa(set.Entity.ID)
			}
			sets = append(sets, changed)
		}

		// Days before the one with since don't have anything newer
		path = ""
		if meta.Previous != nil && meta.Date > sinceDay {
			path = *meta.Previous
		}
	}

	logAction.AppendResult("changed_sets", len(sets))
	return sets, truncated, logging.LogErrorInfo{}
}
