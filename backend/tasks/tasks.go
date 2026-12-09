// Package tasks keeps track of the work aura runs in the background for the app, like changing the main media server
// or a bulk action on the saved sets. Its progress is sent to the app over its events stream, so the work doesn't depend
// on a request staying open, and the app can tell you when it's done wherever you are.
package tasks

import (
	"aura/logging"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"runtime/debug"
	"slices"
	"sync"
	"time"
)

// The kinds of tasks
const (
	KindMainMediaServerSwitch = "main_media_server_switch"
	KindMediaServerSync       = "media_server_sync"
	KindSavedSetsBulk         = "saved_sets_bulk"
	KindSavedCollectionsBulk  = "saved_collections_bulk"
	KindRefreshMetadata       = "refresh_metadata"
	KindSiloPluginRefresh     = "silo_plugin_refresh"
	KindRetryAllFailed        = "retry_all_failed"
	KindCollectionSuggestions = "collection_suggestions"
	KindCreateCollections     = "create_collections"
)

// maxTaskErrors is how many errors a task keeps, the rest are in the log
const maxTaskErrors = 20

// finishedTaskAge is how long a finished task is kept, so the app can get its result
const finishedTaskAge = 30 * time.Minute

// progressInterval is the least time between progress updates of a task, so a fast task doesn't flood the stream
const progressInterval = 250 * time.Millisecond

// Task is a piece of work aura runs in the background
type Task struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`                // What the task does, like saved_sets_bulk
	Title      string     `json:"title"`               // What the task is doing, for the app's notifications
	Running    bool       `json:"running"`             //
	Step       string     `json:"step,omitempty"`      // The step the task is on, if it has steps
	Current    string     `json:"current,omitempty"`   // The item being worked on
	Done       int        `json:"done"`                // Items done
	Total      int        `json:"total"`               // Items to do
	Failed     int        `json:"failed"`              // Items that couldn't be done
	Errors     []string   `json:"errors"`              // The first few errors
	Error      string     `json:"error,omitempty"`     // Why the task stopped before the end
	Cancelled  bool       `json:"cancelled,omitempty"` // Stopped because it was cancelled
	Result     any        `json:"result,omitempty"`    // What the task did, once it has finished
	StartedAt  time.Time  `json:"started_at"`          //
	FinishedAt *time.Time `json:"finished_at,omitempty"`

	cancelRequested bool
}

// Event is a change to a task, or the tasks when the app's events stream connects
type Event struct {
	Type  string `json:"type"`            // snapshot or task
	Tasks []Task `json:"tasks,omitempty"` // The running and recently finished tasks, for the snapshot
	Task  *Task  `json:"task,omitempty"`  // The task that changed
}

func (t *Task) copy() Task {
	c := *t
	c.Errors = slices.Clone(t.Errors)
	return c
}

var (
	mu          sync.Mutex
	tasks       = map[string]*Task{}
	subscribers = map[chan Task]struct{}{}
	lastSent    = map[string]time.Time{} // When each running task's progress was last sent
	cancels     = map[string]context.CancelFunc{}
)

// Handle updates a running task
type Handle struct {
	id  string
	ctx context.Context
}

// ID is the task's ID
func (h *Handle) ID() string { return h.id }

// Context is done when the task is cancelled
func (h *Handle) Context() context.Context { return h.ctx }

// Start starts tracking a task and runs it in the background. run is given the task to update.
// A panic in run ends the task with an error, so aura keeps running.
func Start(kind, title string, total int, run func(task *Handle)) Task {
	task := &Task{ID: newID(), Kind: kind, Title: title, Running: true, Total: total, Errors: []string{}, StartedAt: time.Now()}
	ctx, cancel := context.WithCancel(context.Background())

	mu.Lock()
	removeOldTasks()
	tasks[task.ID] = task
	cancels[task.ID] = cancel
	started := task.copy()
	publishLocked(started)
	mu.Unlock()

	handle := &Handle{id: task.ID, ctx: ctx}
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logging.WritePanic("Task: "+title, r, debug.Stack())
				handle.Fail(fmt.Errorf("unexpected error: %v", r))
			}
		}()
		run(handle)
		// A task that didn't say how it ended has finished
		handle.Finish(nil)
	}()
	return started
}

// Update changes the task. Progress is sent at most every progressInterval, the rest straight away.
func (h *Handle) Update(update func(task *Task)) {
	mu.Lock()
	defer mu.Unlock()
	task, ok := tasks[h.id]
	if !ok || !task.Running {
		return
	}
	before := task.copy()
	update(task)
	onlyProgress := before.Step == task.Step && before.Total == task.Total && before.Failed == task.Failed && before.Error == task.Error
	if onlyProgress && time.Since(lastSent[h.id]) < progressInterval {
		return
	}
	publishLocked(task.copy())
}

// Progress sets how many items are done, and the item being worked on
func (h *Handle) Progress(done int, current string) {
	h.Update(func(task *Task) { task.Done, task.Current = done, current })
}

// Step sets the step the task is on
func (h *Handle) Step(step string, done, total int) {
	h.Update(func(task *Task) { task.Step, task.Done, task.Total = step, done, total })
}

// AddError counts an item that couldn't be done, and keeps the first few errors
func (h *Handle) AddError(message string) {
	h.Update(func(task *Task) {
		task.Failed++
		if len(task.Errors) < maxTaskErrors {
			task.Errors = append(task.Errors, message)
		}
	})
}

// Finish ends the task with its result
func (h *Handle) Finish(result any) {
	h.end(func(task *Task) { task.Result = result })
}

// Fail ends the task with the reason it stopped
func (h *Handle) Fail(err error) {
	h.end(func(task *Task) { task.Error = err.Error() })
}

func (h *Handle) end(update func(task *Task)) {
	mu.Lock()
	defer mu.Unlock()
	task, ok := tasks[h.id]
	if !ok || !task.Running {
		return
	}
	update(task)
	// A cancelled task's error is from being cancelled
	if task.cancelRequested {
		task.Cancelled, task.Error = true, ""
	}
	now := time.Now()
	task.Running, task.Current, task.FinishedAt = false, "", &now
	delete(lastSent, h.id)
	if cancel, ok := cancels[h.id]; ok {
		cancel()
		delete(cancels, h.id)
	}
	publishLocked(task.copy())
}

// Cancel asks a running task to stop. The task stops when it next checks its Context.
func Cancel(id string) bool {
	mu.Lock()
	defer mu.Unlock()
	task, ok := tasks[id]
	cancel, found := cancels[id]
	if !ok || !task.Running || !found {
		return false
	}
	task.cancelRequested = true
	cancel()
	return true
}

// Get returns a task
func Get(id string) (Task, bool) {
	mu.Lock()
	defer mu.Unlock()
	task, ok := tasks[id]
	if !ok {
		return Task{}, false
	}
	return task.copy(), true
}

// List returns the running tasks and the ones that finished recently, oldest first
func List() []Task {
	mu.Lock()
	defer mu.Unlock()
	removeOldTasks()
	list := make([]Task, 0, len(tasks))
	for _, task := range tasks {
		list = append(list, task.copy())
	}
	slices.SortFunc(list, func(a, b Task) int { return a.StartedAt.Compare(b.StartedAt) })
	return list
}

// Running returns the running task of a kind
func Running(kind string) (Task, bool) {
	mu.Lock()
	defer mu.Unlock()
	for _, task := range tasks {
		if task.Kind == kind && task.Running {
			return task.copy(), true
		}
	}
	return Task{}, false
}

// Subscribe returns a channel that gets each change to a task. Slow subscribers miss changes rather than blocking the tasks.
func Subscribe() chan Task {
	ch := make(chan Task, 128)
	mu.Lock()
	subscribers[ch] = struct{}{}
	mu.Unlock()
	return ch
}

// Unsubscribe stops sending changes to the channel
func Unsubscribe(ch chan Task) {
	mu.Lock()
	defer mu.Unlock()
	if _, ok := subscribers[ch]; ok {
		delete(subscribers, ch)
		close(ch)
	}
}

func publishLocked(task Task) {
	if task.Running {
		lastSent[task.ID] = time.Now()
	}
	for ch := range subscribers {
		select {
		case ch <- task:
		default:
		}
	}
}

// removeOldTasks forgets the tasks that finished a while ago
func removeOldTasks() {
	for id, task := range tasks {
		if !task.Running && task.FinishedAt != nil && time.Since(*task.FinishedAt) > finishedTaskAge {
			delete(tasks, id)
		}
	}
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
