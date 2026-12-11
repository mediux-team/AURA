package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCheckDatabase(t *testing.T) {
	db := openTestMediaDB(t)

	check, Err := db.CheckDatabase(testContext())
	if Err.Message != "" {
		t.Fatalf("CheckDatabase: %s", Err.Message)
	}
	if len(check.Problems) != 0 || len(check.DamagedJSON) != 0 {
		t.Fatalf("a new database has problems %v and damaged JSON %+v", check.Problems, check.DamagedJSON)
	}

	// Rows with JSON that doesn't read are named
	exec(t, db.conn, `INSERT INTO DownloadQueueJobs (id, tmdb_id, library_title, media_item_title, payload) VALUES
		(7, '1', 'Movies', 'Damaged', ?), (8, '2', 'Movies', 'Fine', '{}')`, damagedPayload)
	exec(t, db.conn, `INSERT INTO WatchedItems (tmdb_id, library_title, known_sets, created_at) VALUES ('5', 'Shows', '["1",', CURRENT_TIMESTAMP)`)
	check, Err = db.CheckDatabase(testContext())
	if Err.Message != "" {
		t.Fatalf("CheckDatabase: %s", Err.Message)
	}
	found := map[string][]string{}
	for _, damaged := range check.DamagedJSON {
		found[damaged.Table+"."+damaged.Column] = damaged.Rows
	}
	if len(found) != 2 || len(found["DownloadQueueJobs.payload"]) != 1 || found["DownloadQueueJobs.payload"][0] != "7" ||
		len(found["WatchedItems.known_sets"]) != 1 || found["WatchedItems.known_sets"][0] != "5 Shows" {
		t.Errorf("damaged JSON = %+v, want job 7's payload and the watched item 5 Shows", check.DamagedJSON)
	}
	if len(check.Problems) != 0 {
		t.Errorf("damaged JSON isn't damage to the file, got problems %v", check.Problems)
	}
}

func TestCheckDatabaseDamagedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "damaged.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, conn, `CREATE TABLE Items (id INTEGER PRIMARY KEY, name TEXT); CREATE INDEX idx_items_name ON Items(name)`)
	for i := range 2000 {
		exec(t, conn, `INSERT INTO Items (name) VALUES (?)`, "item name "+string(rune('a'+i%26)))
	}
	var pageSize, pages int
	conn.QueryRow("PRAGMA page_size").Scan(&pageSize)
	conn.QueryRow("PRAGMA page_count").Scan(&pages)
	conn.Close()

	// Zero most of the last page, an index page, after its header
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	last := (pages - 1) * pageSize
	for i := last + 100; i < last+pageSize; i++ {
		data[i] = 0
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}

	conn, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	check, Err := (&SQliteDB{conn: conn}).CheckDatabase(testContext())
	if Err.Message != "" {
		t.Fatalf("CheckDatabase: %s", Err.Message)
	}
	if len(check.Problems) == 0 {
		t.Error("a damaged page wasn't found")
	}
	if len(check.Problems) > checkListLimit {
		t.Errorf("listed %d problems, want at most %d", len(check.Problems), checkListLimit)
	}
	t.Logf("problems: %v", check.Problems)
}

func TestRebuildDamagedIndex(t *testing.T) {
	path := filepath.Join(t.TempDir(), "damaged-index.db")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	exec(t, conn, `CREATE TABLE Jobs (id INTEGER PRIMARY KEY, status TEXT, created_at TEXT); CREATE INDEX idx_jobs_status ON Jobs(created_at)`)
	for i := range 50 {
		exec(t, conn, `INSERT INTO Jobs (status, created_at) VALUES (?, ?)`, "queued", fmt.Sprintf("2026-12-10 10:%02d:00", i))
	}
	// The index's entries were made for created_at, the schema now says it's on status, so no row is found in it
	exec(t, conn, `PRAGMA writable_schema = ON`)
	exec(t, conn, `UPDATE sqlite_schema SET sql = 'CREATE INDEX idx_jobs_status ON Jobs(status, created_at)' WHERE name = 'idx_jobs_status'`)
	exec(t, conn, `PRAGMA writable_schema = OFF`)
	conn.Close()

	conn, err = sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	db := &SQliteDB{conn: conn}
	check, Err := db.CheckDatabase(testContext())
	if Err.Message != "" {
		t.Fatalf("CheckDatabase: %s", Err.Message)
	}
	indexes, onlyIndexes := DamagedIndexes(check.Problems)
	if !onlyIndexes || len(indexes) != 1 || indexes[0] != "idx_jobs_status" {
		t.Fatalf("damaged indexes = %v %v, problems %v", indexes, onlyIndexes, check.Problems)
	}

	if Err := db.RebuildIndexes(testContext(), indexes); Err.Message != "" {
		t.Fatalf("RebuildIndexes: %s", Err.Message)
	}
	check, Err = db.CheckDatabase(testContext())
	if Err.Message != "" || len(check.Problems) != 0 {
		t.Fatalf("after the rebuild, problems %v %s", check.Problems, Err.Message)
	}
	var count int
	conn.QueryRow(`SELECT COUNT(*) FROM Jobs INDEXED BY idx_jobs_status WHERE status = 'queued'`).Scan(&count)
	if count != 50 {
		t.Errorf("found %d rows by the rebuilt index, want 50", count)
	}
}

func TestDamagedIndexes(t *testing.T) {
	indexes, onlyIndexes := DamagedIndexes([]string{
		"wrong # of entries in index idx_downloadqueuejobs_status",
		"row 1 missing from index idx_downloadqueuejobs_status",
		"row 2 missing from index idx_mediaitems_title",
		"non-unique entry in index sqlite_autoindex_Items_1",
	})
	if !onlyIndexes || len(indexes) != 3 || indexes[0] != "idx_downloadqueuejobs_status" || indexes[1] != "idx_mediaitems_title" {
		t.Errorf("damaged indexes = %v %v", indexes, onlyIndexes)
	}
	// Damage to a page isn't fixed by rebuilding indexes
	if _, onlyIndexes := DamagedIndexes([]string{"row 1 missing from index idx_a", "*** in database main ***\nPage 7: btreeInitPage() returns error code 11"}); onlyIndexes {
		t.Error("page damage was taken as only damaged indexes")
	}
	if _, onlyIndexes := DamagedIndexes(nil); onlyIndexes {
		t.Error("no problems were taken as damaged indexes")
	}
}
