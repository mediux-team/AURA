package jobs

import (
	"aura/logging"
	"context"
	"testing"
	"time"

	"github.com/robfig/cron/v3"
)

func TestCronRecoversAPanic(t *testing.T) {
	// The same chain the scheduler uses, a panicking job is logged and doesn't stop aura
	job := cron.NewChain(cron.Recover(cronLogger{})).Then(cron.FuncJob(func() { panic("test panic") }))
	job.Run()
}

func TestJobsStartLate(t *testing.T) {
	hourly, _ := cron.ParseStandard("0 * * * *")
	late := lateSchedule{Schedule: hourly, late: 7 * time.Minute}
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 7, hour, minute, 0, 0, time.Local) }
	if next := late.Next(at(10, 5)); !next.Equal(at(10, 7)) {
		t.Errorf("next after 10:05 = %s, want 10:07", next.Format(time.Kitchen))
	}
	if next := late.Next(at(10, 7)); !next.Equal(at(11, 7)) {
		t.Errorf("next after 10:07 = %s, want 11:07", next.Format(time.Kitchen))
	}
}

func TestStartLateIsTheSameForAnInstall(t *testing.T) {
	previous := getAuthTokenSecret
	t.Cleanup(func() { getAuthTokenSecret = previous })
	lateFor := func(secret string) time.Duration {
		getAuthTokenSecret = func(context.Context) (string, logging.LogErrorInfo) { return secret, logging.LogErrorInfo{} }
		return startLateFor()
	}
	if lateFor("one") != lateFor("one") {
		t.Error("the same install should start its jobs equally late")
	}
	for _, secret := range []string{"one", "two", "three"} {
		if late := lateFor(secret); late < 0 || late >= maxStartLate {
			t.Errorf("late = %s, want under %s", late, maxStartLate)
		}
	}
}
