package mediux

import (
	"aura/logging"
	"context"
	"strconv"
	"sync"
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

// The feed's newest day, each day is under it by date
const feedPath = "/feeds/media-sets"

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
// The newest page is read first, then the days before it back to since, all at once.
// truncated is true when a day had more Sets than its page lists.
func GetChangedSets(ctx context.Context, since time.Time) (sets []ChangedSet, truncated bool, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting Changed Sets from MediUX", logging.LevelDebug)
	defer logAction.Complete()

	sets = []ChangedSet{}
	sinceDay := since.UTC().Format(time.DateOnly)
	var newest []apiFeedSet
	var meta apiFeedMeta
	if _, Err := getAPI(ctx, feedPath, &newest, &meta); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return sets, truncated, *logAction.Error
	}
	truncated = meta.Truncated
	pages := [][]apiFeedSet{newest}

	// The days before the newest one, back to the day with since
	days := []string{}
	if newestDay, parseErr := time.Parse(time.DateOnly, meta.Date); parseErr == nil && meta.Previous != nil {
		for day := newestDay.AddDate(0, 0, -1); day.Format(time.DateOnly) >= sinceDay; day = day.AddDate(0, 0, -1) {
			days = append(days, day.Format(time.DateOnly))
		}
	}
	dayPages := make([][]apiFeedSet, len(days))
	dayMetas := make([]apiFeedMeta, len(days))
	dayErrs := make([]logging.LogErrorInfo, len(days))
	var wait sync.WaitGroup
	for i, day := range days {
		wait.Go(func() {
			_, dayErrs[i] = getAPI(ctx, feedPath+"/"+day, &dayPages[i], &dayMetas[i])
		})
	}
	wait.Wait()
	for i := range days {
		// A day the feed doesn't have, like one past the 14 it keeps, has no sets
		if IsNotFound(dayErrs[i]) {
			continue
		}
		if dayErrs[i].Message != "" {
			logAction.SetErrorFromInfo(dayErrs[i])
			return sets, truncated, *logAction.Error
		}
		truncated = truncated || dayMetas[i].Truncated
		pages = append(pages, dayPages[i])
	}

	for _, page := range pages {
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
	}

	logAction.AppendResult("changed_sets", len(sets))
	return sets, truncated, logging.LogErrorInfo{}
}
