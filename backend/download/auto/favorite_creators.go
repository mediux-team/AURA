package autodownload

import (
	"aura/config"
	"aura/creator"
	"aura/database"
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Set in tests
var (
	getCreatorSets = creator.Sets
	getFollowing   = mediux.GetFollowedAndHiddenCreators
	getQueueJobs   = database.GetAllDownloadQueueJobs
	addToQueue     = downloadqueue.AddToQueue
)

// FavoriteCreatorsResult is what a run did
type FavoriteCreatorsResult struct {
	Checked int `json:"checked"` // Items without a saved set
	Queued  int `json:"queued"`  // Items a set was added to the Download Queue for
	NoSet   int `json:"no_set"`  // Items none of the favorite creators have a set for
}

// favoriteCreatorsMu makes sure only one run goes at a time, so an item isn't queued twice
var favoriteCreatorsMu sync.Mutex

// DownloadFromFavoriteCreators queues the best set from a favorite creator for each item without a saved set
func DownloadFromFavoriteCreators(ctx context.Context, items []models.MediaItem, source string) (result FavoriteCreatorsResult, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Downloading Sets from Favorite Creators", logging.LevelInfo)
	defer logAction.Complete()

	favoriteCreatorsMu.Lock()
	defer favoriteCreatorsMu.Unlock()

	prefs := config.Current.UserPreferences
	if !prefs.AutoDownloadNewItems {
		logAction.AppendResult("skipped", "Automatically Download Images for New Items is off")
		return result, logging.LogErrorInfo{}
	}
	favorites := favoriteCreators(ctx, prefs.FavoriteCreators)
	if len(favorites) == 0 {
		logAction.AppendResult("skipped", "there are no favorite creators")
		return result, logging.LogErrorInfo{}
	}

	setsByRank := favoriteSetsByRank(ctx, logAction, favorites)
	queued := queuedItems(ctx)

	for _, item := range items {
		if item.TMDB_ID == "" || len(item.DBSavedSets) > 0 || item.IgnoredInDB || queued[item.TMDB_ID+"|"+item.LibraryTitle+"|"+item.Edition] {
			continue
		}
		result.Checked++

		set, _, found := bestSet(item, setsByRank, nil)
		if !found {
			result.NoSet++
			continue
		}
		Err := addToQueue(ctx, models.DBSavedItem{
			MediaItem: item,
			PosterSets: []models.DBPosterSetDetail{{
				PosterSet:     set.PosterSet,
				SelectedTypes: selectedTypes(prefs.DownloadDefaultsFor(item.LibraryTitle)),
				AutoDownload:  true,
			}},
			Source: source,
		})
		if Err.Message != "" {
			logAction.AppendWarning(fmt.Sprintf("%s_queue", item.Title), Err.Message)
			continue
		}
		result.Queued++
		logAction.AppendResult(item.Title, fmt.Sprintf("%s by %s", set.Title, set.Creator))
	}

	logAction.AppendResult("checked", result.Checked)
	logAction.AppendResult("queued", result.Queued)
	logAction.AppendResult("no_set", result.NoSet)
	return result, logging.LogErrorInfo{}
}

// FavoriteCreators is the favorite creators from the User Preferences, then followed creators, without hidden ones
func FavoriteCreators(ctx context.Context) []string {
	return favoriteCreators(ctx, config.Current.UserPreferences.FavoriteCreators)
}

// favoriteCreators is the ranked favorites, then followed creators not in the list, without hidden ones
func favoriteCreators(ctx context.Context, ranked []string) []string {
	favorites := slices.Clone(ranked)
	creators, Err := getFollowing(ctx)
	if Err.Message != "" {
		return favorites
	}
	hidden := map[string]bool{}
	for _, creator := range creators {
		if creator.Hide {
			hidden[strings.ToLower(creator.Username)] = true
		}
	}
	for _, creator := range creators {
		if creator.Follow && !creator.Hide && !slices.ContainsFunc(favorites, func(name string) bool { return strings.EqualFold(name, creator.Username) }) {
			favorites = append(favorites, creator.Username)
		}
	}
	return slices.DeleteFunc(favorites, func(name string) bool { return hidden[strings.ToLower(name)] })
}

// mediuxLookups is how many requests for sets go to MediUX at once
const mediuxLookups = 4

// favoriteSetsByRank is each favorite creator's sets, by the TMDB ID of the items, in rank order.
// The creators' sets are got a few at a time.
func favoriteSetsByRank(ctx context.Context, logAction *logging.LogAction, favorites []string) []map[string][]models.SetRef {
	setsByRank := make([]map[string][]models.SetRef, len(favorites))
	errs := make([]logging.LogErrorInfo, len(favorites))
	forEachAtOnce(len(favorites), mediuxLookups, func(rank int) {
		sets, Err := getCreatorSets(ctx, favorites[rank])
		if Err.Message != "" {
			errs[rank] = Err
			return
		}
		byItem := map[string][]models.SetRef{}
		for _, set := range slices.Concat(sets.MovieSets, sets.ShowSets, sets.CollectionSets) {
			for _, id := range set.ItemIDs {
				byItem[id] = append(byItem[id], set)
			}
		}
		setsByRank[rank] = byItem
	})
	for rank, Err := range errs {
		if Err.Message != "" {
			logAction.AppendWarning(fmt.Sprintf("%s_sets", favorites[rank]), Err.Message)
		}
	}
	return setsByRank
}

// forEachAtOnce runs do for 0 to n-1, at most limit at a time
func forEachAtOnce(n, limit int, do func(i int)) {
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			do(i)
		}()
	}
	wg.Wait()
}

// queuedItems is the items waiting in the Download Queue
func queuedItems(ctx context.Context) map[string]bool {
	queued := map[string]bool{}
	jobs, _ := getQueueJobs(ctx)
	for _, job := range jobs {
		if job.Status == "pending" || job.Status == "processing" {
			queued[job.TMDB_ID+"|"+job.LibraryTitle+"|"+job.Edition] = true
		}
	}
	return queued
}

// bestSet returns the best ranked creator's most popular set for the item, unranked sets last, and the creator's rank from 0.
// A movie can also come from a collection set, after the creator's movie sets. has, when given, keeps only the sets it returns true for.
func bestSet(item models.MediaItem, setsByRank []map[string][]models.SetRef, has func(set models.SetRef) bool) (models.SetRef, int, bool) {
	for rank, byItem := range setsByRank {
		candidates := []models.SetRef{}
		for _, set := range byItem[item.TMDB_ID] {
			if set.Type == "collection" && item.Type == "movie" {
				set = collectionSetForItem(set, item.TMDB_ID)
			} else if set.Type != item.Type {
				continue
			}
			if has == nil || has(set) {
				candidates = append(candidates, set)
			}
		}
		if len(candidates) == 0 {
			continue
		}
		slices.SortStableFunc(candidates, func(a, b models.SetRef) int {
			if (a.Type == "collection") != (b.Type == "collection") {
				if a.Type == "collection" {
					return 1
				}
				return -1
			}
			if byRank := comparePopularity(a.PopularityGlobal, b.PopularityGlobal); byRank != 0 {
				return byRank
			}
			return b.DateUpdated.Compare(a.DateUpdated)
		})
		return candidates[0], rank, true
	}
	return models.SetRef{}, 0, false
}

// collectionSetForItem is the collection set with only the movie's images, so the other movies' images aren't applied to it
func collectionSetForItem(set models.SetRef, tmdbID string) models.SetRef {
	set.Images = slices.DeleteFunc(slices.Clone(set.Images), func(image models.ImageFile) bool { return image.ItemTMDB_ID != tmdbID })
	set.ItemIDs = []string{tmdbID}
	return set
}

// comparePopularity puts the most popular first and the sets that aren't ranked last
func comparePopularity(a, b int) int {
	switch {
	case a == b:
		return 0
	case a == 0:
		return 1
	case b == 0:
		return -1
	default:
		return a - b
	}
}

// DownloadDefaultTypes is the image types in the Download Defaults for an item in the library
func DownloadDefaultTypes(libraryTitle string) models.SelectedTypes {
	return selectedTypes(config.Current.UserPreferences.DownloadDefaultsFor(libraryTitle))
}

// selectedTypes is the image types to download, from the Download Defaults
func selectedTypes(downloadDefaults []string) models.SelectedTypes {
	return models.SelectedTypes{
		Poster:              slices.Contains(downloadDefaults, "poster"),
		Backdrop:            slices.Contains(downloadDefaults, "backdrop"),
		SeasonPoster:        slices.Contains(downloadDefaults, "season_poster"),
		SpecialSeasonPoster: slices.Contains(downloadDefaults, "special_season_poster"),
		Titlecard:           slices.Contains(downloadDefaults, "titlecard"),
	}
}
