package downloadqueue

import (
	"aura/database"
	"cmp"
	"slices"
	"sync"
	"time"
)

// QueueEvent is broadcast to all subscribed SSE clients whenever the
// download queue changes.
type QueueEvent struct {
	Type     string                     `json:"type"` // "snapshot" | "job_added" | "job_started" | "job_progress" | "job_finished" | "job_removed" | "queue_cleared" | "queue_reordered"
	Job      *database.DownloadQueueJob `json:"-"`
	EventJob *QueueEventJob             `json:"job,omitempty"`     // The job, without its item
	JobIDs   []int64                    `json:"job_ids,omitempty"` // The jobs in the queue, for the snapshot
	Progress *QueueProgress             `json:"progress,omitempty"`
}

// QueueEventJob is a job sent with an event. Its item isn't sent, the Download Queue page gets it with the page.
type QueueEventJob struct {
	ID             int64      `json:"id"`
	TMDB_ID        string     `json:"tmdb_id"`
	LibraryTitle   string     `json:"library_title"`
	Edition        string     `json:"edition"`
	MediaItemTitle string     `json:"media_item_title"`
	Source         string     `json:"source"`
	Status         string     `json:"status"`
	ResultMessage  string     `json:"result_message"`
	ResultErrors   []string   `json:"result_errors"`
	ResultWarnings []string   `json:"result_warnings"`
	CreatedAt      time.Time  `json:"created_at"`
	StartedAt      *time.Time `json:"started_at,omitempty"`
	FinishedAt     *time.Time `json:"finished_at,omitempty"`
}

// eventJob is the job to send with an event
func eventJob(job *database.DownloadQueueJob) *QueueEventJob {
	if job == nil {
		return nil
	}
	return &QueueEventJob{
		ID: job.ID, TMDB_ID: job.TMDB_ID, LibraryTitle: job.LibraryTitle, Edition: job.Edition, MediaItemTitle: job.MediaItemTitle,
		Source: job.Payload.Source, Status: job.Status, ResultMessage: job.ResultMessage, ResultErrors: job.ResultErrors,
		ResultWarnings: job.ResultWarnings, CreatedAt: job.CreatedAt, StartedAt: job.StartedAt, FinishedAt: job.FinishedAt,
	}
}

// QueueProgress is how far a running job is
type QueueProgress struct {
	JobID          int64           `json:"job_id"`
	MediaItemTitle string          `json:"media_item_title"`
	Active         []ProgressImage `json:"active"`            // Images being downloaded
	Done           int             `json:"done"`              // Images of the job already downloaded
	Failed         int             `json:"failed"`            // Images of the job that couldn't be downloaded
	Total          int             `json:"total"`             // Images the job downloads
	Images         []ProgressImage `json:"images,omitempty"`  // Every image of the job, sent when it starts and to new subscribers
	Changed        *ProgressImage  `json:"changed,omitempty"` // The image this update is for
}

// Where an image of a job is
const (
	ImageWaiting     = "waiting"
	ImageDownloading = "downloading"
	ImageDone        = "done"
	ImageFailed      = "failed"
)

// ProgressImage is an image of a job
type ProgressImage struct {
	ID            string `json:"id"`
	ImageType     string `json:"image_type"`
	SeasonNumber  *int   `json:"season_number,omitempty"`
	EpisodeNumber *int   `json:"episode_number,omitempty"`
	Status        string `json:"status,omitempty"`
}

type broadcaster struct {
	mu   sync.Mutex
	subs map[chan QueueEvent]struct{}

	// The latest progress of each running job, sent to new subscribers after the snapshot
	progress map[int64]QueueProgress
}

var QueueBroadcaster = &broadcaster{subs: map[chan QueueEvent]struct{}{}}

// Subscribe registers a new listener. The returned channel is buffered;
// slow consumers have events dropped rather than blocking publishers.
func (b *broadcaster) Subscribe() chan QueueEvent {
	ch := make(chan QueueEvent, 64)
	b.mu.Lock()
	b.subs[ch] = struct{}{}
	b.mu.Unlock()
	return ch
}

func (b *broadcaster) Unsubscribe(ch chan QueueEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.subs[ch]; ok {
		delete(b.subs, ch)
		close(ch)
	}
}

func (b *broadcaster) Publish(evt QueueEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	evt.EventJob = eventJob(evt.Job)
	switch evt.Type {
	case "job_progress":
		if b.progress == nil {
			b.progress = map[int64]QueueProgress{}
		}
		latest := *evt.Progress
		// An update has only the image that changed, so the rest of the list is kept for new subscribers
		if latest.Images == nil {
			latest.Images = slices.Clone(b.progress[latest.JobID].Images)
			if changed := latest.Changed; changed != nil {
				if i := slices.IndexFunc(latest.Images, func(image ProgressImage) bool {
					return image.ID == changed.ID && image.ImageType == changed.ImageType
				}); i >= 0 {
					latest.Images[i] = *changed
				}
			}
		}
		latest.Changed = nil
		b.progress[latest.JobID] = latest
	case "job_started", "job_finished", "job_removed":
		if evt.Job != nil {
			delete(b.progress, evt.Job.ID)
		}
	case "queue_cleared":
		b.progress = nil
	}
	for ch := range b.subs {
		select {
		case ch <- evt:
		default:
			// Slow subscriber: drop the event, the client will get true
			// state from the next mutation or a fresh snapshot on reconnect.
		}
	}
}

// AllProgress returns the progress of each running job, by job ID
func (b *broadcaster) AllProgress() []QueueProgress {
	b.mu.Lock()
	defer b.mu.Unlock()
	all := make([]QueueProgress, 0, len(b.progress))
	for _, progress := range b.progress {
		all = append(all, progress)
	}
	slices.SortFunc(all, func(a, b QueueProgress) int { return cmp.Compare(a.JobID, b.JobID) })
	return all
}
