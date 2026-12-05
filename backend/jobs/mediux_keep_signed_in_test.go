package jobs

import (
	"aura/logging"
	"context"
	"testing"
)

func TestKeepMediuxSignedInOnlyWhileSignedIn(t *testing.T) {
	signedIn := false
	previousSignedIn, previousKeep := mediuxSignedIn, keepSignedIn
	t.Cleanup(func() {
		mediuxSignedIn, keepSignedIn = previousSignedIn, previousKeep
		mu.Lock()
		removeScheduledJob(JobKeyKeepMediuxSignedIn)
		mu.Unlock()
	})
	mediuxSignedIn = func() bool { return signedIn }

	listed := func() bool {
		for _, job := range GetListOfJobs() {
			if job.ID == string(JobKeyKeepMediuxSignedIn) {
				return true
			}
		}
		return false
	}
	scheduled := func() bool {
		mu.Lock()
		defer mu.Unlock()
		return jobEntryIDs[JobKeyKeepMediuxSignedIn] != 0
	}

	// Signed out, it's hidden, not scheduled and can't be run
	if err := StartKeepMediuxSignedInJob(); err != nil {
		t.Fatal(err)
	}
	if listed() || scheduled() {
		t.Errorf("signed out: listed %v, scheduled %v, want neither", listed(), scheduled())
	}
	if err := TriggerJob(JobKeyKeepMediuxSignedIn); err == nil {
		t.Error("running it while signed out should fail")
	}

	// Signed in, it's shown and scheduled
	signedIn = true
	if err := StartKeepMediuxSignedInJob(); err != nil {
		t.Fatal(err)
	}
	if !listed() || !scheduled() {
		t.Errorf("signed in: listed %v, scheduled %v, want both", listed(), scheduled())
	}

	// A refresh MediUX refuses fails the run
	keepSignedIn = func(context.Context) (bool, logging.LogErrorInfo) {
		return true, logging.LogErrorInfo{Message: "MediUX signed aura out"}
	}
	runKeepMediuxSignedInJobBody(context.Background())
	if _, _, last := runState(JobKeyKeepMediuxSignedIn); last == nil || last.Error != "MediUX signed aura out" {
		t.Errorf("last run = %+v", last)
	}

	// Signed out again, it's stopped
	signedIn = false
	if err := StartKeepMediuxSignedInJob(); err != nil {
		t.Fatal(err)
	}
	if listed() || scheduled() {
		t.Errorf("signed out again: listed %v, scheduled %v, want neither", listed(), scheduled())
	}
}
