// Package sandbox is a test sandbox for dev builds. It changes an item's saved data as if something changed
// since the last download, makes image downloads fail, and slows them down.
package sandbox

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
	"slices"
	"sync"
	"time"
)

// Enabled reports whether the sandbox is on, which is only in dev builds
func Enabled() bool {
	return config.AppBuildNumber == "dev"
}

// FailureRule makes an item's image downloads fail
type FailureRule struct {
	TMDB_ID      string   `json:"tmdb_id"`
	LibraryTitle string   `json:"library_title"`
	Edition      string   `json:"edition"`
	Title        string   `json:"title"`
	Types        []string `json:"types"`     // The image types that fail, every type when empty
	Remaining    int      `json:"remaining"` // How many more downloads fail, until it's cleared when 0. A download is one set's images for the item.
	Reason       string   `json:"reason"`
}

// State is how the sandbox is set up
type State struct {
	Enabled      bool          `json:"enabled"`
	DelaySeconds float64       `json:"delay_seconds"` // The wait before each image downloads
	Failures     []FailureRule `json:"failures"`
}

var (
	mu    sync.Mutex
	state = State{Failures: []FailureRule{}}
)

// GetState is how the sandbox is set up now
func GetState() State {
	mu.Lock()
	defer mu.Unlock()
	current := state
	current.Enabled = Enabled()
	current.Failures = slices.Clone(state.Failures)
	return current
}

// SetDelay sets the wait before each image downloads, 0 for none
func SetDelay(seconds float64) {
	mu.Lock()
	defer mu.Unlock()
	state.DelaySeconds = max(0, seconds)
}

// AddFailure makes an item's image downloads fail
func AddFailure(rule FailureRule) {
	mu.Lock()
	defer mu.Unlock()
	if rule.Reason == "" {
		rule.Reason = "Sandbox: this download was made to fail"
	}
	state.Failures = append(state.Failures, rule)
}

// ClearFailures stops making downloads fail
func ClearFailures() {
	mu.Lock()
	defer mu.Unlock()
	state.Failures = []FailureRule{}
}

// BeforeApplyImage waits and fails an image download as the sandbox is set up. It's set as mediaserver.BeforeApplyImage in dev builds.
func BeforeApplyImage(ctx context.Context, item models.MediaItem, image models.ImageFile) logging.LogErrorInfo {
	mu.Lock()
	delay := time.Duration(state.DelaySeconds * float64(time.Second))
	mu.Unlock()
	if delay > 0 {
		select {
		case <-time.After(delay):
		case <-ctx.Done():
		}
	}

	// A set's download already picked its failures
	if rules, ok := ctx.Value(downloadRulesKey{}).([]FailureRule); ok {
		return failImage(rules, image)
	}

	// An image downloaded on its own is a download
	mu.Lock()
	defer mu.Unlock()
	for i, rule := range state.Failures {
		if rule.matches(item, image) {
			useDownload(i)
			return failImage([]FailureRule{rule}, image)
		}
	}
	return logging.LogErrorInfo{}
}

type downloadRulesKey struct{}

// BeforeApplyImages counts a set's download against each rule it matches, and returns the context its images fail with.
// It's set as mediaserver.BeforeApplyImages in dev builds.
func BeforeApplyImages(ctx context.Context, item models.MediaItem, images []models.ImageFile) context.Context {
	mu.Lock()
	defer mu.Unlock()
	rules := []FailureRule{}
	for i := len(state.Failures) - 1; i >= 0; i-- {
		rule := state.Failures[i]
		if slices.ContainsFunc(images, func(image models.ImageFile) bool { return rule.matches(item, image) }) {
			rules = append([]FailureRule{rule}, rules...)
			useDownload(i)
		}
	}
	return context.WithValue(ctx, downloadRulesKey{}, rules)
}

// useDownload counts a download against a rule, and removes it once it's used up
func useDownload(i int) {
	if state.Failures[i].Remaining <= 0 {
		return
	}
	state.Failures[i].Remaining--
	if state.Failures[i].Remaining == 0 {
		state.Failures = slices.Delete(state.Failures, i, i+1)
	}
}

// failImage fails the image with the first rule for its type
func failImage(rules []FailureRule, image models.ImageFile) logging.LogErrorInfo {
	for _, rule := range rules {
		if len(rule.Types) == 0 || slices.Contains(rule.Types, imageTypeName(image)) {
			return logging.LogErrorInfo{Message: rule.Reason, Help: "This failure is from the test sandbox", Detail: map[string]any{"image_id": image.ID, "image_type": image.Type}}
		}
	}
	return logging.LogErrorInfo{}
}

// matches is whether the rule fails this image of the item
func (rule FailureRule) matches(item models.MediaItem, image models.ImageFile) bool {
	if rule.TMDB_ID != item.TMDB_ID || rule.LibraryTitle != item.LibraryTitle || rule.Edition != item.Edition {
		return false
	}
	return len(rule.Types) == 0 || slices.Contains(rule.Types, imageTypeName(image))
}

// imageTypeName is the image's type, with the special season poster on its own like the selected types
func imageTypeName(image models.ImageFile) string {
	if image.Type == "season_poster" && image.SeasonNumber != nil && *image.SeasonNumber == 0 {
		return "special_season_poster"
	}
	return image.Type
}
