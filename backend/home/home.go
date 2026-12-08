package home

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	autodownload "aura/download/auto"
	"aura/jobs"
	"aura/library"
	"aura/logging"
	"aura/models"
	"context"
	"strings"
	"time"
)

// How many downloads Recent Activity shows
const activityLimit = 12

// Home is everything the Home page shows
type Home struct {
	Stats         Stats        `json:"stats"`
	AutoDownload  AutoDownload `json:"auto_download"`
	Activity      []Activity   `json:"activity"`
	RecentlyAdded []RecentItem `json:"recently_added"`
}

// Stats is the numbers at the top of the Home page
type Stats struct {
	Items            int `json:"items"`           // Movies and shows on the main media server
	ItemsWithSets    int `json:"items_with_sets"` // Movies and shows with at least one saved set
	SavedSets        int `json:"saved_sets"`
	SavedCollections int `json:"saved_collections"`
}

// AutoDownload is how the last Auto Download check went, and what it downloaded
type AutoDownload struct {
	Enabled      bool                       `json:"enabled"`
	Running      bool                       `json:"running"`
	NextRun      string                     `json:"next_run,omitempty"`
	Error        string                     `json:"error,omitempty"`      // Why the last run failed
	LastCheck    *autodownload.CheckSummary `json:"last_check,omitempty"` // Nil until it first runs
	Items        []AutoDownloadItem         `json:"items"`                // The last check's items that weren't skipped, errors first
	Since        time.Time                  `json:"since"`                // The downloads are from since, the last check or the last day
	Sets         int                        `json:"sets"`
	Images       int                        `json:"images"`
	ImagesFailed int                        `json:"images_failed"`
}

// AutoDownloadItem is an item the last check queued images for, or had a problem with
type AutoDownloadItem struct {
	autodownload.CheckedItem
	Item *library.Item `json:"item,omitempty"` // The item on the main media server, when it's found
}

// Activity is one set downloaded, updated or applied again for an item
type Activity struct {
	Item         *library.Item          `json:"item,omitempty"`       // The item on the main media server, when it's found
	Collection   *models.CollectionItem `json:"collection,omitempty"` // The collection, for a collection's own images
	Title        string                 `json:"title"`
	Type         string                 `json:"type"`
	LibraryTitle string                 `json:"library_title"`
	SetID        string                 `json:"set_id"`
	SetTitle     string                 `json:"set_title"`
	SetType      string                 `json:"set_type"`
	SetCreator   string                 `json:"set_creator"`
	Source       string                 `json:"source"`
	Kind         string                 `json:"kind"`
	Images       int                    `json:"images"`
	ImagesFailed int                    `json:"images_failed"`
	CreatedAt    time.Time              `json:"created_at"`
}

// Get works out the Home page
func Get(ctx context.Context) (home Home, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting the Home Page", logging.LevelDebug)
	defer logAction.Complete()

	now := time.Now()
	home.Stats = libraryStats()

	collections, Err := database.ListSavedCollections(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return home, Err
	}
	home.Stats.SavedCollections = countCollections(collections)

	if home.AutoDownload, Err = autoDownload(ctx, now); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return home, Err
	}

	if home.Activity, Err = activity(ctx); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return home, Err
	}

	home.RecentlyAdded = recentlyAdded()
	logAction.SetOutcomef("%d recently added items", len(home.RecentlyAdded))
	return home, logging.LogErrorInfo{}
}

// GetNewSets is the sets made or updated on MediUX lately, for items on the main media server or every item with query.All.
// It's apart from the rest of the Home page as it waits on MediUX.
// With refresh, MediUX's feed is read now instead of using the kept copy.
func GetNewSets(ctx context.Context, refresh bool, query NewSetsQuery) NewSets {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting New Sets for the Home Page", logging.LevelDebug)
	defer logAction.Complete()
	if refresh {
		// The kept copy stays when MediUX can't be read
		if _, _, _, errMessage := readFeed(ctx, time.Now()); errMessage != "" {
			logAction.AppendWarning("refresh", errMessage)
		}
	}
	sets := newSets(ctx, time.Now(), query)
	logAction.SetOutcomef("%d of %d sets in %d days", len(sets.Sets), sets.Total, sets.Days)
	return sets
}

// libraryStats counts the movies and shows, once per item and edition in each library, like the Media Items page
func libraryStats() (stats Stats) {
	seen := map[string]bool{}
	cache.LibraryStore.ForEachMediaItem(func(section models.LibrarySectionBase, item *models.MediaItem) {
		if item.Type != "movie" && item.Type != "show" {
			return
		}
		if item.TMDB_ID != "" {
			key := section.Title + "|" + item.TMDB_ID + "|" + item.Edition
			if seen[key] {
				return
			}
			seen[key] = true
		}
		stats.Items++
		if len(item.DBSavedSets) > 0 {
			stats.ItemsWithSets++
			stats.SavedSets += len(item.DBSavedSets)
		}
	})
	return stats
}

// countCollections is how many collections have saved images, like the Saved Collections tab
func countCollections(saved []database.SavedCollection) int {
	seen := map[string]bool{}
	for _, c := range saved {
		key := c.LibraryTitle + "|" + c.CollectionTitle
		if c.CollectionTMDB_ID != "" {
			key = c.LibraryTitle + "|tmdb:" + c.CollectionTMDB_ID
		}
		seen[key] = true
	}
	return len(seen)
}

// autoDownload is the Auto Download job, its last check, and what it downloaded since
func autoDownload(ctx context.Context, now time.Time) (summary AutoDownload, Err logging.LogErrorInfo) {
	for _, job := range jobs.GetListOfJobs() {
		if job.ID != string(jobs.JobKeyAutoDownload) {
			continue
		}
		summary.Enabled, summary.Running, summary.NextRun = job.Enabled, job.Running, job.NextRun
		if job.LastRun != nil {
			summary.Error = job.LastRun.Error
		}
	}

	summary.LastCheck = autodownload.LastCheck(ctx)
	summary.Since = now.Add(-24 * time.Hour)
	summary.Items = []AutoDownloadItem{}
	if summary.LastCheck != nil {
		summary.Since = summary.LastCheck.StartedAt
		for _, checked := range summary.LastCheck.Items {
			entry := AutoDownloadItem{CheckedItem: checked}
			if item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(checked.LibraryTitle, checked.TMDB_ID, checked.Edition); found {
				libraryItem := library.ItemOf(item)
				entry.Item = &libraryItem
			}
			summary.Items = append(summary.Items, entry)
		}
		// The items are sent once, with their media server items
		summary.LastCheck.Items = nil
	}
	summary.Sets, summary.Images, summary.ImagesFailed, Err = database.GetSourceDownloadTotals(ctx, models.SourceAutoDownload, summary.Since)
	return summary, Err
}

// activity is the newest downloads, with their items
func activity(ctx context.Context) ([]Activity, logging.LogErrorInfo) {
	events, Err := database.GetRecentDownloadEvents(ctx, activityLimit)
	if Err.Message != "" {
		return nil, Err
	}
	entries := make([]Activity, 0, len(events))
	for _, event := range events {
		entry := Activity{
			Title: event.MediaItemTitle, Type: event.MediaItemType, LibraryTitle: event.LibraryTitle,
			SetID: event.SetID, SetTitle: event.SetTitle, SetType: event.SetType, SetCreator: event.SetCreator,
			Source: models.DownloadSource(event.Source), Kind: event.Kind,
			Images: event.ImagesSucceeded, ImagesFailed: event.ImagesFailed, CreatedAt: event.CreatedAt,
		}
		if event.MediaItemType == "collection" {
			if collection, found := cache.CollectionsStore.FindLibraryCollection(event.LibraryTitle, "", event.TMDB_ID, event.MediaItemTitle); found {
				entry.Collection = &collection
			}
		} else if item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(event.LibraryTitle, event.TMDB_ID, event.Edition); found {
			libraryItem := library.ItemOf(item)
			entry.Item = &libraryItem
		}
		entries = append(entries, entry)
	}
	return entries, logging.LogErrorInfo{}
}

// favoriteRank is where a creator is in the favorite creators, from 1, or 0 when they aren't one
func favoriteRank(creator string) int {
	for i, favorite := range config.Current.UserPreferences.FavoriteCreators {
		if strings.EqualFold(favorite, creator) {
			return i + 1
		}
	}
	return 0
}

// hasSavedSet is whether the set is one of the item's saved sets
func hasSavedSet(saved []models.DBSavedSet, setID string) bool {
	for _, set := range saved {
		if set.ID == setID {
			return true
		}
	}
	return false
}
