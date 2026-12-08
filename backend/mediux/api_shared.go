package mediux

import (
	"aura/logging"
	"context"
	"maps"
	"net/http"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// How long a path MediUX doesn't have isn't asked for again. Set in tests.
var missDuration = time.Hour

// inFlight shares one request between every caller asking for the same path at the same time
var inFlight singleflight.Group

type fetchResult struct {
	body   []byte
	status int
	source string // Where the body came from, like "fetched"
	Err    logging.LogErrorInfo
}

// shareRequest runs fetch once for every caller asking for the same path at once, and gives each the result.
// A caller that stops waiting doesn't stop the request for the others.
func shareRequest(ctx context.Context, apiPath, version string, fetch func(ctx context.Context) fetchResult) fetchResult {
	results := inFlight.DoChan(APIURL+apiPath+"|"+version, func() (any, error) {
		return fetch(context.WithoutCancel(ctx)), nil
	})
	select {
	case shared := <-results:
		if shared.Shared {
			logging.Event(ctx, logging.LevelTrace, "Shared the request with others asking for it at the same time", nil)
		}
		return shared.Val.(fetchResult)
	case <-ctx.Done():
		return fetchResult{Err: logging.LogErrorInfo{Message: "Stopped waiting for MediUX"}}
	}
}

// runKey is the context key of the paths asked for during a run
type runKey struct{}

type runPaths struct {
	sync.Mutex
	asked map[string]bool
}

// OncePerRun makes requests under ctx ask MediUX for each path once, later ones use the response it sent.
// For background jobs, so a set shared by many items is read once.
func OncePerRun(ctx context.Context) context.Context {
	if _, ok := ctx.Value(runKey{}).(*runPaths); ok {
		return ctx
	}
	return context.WithValue(ctx, runKey{}, &runPaths{asked: map[string]bool{}})
}

// SameRun gives ctx the run of parent, for work a run starts with its own context
func SameRun(parent, ctx context.Context) context.Context {
	if run, ok := parent.Value(runKey{}).(*runPaths); ok {
		return context.WithValue(ctx, runKey{}, run)
	}
	return ctx
}

// askedThisRun is whether MediUX was already asked for the path during ctx's run
func askedThisRun(ctx context.Context, apiPath string) bool {
	run, ok := ctx.Value(runKey{}).(*runPaths)
	if !ok {
		return false
	}
	run.Lock()
	defer run.Unlock()
	return run.asked[APIURL+apiPath]
}

// markAskedThisRun notes MediUX was asked for the path during ctx's run
func markAskedThisRun(ctx context.Context, apiPath string) {
	run, ok := ctx.Value(runKey{}).(*runPaths)
	if !ok {
		return
	}
	run.Lock()
	defer run.Unlock()
	run.asked[APIURL+apiPath] = true
}

type miss struct {
	Err   logging.LogErrorInfo
	until time.Time
}

// misses is the paths MediUX doesn't have, by URL
var misses = struct {
	sync.Mutex
	paths map[string]miss
}{paths: map[string]miss{}}

// isMiss is whether a status means MediUX doesn't have the path, a bad username is a 400
func isMiss(status int) bool {
	return status == http.StatusBadRequest || status == http.StatusNotFound || status == http.StatusGone
}

// rememberMiss keeps a path MediUX doesn't have, so it isn't asked for again for a while
func rememberMiss(apiPath string, status int, Err logging.LogErrorInfo) {
	misses.Lock()
	defer misses.Unlock()
	Err.Detail = maps.Clone(Err.Detail)
	misses.paths[APIURL+apiPath] = miss{Err: Err, until: time.Now().Add(missDuration)}
}

// knownMiss is the error for a path MediUX didn't have a little while ago
func knownMiss(apiPath string) (status int, Err logging.LogErrorInfo, found bool) {
	misses.Lock()
	defer misses.Unlock()
	kept, ok := misses.paths[APIURL+apiPath]
	if !ok {
		return 0, logging.LogErrorInfo{}, false
	}
	if time.Now().After(kept.until) {
		delete(misses.paths, APIURL+apiPath)
		return 0, logging.LogErrorInfo{}, false
	}
	Err = kept.Err
	Err.Detail = maps.Clone(kept.Err.Detail)
	status, _ = Err.Detail["status_code"].(int)
	return status, Err, true
}

// forgetMisses forgets the paths MediUX didn't have
func forgetMisses() {
	misses.Lock()
	defer misses.Unlock()
	misses.paths = map[string]miss{}
}
