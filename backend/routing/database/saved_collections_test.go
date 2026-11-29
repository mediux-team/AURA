package routes_db

import (
	"aura/database"
	"testing"
	"time"
)

func TestGroupSavedCollections(t *testing.T) {
	day := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	groups := groupSavedCollections([]database.SavedCollection{
		{LibraryTitle: "Movies", CollectionTMDB_ID: "1", CollectionTitle: "Dune", ImageType: "collection_poster", AutoDownload: false, LastDownloaded: day},
		{LibraryTitle: "Movies", CollectionTMDB_ID: "1", CollectionTitle: "Dune", ImageType: "collection_backdrop", AutoDownload: true, LastDownloaded: day.Add(time.Hour)},
		{LibraryTitle: "4K Movies", CollectionTMDB_ID: "1", CollectionTitle: "Dune", ImageType: "collection_poster", LastDownloaded: day},
	})
	if len(groups) != 2 || len(groups[0].Images) != 2 || !groups[0].AutoDownload || !groups[0].LastDownloaded.Equal(day.Add(time.Hour)) || groups[1].LibraryTitle != "4K Movies" {
		t.Errorf("groups = %+v, want Dune in each library, the first with both images", groups)
	}
}
