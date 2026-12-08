package mediux

import (
	"aura/cache"
	"aura/logging"
	"context"
	"net/url"
	"strings"
	"sync"
	"time"
)

// The avatar IDs of creators missing from MediUX's list of creators, by lowercase username
var profileAvatars = struct {
	sync.Mutex
	ids map[string]profileAvatar
}{ids: map[string]profileAvatar{}}

type profileAvatar struct {
	id     string
	readAt time.Time
}

// Profiles read at once, so a page of avatars doesn't flood MediUX
var profileReads = make(chan struct{}, 4)

// CreatorAvatarID is a creator's avatar ID, empty when they have none or aren't on MediUX.
// Creators missing from MediUX's list of creators are read from their profile, and kept for a day.
func CreatorAvatarID(ctx context.Context, username string) (string, logging.LogErrorInfo) {
	username = CurrentUsername(username)
	if creator, found := cache.MediuxCreators.GetMediuxCreatorByUsername(username); found {
		return creator.Avatar, logging.LogErrorInfo{}
	}

	// MediUX doesn't take old usernames with dots, spaces or accents
	key := strings.ToLower(username)
	if !validCreatorKey(key) {
		return "", logging.LogErrorInfo{}
	}
	profileAvatars.Lock()
	kept, found := profileAvatars.ids[key]
	profileAvatars.Unlock()
	if found && time.Since(kept.readAt) < AvatarCacheDuration {
		return kept.id, logging.LogErrorInfo{}
	}

	select {
	case profileReads <- struct{}{}:
		defer func() { <-profileReads }()
	case <-ctx.Done():
		return "", logging.LogErrorInfo{Message: "The request was cancelled while waiting to read the creator"}
	}

	var profile struct {
		Avatar *apiImage `json:"avatar"`
	}
	avatarID := ""
	status, Err := getAPI(ctx, "/users/"+url.PathEscape(key), &profile, nil)
	switch {
	case isMiss(status):
	case Err.Message != "":
		return "", Err
	case profile.Avatar != nil:
		avatarID = profile.Avatar.ID
	}

	profileAvatars.Lock()
	profileAvatars.ids[key] = profileAvatar{id: avatarID, readAt: time.Now()}
	profileAvatars.Unlock()
	return avatarID, logging.LogErrorInfo{}
}
