package config

import (
	"aura/logging"
	"context"
	"testing"
)

func TestUpdatedSetsJobOnlyTakesItsSchedules(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	ctx = logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelTrace))

	for _, tc := range []struct {
		name    string
		setting Config_JobSetting
		valid   bool
	}{
		{"every 2 hours", Config_JobSetting{Cron: "0 */2 * * *"}, true},
		{"every 24 hours", Config_JobSetting{Cron: "0 0 * * *"}, true},
		{"not set", Config_JobSetting{}, true},
		{"another schedule", Config_JobSetting{Cron: "*/5 * * * *"}, false},
		{"another schedule while off", Config_JobSetting{Enabled: new(false), Cron: "*/5 * * * *"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			jobs := DefaultJobsConfig()
			jobs.CheckMediuxForUpdatedSets = tc.setting
			if got := ValidateJobs(ctx, &jobs); got != tc.valid {
				t.Errorf("ValidateJobs() = %v, want %v", got, tc.valid)
			}
		})
	}
}
