package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"
)

// The followed and hidden creators are kept for a few minutes
const followHideMaxAge = 5 * time.Minute

// The most relationships MediUX sends in a page
const relationshipsPerPage = 100

type apiRelationship struct {
	Kind   string `json:"kind"` // follow or hide
	Target struct {
		ID       string    `json:"id"`
		Username string    `json:"username"`
		Avatar   *apiImage `json:"avatar"`
	} `json:"target"`
}

var (
	followHideMu       sync.Mutex
	followHideCreators []models.MediuxCreatorInfo
	followHideFetched  time.Time
	fetchFollowingHide = fetchFollowedAndHiddenCreators
)

// GetFollowedAndHiddenCreators returns the creators you follow and hide on MediUX, none when aura isn't signed in
func GetFollowedAndHiddenCreators(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
	followHideMu.Lock()
	defer followHideMu.Unlock()

	if !followHideFetched.IsZero() && time.Since(followHideFetched) < followHideMaxAge {
		return slices.Clone(followHideCreators), logging.LogErrorInfo{}
	}

	creators, Err := fetchFollowingHide(ctx)
	if Err.Message != "" {
		return creators, Err
	}
	followHideCreators, followHideFetched = creators, time.Now()
	return slices.Clone(creators), logging.LogErrorInfo{}
}

// clearFollowedAndHidden gets the creators again next time, after signing in or out
func clearFollowedAndHidden() {
	followHideMu.Lock()
	defer followHideMu.Unlock()
	followHideCreators, followHideFetched = nil, time.Time{}
}

func fetchFollowedAndHiddenCreators(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Fetching Followed and Hidden Creators", logging.LevelDebug)
	defer logAction.Complete()

	creators := []models.MediuxCreatorInfo{}
	after := ""
	for {
		query := url.Values{"limit": {strconv.Itoa(relationshipsPerPage)}}
		if after != "" {
			query.Set("after", after)
		}
		var page []apiRelationship
		var meta struct {
			NextCursor *string `json:"nextCursor"`
		}
		signedIn, Err := getAccountAPI(ctx, "/relationships?"+query.Encode(), &page, &meta)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return creators, *logAction.Error
		}
		if !signedIn {
			logAction.AppendResult("skipped", "aura isn't signed in to MediUX")
			return creators, logging.LogErrorInfo{}
		}
		for _, relationship := range page {
			creator := models.MediuxCreatorInfo{
				ID:       relationship.Target.ID,
				Username: relationship.Target.Username,
				Follow:   relationship.Kind == "follow",
				Hide:     relationship.Kind == "hide",
			}
			if relationship.Target.Avatar != nil {
				creator.Avatar = relationship.Target.Avatar.ID
			}
			creators = append(creators, creator)
		}
		if meta.NextCursor == nil || *meta.NextCursor == "" || len(page) == 0 {
			break
		}
		after = *meta.NextCursor
	}
	logAction.AppendResult("creators", len(creators))
	return creators, logging.LogErrorInfo{}
}
