package database

import (
	"testing"
)

// A job whose payload has a raw control character, like a damaged row
const damagedPayload = "{\"media_item\":{\"tmdb_id\":\"1\",\"title\":\"Bad\x11 Movie\"}}"

func TestDamagedDownloadQueueJob(t *testing.T) {
	db := openTestMediaDB(t)
	exec(t, db.conn, `INSERT INTO DownloadQueueJobs (id, tmdb_id, library_title, edition, media_item_title, payload, status, created_at) VALUES
		(1, '1', 'Movies', 'Extended', 'Damaged Movie', ?, 'pending', '2026-01-01 00:00:00'),
		(2, '2', 'Movies', '', 'Good Movie', '{"media_item":{"tmdb_id":"2","title":"Good Movie"}}', 'pending', '2026-01-01 00:00:01')`, damagedPayload)

	// The queue page and the full list still load, with the damaged job's own title
	for _, search := range []string{"", "Movie"} {
		page, Err := db.GetDownloadQueuePage(testContext(), "", search, -1, 0)
		if Err.Message != "" {
			t.Fatalf("GetDownloadQueuePage(%q): %s", search, Err.Message)
		}
		if len(page.Jobs) != 2 {
			t.Fatalf("search %q listed %d jobs, want 2", search, len(page.Jobs))
		}
		damaged := page.Jobs[0].Payload.MediaItem
		if damaged.Title != "Damaged Movie" || damaged.LibraryTitle != "Movies" || damaged.Edition != "Extended" || damaged.TMDB_ID != "1" {
			t.Errorf("damaged job item = %+v, want the job's own title, library and edition", damaged)
		}
	}
	all, Err := db.GetAllDownloadQueueJobs(testContext())
	if Err.Message != "" || len(all) != 2 {
		t.Fatalf("GetAllDownloadQueueJobs = %d jobs, %q, want 2 and no error", len(all), Err.Message)
	}

	// Claiming removes the damaged job and gets the next one
	job, found, Err := db.ClaimNextDownloadQueueJob(testContext(), "worker")
	if Err.Message != "" || !found || job.ID != 2 || job.Payload.MediaItem.Title != "Good Movie" {
		t.Fatalf("claimed job %d (found %v, %q), want job 2", job.ID, found, Err.Message)
	}
	if n := count(t, db.conn, "SELECT COUNT(*) FROM DownloadQueueJobs WHERE id = 1"); n != 0 {
		t.Error("the damaged job should be removed")
	}

	// With only damaged jobs waiting, nothing is claimed
	exec(t, db.conn, `INSERT INTO DownloadQueueJobs (id, tmdb_id, library_title, media_item_title, payload, status) VALUES (3, '3', 'Movies', 'Also Damaged', ?, 'pending')`, damagedPayload)
	if _, found, Err := db.ClaimNextDownloadQueueJob(testContext(), "worker"); Err.Message != "" || found {
		t.Errorf("claimed a job from only damaged ones (found %v, %q)", found, Err.Message)
	}
	if n := count(t, db.conn, "SELECT COUNT(*) FROM DownloadQueueJobs WHERE id = 3"); n != 0 {
		t.Error("the other damaged job should be removed")
	}
}
