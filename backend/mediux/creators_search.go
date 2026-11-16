package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"sort"
	"strings"
)

func SearchCreatorsByUsername(ctx context.Context, query string) (matchedCreators []models.MediuxCreatorInfo, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Searching MediUX Creators by Username", logging.LevelDebug)
	defer logAction.Complete()

	matchedCreators = []models.MediuxCreatorInfo{}
	Err = logging.LogErrorInfo{}

	// Get all creators from the cache
	allCreators := cache.MediuxCreators.GetMediuxCreators()
	if len(allCreators) == 0 {
		logAction.SetError("No MediUX creators found in cache", "Ensure that MediUX creators have been loaded", nil)
		return matchedCreators, *logAction.Error
	}

	// Search for creators whose usernames contain the query string (case-insensitive)
	for _, creator := range allCreators {
		if strings.Contains(strings.ToLower(creator.Username), strings.ToLower(query)) {
			matchedCreators = append(matchedCreators, creator)
			if len(matchedCreators) >= 10 {
				break
			}
		}
	}

	// Get the creators Follow/Hide information to sort the results
	creatorFollowHide, Err := GetFollowedAndHiddenCreators(ctx)
	if Err.Message != "" {
		return matchedCreators, Err
	}

	var (
		added            = make(map[string]bool)
		followedCreators []models.MediuxCreatorInfo
		normalCreators   []models.MediuxCreatorInfo
		hiddenCreators   []models.MediuxCreatorInfo
	)

	for _, creator := range matchedCreators {
		found := false
		isFollowed := false
		isHidden := false

		for _, info := range creatorFollowHide {
			if strings.EqualFold(creator.Username, info.Username) {
				found = true
				isFollowed = info.Follow
				isHidden = info.Hide
				break
			}
		}

		if isFollowed {
			creator.Follow = true
			followedCreators = append(followedCreators, creator)
		} else if isHidden {
			creator.Hide = true
			hiddenCreators = append(hiddenCreators, creator)
		} else if !found {
			normalCreators = append(normalCreators, creator)
		}
		added[strings.ToLower(creator.Username)] = true
	}

	// Sort each section by TotalSets descending
	sort.SliceStable(followedCreators, func(i, j int) bool {
		return followedCreators[i].TotalSets > followedCreators[j].TotalSets
	})
	sort.SliceStable(normalCreators, func(i, j int) bool {
		return normalCreators[i].TotalSets > normalCreators[j].TotalSets
	})
	sort.SliceStable(hiddenCreators, func(i, j int) bool {
		return hiddenCreators[i].TotalSets > hiddenCreators[j].TotalSets
	})

	// Combine the sections
	sortedUsernames := append(followedCreators, normalCreators...)
	sortedUsernames = append(sortedUsernames, hiddenCreators...)
	matchedCreators = sortedUsernames

	logAction.AppendResult("creators_found_with_query", len(matchedCreators))
	return matchedCreators, logging.LogErrorInfo{}
}
