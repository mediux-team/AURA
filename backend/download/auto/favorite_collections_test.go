package autodownload

import (
	"aura/models"
	"testing"
	"time"
)

func TestPickCollectionImages(t *testing.T) {
	day := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	set := func(id, creator string, downloads int, created time.Time, types ...string) models.SetRef {
		s := models.SetRef{PosterSet: models.PosterSet{BaseSetInfo: models.BaseSetInfo{ID: id, Creator: creator, DownloadCount: downloads, DateCreated: created}}}
		for _, imageType := range types {
			s.Images = append(s.Images, models.ImageFile{ID: id + imageType, Type: imageType})
		}
		return s
	}
	sets := []models.SetRef{
		set("1", "second", 500, day, "collection_poster", "collection_backdrop"),
		set("2", "First", 10, day, "collection_poster"),
		set("3", "first", 90, day.Add(-time.Hour), "collection_poster"),
		set("4", "first", 90, day, "collection_poster"),
		set("5", "stranger", 900, day, "collection_poster", "collection_backdrop"),
		set("6", "second", 900, day, "collection_poster"),
	}
	// The best favorite's most downloaded, newest set has the poster, the next favorite's set with both fills in the backdrop
	picks := pickCollectionImages(sets, models.FavoriteOrder{Main: []string{"first", "second"}}, []string{"collection_poster", "collection_backdrop"})
	if len(picks) != 2 || picks[0].Set.ID != "4" || len(picks[0].Images) != 1 ||
		picks[1].Set.ID != "1" || len(picks[1].Images) != 1 || picks[1].Images[0].Type != "collection_backdrop" {
		t.Errorf("picks = %+v", picks)
	}

	// A creator's set with both beats their more downloaded set with one
	picks = pickCollectionImages(sets, models.FavoriteOrder{Main: []string{"second"}}, []string{"collection_poster", "collection_backdrop"})
	if len(picks) != 1 || picks[0].Set.ID != "1" || len(picks[0].Images) != 2 {
		t.Errorf("one set with both: picks = %+v", picks)
	}

	// Only the types in the Download Defaults
	picks = pickCollectionImages(sets, models.FavoriteOrder{Main: []string{"second"}}, []string{"collection_backdrop"})
	if len(picks) != 1 || picks[0].Set.ID != "1" || len(picks[0].Images) != 1 || picks[0].Images[0].Type != "collection_backdrop" {
		t.Errorf("backdrop only: picks = %+v", picks)
	}
}
