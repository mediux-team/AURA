package home

import (
	"aura/cache"
	"aura/database"
	"aura/library"
	"aura/logging"
	"aura/models"
	"context"
	"time"
)

const (
	activityEvents    = 2000            // How many of the newest downloads are read, to group them
	sameDownloadGap   = 2 * time.Minute // A collection's poster and backdrop from one set this close are one download
	burstGap          = 5 * time.Minute // Downloads from one source this close are a burst
	burstMinimum      = 3               // How many downloads in a row make a burst
	groupEntriesShown = 50              // How many of a burst's downloads it lists
)

// ActivityGroup is many downloads from one source close together, like the images Collections to Create downloads
type ActivityGroup struct {
	Count   int        `json:"count"`   // Downloads in it
	Entries []Activity `json:"entries"` // The newest of them, newest first
}

// activityEntry is a row of Recent Activity, with what finds its item
type activityEntry struct {
	Activity
	tmdbID  string
	edition string
}

// activity is the newest downloads, with their items. A set's images downloaded one at a time are one row,
// and a burst from one source is one row.
func activity(ctx context.Context) ([]Activity, logging.LogErrorInfo) {
	events, Err := database.GetRecentDownloadEvents(ctx, activityEvents)
	if Err.Message != "" {
		return nil, Err
	}
	rows := groupActivity(events, activityLimit)
	for i := range rows {
		withItem(&rows[i])
	}
	result := make([]Activity, len(rows))
	for i, row := range rows {
		result[i] = row.Activity
	}
	return result, logging.LogErrorInfo{}
}

// groupActivity makes the rows of Recent Activity from the downloads, newest first
func groupActivity(events []models.DownloadEvent, limit int) []groupedEntry {
	merged := mergeSameDownloads(events)
	rows := []groupedEntry{}
	for i := 0; i < len(merged) && len(rows) < limit; {
		j := i + 1
		for j < len(merged) && merged[j].Source == merged[i].Source && merged[j-1].CreatedAt.Sub(merged[j].CreatedAt) <= burstGap {
			j++
		}
		if j-i < burstMinimum {
			rows = append(rows, groupedEntry{activityEntry: merged[i]})
			i++
			continue
		}
		rows = append(rows, burst(merged[i:j]))
		i = j
	}
	return rows
}

// groupedEntry is a row, a download or a burst of them
type groupedEntry struct {
	activityEntry
	Group *groupEntries
}

// groupEntries is a burst's downloads, before their items are found
type groupEntries struct {
	Count   int
	Entries []activityEntry
}

// mergeSameDownloads makes one row of a set's images for one item or collection downloaded one at a time
func mergeSameDownloads(events []models.DownloadEvent) []activityEntry {
	merged := []activityEntry{}
	for _, event := range events {
		entry := activityEntry{
			Activity: Activity{
				Title: event.MediaItemTitle, Type: event.MediaItemType, LibraryTitle: event.LibraryTitle,
				SetID: event.SetID, SetTitle: event.SetTitle, SetType: event.SetType, SetCreator: event.SetCreator,
				Source: models.DownloadSource(event.Source), Kind: event.Kind,
				Images: event.ImagesSucceeded, ImagesFailed: event.ImagesFailed, CreatedAt: event.CreatedAt,
			},
			tmdbID: event.TMDB_ID, edition: event.Edition,
		}
		if n := len(merged); n > 0 && sameDownload(merged[n-1], entry) {
			merged[n-1].Images += entry.Images
			merged[n-1].ImagesFailed += entry.ImagesFailed
			continue
		}
		merged = append(merged, entry)
	}
	return merged
}

// sameDownload is whether the newer row and the older one are the same set for the same item, from the same source
func sameDownload(newer, older activityEntry) bool {
	return newer.Type == older.Type && newer.LibraryTitle == older.LibraryTitle && newer.tmdbID == older.tmdbID &&
		newer.edition == older.edition && newer.Title == older.Title && newer.SetID == older.SetID &&
		newer.Source == older.Source && newer.Kind == older.Kind && newer.CreatedAt.Sub(older.CreatedAt) <= sameDownloadGap
}

// burst is one row for downloads from one source close together. Its type, library and kind are set when they're all the same.
func burst(entries []activityEntry) groupedEntry {
	first := entries[0]
	row := groupedEntry{activityEntry: activityEntry{Activity: Activity{
		Type: first.Type, LibraryTitle: first.LibraryTitle, Source: first.Source, Kind: first.Kind, CreatedAt: first.CreatedAt,
	}}}
	for _, entry := range entries {
		if entry.Type != row.Type {
			row.Type = ""
		}
		if entry.LibraryTitle != row.LibraryTitle {
			row.LibraryTitle = ""
		}
		if entry.Kind != row.Kind {
			row.Kind = "download"
		}
		row.Images += entry.Images
		row.ImagesFailed += entry.ImagesFailed
	}
	shown := entries
	if len(shown) > groupEntriesShown {
		shown = shown[:groupEntriesShown]
	}
	row.Group = &groupEntries{Count: len(entries), Entries: shown}
	return row
}

// withItem finds the row's item or collection, and each of its burst's
func withItem(row *groupedEntry) {
	if row.Group == nil {
		findItem(&row.activityEntry, row.tmdbID, row.edition)
		return
	}
	group := &ActivityGroup{Count: row.Group.Count, Entries: make([]Activity, len(row.Group.Entries))}
	for i := range row.Group.Entries {
		entry := row.Group.Entries[i]
		findItem(&entry, entry.tmdbID, entry.edition)
		group.Entries[i] = entry.Activity
	}
	row.Activity.Group = group
}

// findItem finds the download's item on the main media server, or its collection
func findItem(entry *activityEntry, tmdbID, edition string) {
	if entry.Type == "collection" {
		if collection, found := cache.CollectionsStore.FindLibraryCollection(entry.LibraryTitle, "", tmdbID, entry.Title); found {
			entry.Collection = &collection
		}
	} else if item, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBIDAndEdition(entry.LibraryTitle, tmdbID, edition); found {
		libraryItem := library.ItemOf(item)
		entry.Item = &libraryItem
	}
}
