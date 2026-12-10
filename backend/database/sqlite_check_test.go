package database

import (
	"database/sql"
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
