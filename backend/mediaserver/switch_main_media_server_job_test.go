package mediaserver

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"aura/tasks"
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// setupSwitchTest has Plex as the main media server and Silo to switch to, with the switch itself replaced
func setupSwitchTest(t *testing.T, run func(ctx context.Context, serverID string, progress func(step string, done, total int)) (SwitchMainPlan, logging.LogErrorInfo)) {
	t.Helper()
	previousConfig, previousSwitch := config.Current, switchMainMediaServer
	t.Cleanup(func() { config.Current, switchMainMediaServer = previousConfig, previousSwitch })
	cfg := config.DefaultConfig()
	cfg.MediaServers = []config.Config_MediaServer{
		{ID: "plex", Name: "Plex", Enabled: true, Type: "Plex"},
		{ID: "silo", Name: "Silo", Enabled: true, Type: "Silo"},
	}
	cfg.MainMediaServer = "plex"
	cfg.LoadMainMediaServer()
	config.Current = cfg
	switchMainMediaServer = run
}

// waitForTask waits for the task to finish
func waitForTask(t *testing.T, id string) tasks.Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if task, ok := tasks.Get(id); ok && !task.Running {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the task didn't finish")
	return tasks.Task{}
}

func TestMainMediaServerSwitchRunsInTheBackground(t *testing.T) {
	release := make(chan struct{})
	var ctxErr error
	setupSwitchTest(t, func(ctx context.Context, serverID string, progress func(step string, done, total int)) (SwitchMainPlan, logging.LogErrorInfo) {
		progress(SwitchStepGettingItems, 1, 3)
		<-release
		ctxErr = ctx.Err()
		return SwitchMainPlan{MediaServerName: "Silo", Moved: 3}, logging.LogErrorInfo{}
	})

	succeeded := make(chan struct{})
	started, err := StartMainMediaServerSwitch("silo", func() { close(succeeded) })
	if err != nil || !started.Running || started.Kind != tasks.KindMainMediaServerSwitch || !strings.Contains(started.Title, "Silo") {
		t.Fatalf("start = %+v, %v", started, err)
	}

	// The switch keeps going after the request that started it has finished, and a second one can't start
	if _, err := StartMainMediaServerSwitch("silo", nil); err == nil || !strings.Contains(err.Error(), "already changing") {
		t.Errorf("second start error = %v", err)
	}
	if _, running := MainMediaServerSwitchRunning(); !running {
		t.Error("the switch should be running")
	}
	if _, err := StartMediaServerSync("plex"); err == nil || !strings.Contains(err.Error(), "is changing") {
		t.Errorf("a sync during the switch should be refused, error = %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if task, _ := tasks.Get(started.ID); task.Step == SwitchStepGettingItems && task.Done == 1 && task.Total == 3 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the progress wasn't updated")
		}
		time.Sleep(10 * time.Millisecond)
	}

	close(release)
	final := waitForTask(t, started.ID)
	plan, ok := final.Result.(SwitchMainPlan)
	if final.Error != "" || !ok || plan.Moved != 3 || final.FinishedAt == nil {
		t.Errorf("finished = %+v", final)
	}
	if ctxErr != nil {
		t.Errorf("the switch's context was cancelled: %v", ctxErr)
	}
	select {
	case <-succeeded:
	case <-time.After(5 * time.Second):
		t.Error("onSuccess wasn't called")
	}
}

func TestMainMediaServerSwitchFailure(t *testing.T) {
	setupSwitchTest(t, func(ctx context.Context, serverID string, progress func(step string, done, total int)) (SwitchMainPlan, logging.LogErrorInfo) {
		return SwitchMainPlan{}, logging.LogErrorInfo{Message: "Could not connect to Silo", Help: "Check that the media server is running"}
	})
	called := false
	started, err := StartMainMediaServerSwitch("silo", func() { called = true })
	if err != nil {
		t.Fatal(err)
	}
	final := waitForTask(t, started.ID)
	if final.Error != "Could not connect to Silo. Check that the media server is running" || final.Result != nil {
		t.Errorf("finished = %+v", final)
	}
	if called {
		t.Error("onSuccess shouldn't run when the switch fails")
	}

	// The main media server and media servers that don't exist can't be switched to
	for _, id := range []string{"plex", "missing"} {
		if _, err := StartMainMediaServerSwitch(id, nil); err == nil {
			t.Errorf("switching to %q should fail", id)
		}
	}
}

// lookupClient is a media server that answers item lookups with lookup
type lookupClient struct {
	MediaServerInterface
	lookup func(item *models.MediaItem) (bool, logging.LogErrorInfo)
}

func (c lookupClient) GetMediaItemDetails(ctx context.Context, item *models.MediaItem) (bool, logging.LogErrorInfo) {
	return c.lookup(item)
}

func switchItems(n int) []SwitchMainItem {
	items := make([]SwitchMainItem, n)
	for i := range items {
		id := strconv.Itoa(i)
		items[i] = SwitchMainItem{Title: "Movie " + id, TMDB_ID: id, LibraryTitle: "Movies", NewLibraryTitle: "Films", Found: i%10 != 9,
			newItem: models.MediaItem{TMDB_ID: id, RatingKey: "silo-" + id}}
	}
	return items
}

func TestGetSwitchItemDetailsLooksUpSeveralAtOnce(t *testing.T) {
	var mu sync.Mutex
	running, most := 0, 0
	client := lookupClient{lookup: func(item *models.MediaItem) (bool, logging.LogErrorInfo) {
		mu.Lock()
		running++
		most = max(most, running)
		mu.Unlock()
		time.Sleep(5 * time.Millisecond)
		item.Title = "Details " + item.TMDB_ID
		mu.Lock()
		running--
		mu.Unlock()
		return true, logging.LogErrorInfo{}
	}}

	items := switchItems(100)
	var lastDone int
	moves, _, Err := getSwitchItemDetails(context.Background(), client, items, func(step string, done, total int) {
		if done < lastDone || total != 100 {
			t.Errorf("progress went from %d to %d of %d", lastDone, done, total)
		}
		lastDone = done
	})
	if Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if most < 2 || most > switchItemLookups {
		t.Errorf("%d lookups ran at once, want between 2 and %d", most, switchItemLookups)
	}
	if lastDone != 100 || len(moves) != 100 {
		t.Fatalf("done = %d, moves = %d", lastDone, len(moves))
	}
	// Each move is for its own item, in order, and items not on the new server aren't looked up
	for i, move := range moves {
		id := strconv.Itoa(i)
		if move.TMDB_ID != id || move.NewItem.LibraryTitle != "Films" || move.Found != items[i].Found {
			t.Errorf("move %d = %+v", i, move)
		}
		if items[i].Found && move.NewItem.Title != "Details "+id {
			t.Errorf("move %d wasn't looked up: %+v", i, move.NewItem)
		}
		if !items[i].Found && move.NewItem.Title != "" {
			t.Errorf("move %d isn't on the new server, but was looked up", i)
		}
	}
}

func TestGetSwitchItemDetailsStopsAtTheFirstFailure(t *testing.T) {
	var mu sync.Mutex
	looked := 0
	client := lookupClient{lookup: func(item *models.MediaItem) (bool, logging.LogErrorInfo) {
		mu.Lock()
		looked++
		mu.Unlock()
		if item.TMDB_ID == "5" {
			return false, logging.LogErrorInfo{Message: "Silo is down"}
		}
		time.Sleep(5 * time.Millisecond)
		return true, logging.LogErrorInfo{}
	}}

	moves, failed, Err := getSwitchItemDetails(context.Background(), client, switchItems(500), func(string, int, int) {})
	if Err.Message != "Silo is down" || failed.TMDB_ID != "5" || moves != nil {
		t.Errorf("error = %q, failed = %q, moves = %d", Err.Message, failed.TMDB_ID, len(moves))
	}
	if looked >= 450 {
		t.Errorf("%d items were looked up after the failure, it should stop", looked)
	}
}
