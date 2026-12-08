package jobs

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
)

// JobKey is a stable identifier for a background job
type JobKey string

const (
	JobKeyAutoDownload                    JobKey = "auto_download"
	JobKeyRefreshMediaItemsAndCollections JobKey = "refresh_media_items_and_collections"
	JobKeyCheckForMediaItemChanges        JobKey = "check_for_media_item_changes"
	JobKeyCheckForNewMediaItems           JobKey = "check_for_new_media_items"
	JobKeyHandleTempIgnoredItems          JobKey = "handle_temp_ignored_items"
	JobKeyRefreshMediuxCreators           JobKey = "refresh_mediux_creators"
	JobKeyBackupDatabase                  JobKey = "backup_database"
	JobKeyUpgradeSavedSets                JobKey = "upgrade_saved_sets"
	JobKeyCheckMediuxForUpdatedSets       JobKey = "check_mediux_for_updated_sets"
	JobKeyKeepMediuxSignedIn              JobKey = "keep_mediux_signed_in"
)

type jobDefinition struct {
	Key         JobKey
	Name        string
	Description string
	LogName     string // The name of its step in the logs
	Setting     func() config.Config_JobSetting
	Default     config.JobSettingDefault
	Schedules   []config.JobSchedule // The only schedules it can have, any cron when empty
	Available   func() bool          // Whether it's shown and runs, always when nil
	Start       func() error
	RunNow      func()
}

var jobDefinitions = []jobDefinition{
	{
		Key:         JobKeyRefreshMediaItemsAndCollections,
		Name:        "Refresh Media Items and Collections",
		LogName:     "Refresh Media Items and Collections",
		Description: "Re-scans your Media Server libraries, pulling in new and updated movies, shows, and collections to update the backend cache.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.RefreshMediaItemsAndCollections },
		Default:     config.JobDefaults.RefreshMediaItemsAndCollections,
		Start:       StartRefreshMediaItemsAndCollectionsJob,
		RunNow:      RunRefreshMediaItemsAndCollectionsJobNow,
	},
	{
		Key:         JobKeyCheckForNewMediaItems,
		Name:        "Check for New Media Items",
		LogName:     "Check for New Media Items",
		Description: "Asks your Media Server libraries for their newest movies and shows, and adds the ones aura doesn't have yet. It only looks at the newest items, so it can run often.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.CheckForNewMediaItems },
		Default:     config.JobDefaults.CheckForNewMediaItems,
		Start:       StartCheckForNewMediaItemsJob,
		RunNow:      RunCheckForNewMediaItemsJobNow,
	},
	{
		Key:         JobKeyCheckForMediaItemChanges,
		Name:        "Check for Media Item Changes",
		LogName:     "Check for Media Item Changes",
		Description: "Compare Media Items from the database with the Media Server cache to see if any items have been removed or changed. If a Media Item is no longer in the cache, it will be removed from the database unless it has Saved Sets or is Temp Ignored.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.CheckForMediaItemChanges },
		Default:     config.JobDefaults.CheckForMediaItemChanges,
		Start:       StartCheckForMediaItemChangesJob,
		RunNow:      RunCheckForMediaItemChangesJobNow,
	},
	{
		Key:         JobKeyHandleTempIgnoredItems,
		Name:        "Check Items for New Sets",
		LogName:     "Check Items for New Sets",
		Description: "Rechecks temporarily ignored media items to see if a matching set has since become available on MediUX, and notifies you about new sets for the saved items set to Notify on New Sets.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.HandleTempIgnoredItems },
		Default:     config.JobDefaults.HandleTempIgnoredItems,
		Start:       StartHandleTempIgnoredItemsJob,
		RunNow:      RunHandleTempIgnoredItemsJobNow,
	},
	{
		Key:         JobKeyRefreshMediuxCreators,
		Name:        "Refresh MediUX Creators",
		LogName:     "Refresh MediUX Creators",
		Description: "Update the list of MediUX creators in the backend cache, so that search results reflect the current set of creators on MediUX.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.RefreshMediuxCreators },
		Default:     config.JobDefaults.RefreshMediuxCreators,
		Start:       StartRefreshMediuxCreatorsJob,
		RunNow:      RunRefreshMediuxCreatorsJobNow,
	},
	{
		Key:         JobKeyKeepMediuxSignedIn,
		Name:        "Keep MediUX Signed In",
		LogName:     "Keep MediUX Signed In",
		Description: "Refreshes aura's sign in to MediUX, so it doesn't run out while aura isn't using it. It does nothing when aura isn't signed in to MediUX.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.KeepMediuxSignedIn },
		Default:     config.JobDefaults.KeepMediuxSignedIn,
		Available:   func() bool { return mediuxSignedIn() },
		Start:       StartKeepMediuxSignedInJob,
		RunNow:      RunKeepMediuxSignedInJobNow,
	},
	{
		Key:         JobKeyAutoDownload,
		Name:        "AutoDownload",
		LogName:     "AutoDownload Check",
		Description: "Automatically checks your saved sets for new or updated images and downloads them.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.AutoDownload },
		Default:     config.JobDefaults.AutoDownload,
		Start:       StartAutoDownloadJob,
		RunNow:      RunAutoDownloadJobNow,
	},
	{
		Key:         JobKeyCheckMediuxForUpdatedSets,
		Name:        "Check MediUX for Updated Sets",
		LogName:     "Check MediUX for Updated Sets",
		Description: "Reads MediUX's list of sets updated since the last check, and runs the AutoDownload check for the saved sets in it. AutoDownload still checks every saved set on its own schedule.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.CheckMediuxForUpdatedSets },
		Default:     config.JobDefaults.CheckMediuxForUpdatedSets,
		Schedules:   config.UpdatedSetsSchedules,
		Start:       StartCheckMediuxForUpdatedSetsJob,
		RunNow:      RunCheckMediuxForUpdatedSetsJobNow,
	},
	{
		Key:         JobKeyBackupDatabase,
		Name:        "Backup Database",
		LogName:     "Backup Database",
		Description: "Saves a copy of the database, with your settings and saved sets, to the backups folder next to it. The oldest copies are deleted so only the number set in Settings > Backups are kept.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.BackupDatabase },
		Default:     config.JobDefaults.BackupDatabase,
		Start:       StartBackupDatabaseJob,
		RunNow:      RunBackupDatabaseJobNow,
	},
	{
		Key:         JobKeyUpgradeSavedSets,
		Name:        "Upgrade Saved Sets",
		LogName:     "Upgrade Saved Sets",
		Description: "When Automatically Upgrade Sets is on in User Preferences, replaces saved sets with a set from a higher ranked favorite creator. Sets with Auto Upgrade off are kept.",
		Setting:     func() config.Config_JobSetting { return config.Current.Jobs.UpgradeSavedSets },
		Default:     config.JobDefaults.UpgradeSavedSets,
		Start:       StartUpgradeSavedSetsJob,
		RunNow:      RunUpgradeSavedSetsJobNow,
	},
}

func findJobDefinition(key JobKey) (jobDefinition, bool) {
	for _, def := range jobDefinitions {
		if def.Key == key {
			return def, true
		}
	}
	return jobDefinition{}, false
}

var (
	c  *cron.Cron
	mu sync.Mutex

	// jobEntryIDs holds the cron.EntryID currently backing a job, if it is enabled
	// and scheduled. A key absent from this map (or mapped to 0) means the job is
	// not currently scheduled
	jobEntryIDs   = map[JobKey]cron.EntryID{}
	manualPrevRun = map[JobKey]string{}
)

func init() {
	// A panic in a job is logged instead of stopping aura
	c = cron.New(cron.WithChain(cron.Recover(cronLogger{})))
}

// cronLogger logs the cron library's errors, like a panic in a job
type cronLogger struct{}

func (cronLogger) Info(msg string, keysAndValues ...any) {}

func (cronLogger) Error(err error, msg string, keysAndValues ...any) {
	// Jobs recover their own panics, this is one outside of their runs. cron sends the stack as "stack".
	var stack []byte
	for i := 0; i+1 < len(keysAndValues); i += 2 {
		if keysAndValues[i] == "stack" {
			stack = []byte(fmt.Sprint(keysAndValues[i+1]))
		}
	}
	logging.WritePanic("Cron Job: "+msg, err, stack)
}

func StartJobs() {
	if c != nil {
		c.Start()
	}
}

// StopJobs stops the scheduler and waits for running jobs to finish, or for ctx to end
func StopJobs(ctx context.Context) {
	if c == nil {
		return
	}
	select {
	case <-c.Stop().Done():
	case <-ctx.Done():
		logging.LOGGER.Warn().Timestamp().Msg("Stopped waiting for running cron jobs to finish")
	}
}

// StartJob (re)starts a single job by key, applying its current config
// Used both at startup and when a config update changes
func StartJob(key JobKey) error {
	def, ok := findJobDefinition(key)
	if !ok {
		return fmt.Errorf("unknown job: %s", key)
	}
	return def.Start()
}

// TriggerJob runs a job immediately, regardless of whether it is currently enabled/scheduled for automatic runs
func TriggerJob(key JobKey) error {
	def, ok := findJobDefinition(key)
	if !ok {
		return fmt.Errorf("unknown job: %s", key)
	}
	if def.Available != nil && !def.Available() {
		return fmt.Errorf("%s isn't available", def.Name)
	}
	def.RunNow()
	return nil
}

// removeScheduledJob removes a job's cron entry and clears its tracked entry ID
func removeScheduledJob(key JobKey) {
	if entryID, ok := jobEntryIDs[key]; ok && entryID != 0 {
		c.Remove(entryID)
	}
	delete(jobEntryIDs, key)
}

// addScheduledJob registers spec as the cron schedule for key
func addScheduledJob(key JobKey, spec string, job func()) error {
	schedule, err := cron.ParseStandard(spec)
	if err != nil {
		return err
	}
	if !onTimeJobs[key] {
		schedule = lateSchedule{Schedule: schedule, late: startLate()}
	}
	jobEntryIDs[key] = c.Schedule(schedule, cron.FuncJob(job))
	return nil
}

// onTimeJobs start at their time, the others start a few minutes after so every aura doesn't ask MediUX at once
var onTimeJobs = map[JobKey]bool{JobKeyBackupDatabase: true}

// The most a job starts after its time
const maxStartLate = 15 * time.Minute

// lateSchedule starts each run of a schedule a fixed time after it
type lateSchedule struct {
	cron.Schedule
	late time.Duration
}

func (s lateSchedule) Next(t time.Time) time.Time {
	return s.Schedule.Next(t.Add(-s.late)).Add(s.late)
}

// startLateFor is how late the jobs start, the same for each aura install from its own secret
func startLateFor() time.Duration {
	// Random when the database isn't open
	secret, Err := getAuthTokenSecret(context.Background())
	if Err.Message != "" || secret == "" {
		return rand.N(maxStartLate)
	}
	sum := sha256.Sum256([]byte("aura job start:" + secret))
	return time.Duration(binary.BigEndian.Uint64(sum[:8])%uint64(maxStartLate/time.Second)) * time.Second
}

// Set in tests
var (
	getAuthTokenSecret = database.GetAuthTokenSecret
	startLate          = sync.OnceValue(startLateFor)
)

// recordManualRun stamps a job as having just been run manually
func recordManualRun(key JobKey) {
	mu.Lock()
	defer mu.Unlock()
	manualPrevRun[key] = time.Now().Format(time.RFC3339)
}

// nextRunString returns the human-readable next run time for a scheduled job
func nextRunString(key JobKey) string {
	mu.Lock()
	defer mu.Unlock()
	if c == nil {
		return ""
	}
	entryID, ok := jobEntryIDs[key]
	if !ok || entryID == 0 {
		return ""
	}
	return c.Entry(entryID).Next.String()
}

type JobInfo struct {
	ID           string  `json:"id"`
	Spec         string  `json:"spec"`
	Enabled      bool    `json:"enabled"`
	NextRun      string  `json:"next_run"`
	PrevRun      string  `json:"prev_run"`
	JobName      string  `json:"job_name"`
	Description  string  `json:"description"`
	LogName      string  `json:"log_name"`                // The name of its step in the logs
	Running      bool    `json:"running"`                 // Whether it's running now
	RunningSince string  `json:"running_since,omitempty"` // When the run going now started
	LastRun      *JobRun `json:"last_run,omitempty"`      // How the last run since aura started went

	Schedules []config.JobSchedule `json:"schedules,omitempty"` // The only schedules it can have, any cron when empty
}

// GetListOfJobs returns one JobInfo per known job, including jobs that are
// currently disabled. Each job's ID is its stable JobKey, so it never collides
// with another job's ID regardless of scheduling state.
func GetListOfJobs() []JobInfo {
	mu.Lock()
	defer mu.Unlock()

	jobsList := make([]JobInfo, 0, len(jobDefinitions))
	for _, def := range jobDefinitions {
		if def.Available != nil && !def.Available() {
			continue
		}
		enabled, cron := def.Setting().Resolve(def.Default)

		info := JobInfo{
			ID:          string(def.Key),
			JobName:     def.Name,
			Description: def.Description,
			Enabled:     enabled,
			Spec:        cron,
			LogName:     def.LogName,
			Schedules:   def.Schedules,
		}
		info.Running, info.RunningSince, info.LastRun = runState(def.Key)

		if entryID, ok := jobEntryIDs[def.Key]; ok && entryID != 0 && c != nil {
			entry := c.Entry(entryID)
			if entry.ID != 0 {
				info.NextRun = entry.Next.Format(time.RFC3339)
				if manual, ok := manualPrevRun[def.Key]; ok {
					info.PrevRun = manual
				} else if !entry.Prev.IsZero() {
					info.PrevRun = entry.Prev.Format(time.RFC3339)
				}
			}
		}

		jobsList = append(jobsList, info)
	}
	return jobsList
}

// ScheduleSummary says how many jobs are scheduled, like "9 jobs scheduled, 1 off", and when each runs next
func ScheduleSummary() (outcome string, nextRuns map[string]string) {
	nextRuns = map[string]string{}
	off := 0
	for _, def := range jobDefinitions {
		if next := nextRunString(def.Key); next != "" {
			nextRuns[def.Name] = next
		} else {
			off++
		}
	}
	outcome = fmt.Sprintf("%d jobs scheduled", len(nextRuns))
	if off > 0 {
		outcome += fmt.Sprintf(", %d off", off)
	}
	return outcome, nextRuns
}
