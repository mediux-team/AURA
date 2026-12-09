package savedsets

import (
	"aura/database"
	"aura/logging"
	"aura/tasks"
	"context"
	"errors"
	"testing"
	"time"
)

func TestCollectionsBulk(t *testing.T) {
	previous := struct {
		recheck, redownload, upgrade func(context.Context, database.SavedCollectionKey) (int, error)
		auto                         func(context.Context, string, string, string, bool) logging.LogErrorInfo
	}{recheckCollection, redownloadCollection, upgradeCollection, setCollectionAuto}
	t.Cleanup(func() {
		recheckCollection, redownloadCollection, upgradeCollection, setCollectionAuto = previous.recheck, previous.redownload, previous.upgrade, previous.auto
	})
	upgradeCollection = func(_ context.Context, c database.SavedCollectionKey) (int, error) {
		if c.CollectionTitle == "Alien Collection" {
			return 0, errors.New("the collection isn't on your media server")
		}
		return 2, nil
	}
	autoDownload := map[string]bool{}
	setCollectionAuto = func(_ context.Context, _, _, title string, on bool) logging.LogErrorInfo {
		autoDownload[title] = on
		return logging.LogErrorInfo{}
	}

	if _, err := StartCollectionsBulk("delete", []database.SavedCollectionKey{{CollectionTitle: "Dune Collection"}}); err == nil {
		t.Error("delete: no error, it has its own route")
	}
	if _, err := StartCollectionsBulk(CollectionUpgrade, nil); err == nil {
		t.Error("no collections: no error")
	}

	collections := []database.SavedCollectionKey{{LibraryTitle: "Movies", CollectionTitle: "Dune Collection"}, {LibraryTitle: "Movies", CollectionTitle: "Alien Collection"}}
	task, err := StartCollectionsBulk(CollectionUpgrade, collections)
	if err != nil {
		t.Fatal(err)
	}
	done := waitForTask(t, task.ID)
	result, _ := done.Result.(CollectionsBulkResult)
	if result.Done != 1 || result.Queued != 2 || len(done.Errors) != 1 {
		t.Errorf("upgrade: result %+v, errors %v", result, done.Errors)
	}

	task, _ = StartCollectionsBulk(CollectionAutoDownloadOff, collections)
	waitForTask(t, task.ID)
	if on, found := autoDownload["Alien Collection"]; !found || on {
		t.Errorf("auto download = %v, want off for both", autoDownload)
	}
}

// waitForTask is the task once it finishes
func waitForTask(t *testing.T, id string) tasks.Task {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if task, _ := tasks.Get(id); !task.Running {
			return task
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the task didn't finish")
	return tasks.Task{}
}
