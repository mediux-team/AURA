package mediaserver

import (
	"aura/config"
	"aura/logging"
	"aura/tasks"
	"context"
	"errors"
	"fmt"
)

// The steps of a main media server switch
const (
	SwitchStepLoadingLibraries = "loading_libraries" // Loading the new main media server's libraries
	SwitchStepGettingItems     = "getting_items"     // Getting the full details of each saved item
	SwitchStepMovingItems      = "moving_items"      // Moving the saved items in the database
	SwitchStepReloading        = "reloading"         // Loading the libraries into aura again
)

// Replaced in tests
var switchMainMediaServer = SwitchMainMediaServer

// StartMainMediaServerSwitch makes another media server the main one, as a background task.
// It runs in the background, so it finishes even when the browser or a proxy stops waiting. The task's result is the
// plan of what happened to the saved items. onSuccess runs once the main media server has changed.
func StartMainMediaServerSwitch(serverID string, onSuccess func()) (tasks.Task, error) {
	if task, running := tasks.Running(tasks.KindMainMediaServerSwitch); running {
		return task, fmt.Errorf("the main media server is already changing, %s", task.Title)
	}
	if name, running := MediaServerSyncRunning(); running {
		return tasks.Task{}, fmt.Errorf("saved sets are being applied to %s, wait for it to finish or stop it", name)
	}
	server, err := switchableMediaServer(serverID)
	if err != nil {
		return tasks.Task{}, err
	}

	return tasks.Start(tasks.KindMainMediaServerSwitch, fmt.Sprintf("Make %s the main media server", server.Name), 0, func(task *tasks.Handle) {
		task.Step(SwitchStepLoadingLibraries, 0, 0)
		plan, err := runMainMediaServerSwitch(serverID, task)
		if err != nil {
			task.Fail(err)
			return
		}
		task.Finish(plan)
		if onSuccess != nil {
			onSuccess()
		}
	}), nil
}

// MainMediaServerSwitchRunning returns what the running switch is doing, if a switch is running
func MainMediaServerSwitchRunning() (title string, running bool) {
	task, running := tasks.Running(tasks.KindMainMediaServerSwitch)
	return task.Title, running
}

// switchableMediaServer returns the media server, if it can become the main one
func switchableMediaServer(serverID string) (config.Config_MediaServer, error) {
	current := config.Current.Clone()
	if _, err := config.SwitchMainMediaServer(&current, serverID); err != nil {
		return config.Config_MediaServer{}, err
	}
	for _, server := range current.MediaServers {
		if server.ID == serverID {
			return server, nil
		}
	}
	return config.Config_MediaServer{}, errors.New("the media server was not found")
}

func runMainMediaServerSwitch(serverID string, task *tasks.Handle) (SwitchMainPlan, error) {
	// Not the request's context, so the switch keeps going when the browser or a proxy stops waiting
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Switch Main Media Server")
	logAction := ld.AddAction("Switch Main Media Server", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()

	plan, Err := switchMainMediaServer(ctx, serverID, func(step string, done, total int) { task.Step(step, done, total) })
	if Err.Message != "" {
		logAction.SetError("Could not change the main media server", Err.Message, nil)
		if Err.Help != "" {
			return plan, fmt.Errorf("%s. %s", Err.Message, Err.Help)
		}
		return plan, errors.New(Err.Message)
	}
	logAction.Complete()
	return plan, nil
}
