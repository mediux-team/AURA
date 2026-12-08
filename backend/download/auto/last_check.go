package autodownload

import (
	"aura/database"
	"aura/logging"
	"aura/models"
	"context"
	"encoding/json"
	"sort"
	"sync"
	"time"
)

// The most items a check keeps, the rest are only counted
const checkedItemsLimit = 200

// CheckSummary is how the last Auto Download check went, with each item that wasn't skipped
type CheckSummary struct {
	StartedAt  time.Time     `json:"started_at"`
	FinishedAt time.Time     `json:"finished_at"`
	Checked    int           `json:"checked"`  // Saved items checked
	Queued     int           `json:"queued"`   // Items with images added to the Download Queue
	Skipped    int           `json:"skipped"`  // Items with nothing to download
	Warnings   int           `json:"warnings"` // Items that had a problem, but still queued images
	Errors     int           `json:"errors"`   // Items that couldn't be checked
	Items      []CheckedItem `json:"items"`    // The items that weren't skipped, errors first
}

// CheckedItem is one saved item the check queued images for, or had a problem with
type CheckedItem struct {
	Title        string                  `json:"title"`
	Year         int                     `json:"year"`
	Type         string                  `json:"type"`
	LibraryTitle string                  `json:"library_title"`
	TMDB_ID      string                  `json:"tmdb_id"`
	RatingKey    string                  `json:"rating_key"`
	Edition      string                  `json:"edition,omitempty"`
	Result       string                  `json:"result"` // success, warning or error
	Message      string                  `json:"message"`
	Sets         []AutoDownloadSetResult `json:"sets"`
}

// checkedItem is the item and how its check went
func checkedItem(item models.MediaItem, result AutoDownloadResult) CheckedItem {
	return CheckedItem{
		Title: item.Title, Year: item.Year, Type: item.Type, LibraryTitle: item.LibraryTitle,
		TMDB_ID: item.TMDB_ID, RatingKey: item.RatingKey, Edition: item.Edition,
		Result: result.OverallResult, Message: result.OverallMessage, Sets: result.Sets,
	}
}

// resultOrder puts errors first, then warnings, then the rest
var resultOrder = map[string]int{"error": 0, "warning": 1, "success": 2}

var lastCheck struct {
	sync.Mutex
	summary *CheckSummary
	loaded  bool // Read from the database
}

// recordCheck keeps how the Auto Download check went, in memory and in the database
func recordCheck(ctx context.Context, startedAt time.Time, counts map[string]int, items []CheckedItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if resultOrder[items[i].Result] != resultOrder[items[j].Result] {
			return resultOrder[items[i].Result] < resultOrder[items[j].Result]
		}
		return items[i].Title < items[j].Title
	})
	if len(items) > checkedItemsLimit {
		items = items[:checkedItemsLimit]
	}
	summary := CheckSummary{
		StartedAt:  startedAt,
		FinishedAt: time.Now(),
		Queued:     counts["success"],
		Skipped:    counts["skipped"],
		Warnings:   counts["warning"],
		Errors:     counts["error"],
		Items:      items,
	}
	for _, count := range counts {
		summary.Checked += count
	}

	lastCheck.Lock()
	lastCheck.summary, lastCheck.loaded = &summary, true
	lastCheck.Unlock()

	data, err := json.Marshal(summary)
	if err != nil {
		logging.Event(ctx, logging.LevelError, "Failed to save the Auto Download check", map[string]any{"error": err.Error()})
		return
	}
	if Err := database.SaveAutoDownloadCheck(ctx, string(data)); Err.Message != "" {
		logging.Event(ctx, logging.LevelError, "Failed to save the Auto Download check", map[string]any{"error": Err.Message})
	}
}

// LastCheck is how the last Auto Download check went, nil before it ever runs
func LastCheck(ctx context.Context) *CheckSummary {
	lastCheck.Lock()
	defer lastCheck.Unlock()
	if !lastCheck.loaded {
		data, Err := database.GetAutoDownloadCheck(ctx)
		if Err.Message != "" {
			return nil
		}
		lastCheck.loaded = true
		if data != "" {
			var summary CheckSummary
			if err := json.Unmarshal([]byte(data), &summary); err == nil {
				lastCheck.summary = &summary
			}
		}
	}
	if lastCheck.summary == nil {
		return nil
	}
	summary := *lastCheck.summary
	return &summary
}
