package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	_ "embed"
	"slices"
	"sync"
	"time"
)

//go:embed gen_creators_follow_hide.graphql
var queryCreatorsFollowHide string

// The followed and hidden creators are kept for a few minutes
const followHideMaxAge = 5 * time.Minute

var (
	followHideMu       sync.Mutex
	followHideCreators []models.MediuxCreatorInfo
	followHideToken    string // The MediUX token the list was got with
	followHideFetched  time.Time
	fetchFollowingHide = fetchFollowedAndHiddenCreators
)

// GetFollowedAndHiddenCreators returns the creators you follow and hide on MediUX
func GetFollowedAndHiddenCreators(ctx context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
	followHideMu.Lock()
	defer followHideMu.Unlock()

	token := config.Current.Mediux.ApiToken
	if followHideToken == token && !followHideFetched.IsZero() && time.Since(followHideFetched) < followHideMaxAge {
		return slices.Clone(followHideCreators), logging.LogErrorInfo{}
	}

	creators, Err := fetchFollowingHide(ctx)
	if Err.Message != "" {
		return creators, Err
	}
	followHideCreators, followHideToken, followHideFetched = creators, token, time.Now()
	return slices.Clone(creators), logging.LogErrorInfo{}
}

func fetchFollowedAndHiddenCreators(ctx context.Context) (followHide []models.MediuxCreatorInfo, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Fetching Followed and Hidden Creators", logging.LevelDebug)
	defer logAction.Complete()

	followHide = []models.MediuxCreatorInfo{}
	Err = logging.LogErrorInfo{}

	// Send the GraphQL request
	resp, Err := makeGraphQLRequest(ctx, MediuxGraphQLQueryBody{
		Query:     queryCreatorsFollowHide,
		Variables: map[string]any{},
		QueryName: "getCreatorsFollowHide",
	})
	if Err.Message != "" {
		return followHide, Err
	}

	type MediuxCreatorAvatar struct {
		ID string `json:"id"`
	}

	type MediuxFollowHideCreatorInfo struct {
		ID       string              `json:"id"`
		Username string              `json:"username"`
		Avatar   MediuxCreatorAvatar `json:"avatar"`
	}

	type MediuxCreatorFollow struct {
		FolloweeID MediuxFollowHideCreatorInfo `json:"followee_id"`
	}

	type MediuxCreatorHide struct {
		HidingID MediuxFollowHideCreatorInfo `json:"hiding_id"`
	}

	type MediuxCreatorFollowHideResponse struct {
		Data struct {
			Follows []MediuxCreatorFollow `json:"user_follows,omitempty"`
			Hides   []MediuxCreatorHide   `json:"user_hides,omitempty"`
		} `json:"data"`
	}

	// Decode the response
	var gqlResponse MediuxCreatorFollowHideResponse
	Err = httpx.DecodeResponseToJSON(ctx, resp.Body(), &gqlResponse, "MediUX Creator Follow/Hide Response Decoding")
	if Err.Message != "" {
		return followHide, Err
	}

	data := gqlResponse.Data
	if data.Follows == nil && data.Hides == nil {
		return nil, Err
	}

	// Add the followed and hidden creators from the response
	if data.Follows != nil {
		for _, follow := range data.Follows {
			followHide = append(followHide, models.MediuxCreatorInfo{
				ID:       follow.FolloweeID.ID,
				Username: follow.FolloweeID.Username,
				Avatar:   follow.FolloweeID.Avatar.ID,
				Follow:   true,
			})
		}
	}
	if data.Hides != nil {
		for _, hide := range data.Hides {
			followHide = append(followHide, models.MediuxCreatorInfo{
				ID:       hide.HidingID.ID,
				Username: hide.HidingID.Username,
				Avatar:   hide.HidingID.Avatar.ID,
				Hide:     true,
			})
		}
	}

	// Remove duplicates and if both follow and hide exist, prioritize follow
	uniqueCreators := make(map[string]models.MediuxCreatorInfo)
	for _, creator := range followHide {
		existingCreator, exists := uniqueCreators[creator.ID]
		if exists {
			// If the creator already exists, update the follow/hide status accordingly
			existingCreator.Follow = existingCreator.Follow || creator.Follow
			existingCreator.Hide = existingCreator.Hide || creator.Hide
			uniqueCreators[creator.ID] = existingCreator
		} else {
			uniqueCreators[creator.ID] = creator
		}
	}

	// Convert the map back to a slice
	followHide = make([]models.MediuxCreatorInfo, 0, len(uniqueCreators))
	for _, creator := range uniqueCreators {
		followHide = append(followHide, creator)
	}

	return followHide, logging.LogErrorInfo{}
}
