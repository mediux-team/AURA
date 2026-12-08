package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"sort"
	"strings"
)

// The most creators a search returns
const maxCreatorResults = 10

// SearchCreatorsByUsername finds the MediUX creators whose username contains query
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

	// Every creator whose username contains the query, ignoring case
	query = strings.ToLower(query)
	for _, creator := range allCreators {
		if strings.Contains(strings.ToLower(creator.Username), query) {
			matchedCreators = append(matchedCreators, creator)
		}
	}

	// Get the creators Follow/Hide information to sort the results
	creatorFollowHide, Err := GetFollowedAndHiddenCreators(ctx)
	if Err.Message != "" {
		return []models.MediuxCreatorInfo{}, Err
	}
	for i := range matchedCreators {
		for _, info := range creatorFollowHide {
			if strings.EqualFold(matchedCreators[i].Username, info.Username) {
				matchedCreators[i].Follow = info.Follow
				matchedCreators[i].Hide = info.Hide && !info.Follow
				break
			}
		}
	}

	// Followed creators first and hidden ones last, each by most sets, then the first few
	group := func(creator models.MediuxCreatorInfo) int {
		switch {
		case creator.Follow:
			return 0
		case creator.Hide:
			return 2
		}
		return 1
	}
	sort.SliceStable(matchedCreators, func(i, j int) bool {
		a, b := matchedCreators[i], matchedCreators[j]
		if group(a) != group(b) {
			return group(a) < group(b)
		}
		if a.TotalSets != b.TotalSets {
			return a.TotalSets > b.TotalSets
		}
		return strings.ToLower(a.Username) < strings.ToLower(b.Username)
	})
	matchedCreators = matchedCreators[:min(len(matchedCreators), maxCreatorResults)]

	logAction.AppendResult("creators_found_with_query", len(matchedCreators))
	return matchedCreators, logging.LogErrorInfo{}
}
