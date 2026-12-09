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
	getCreatorSets  = creator.Sets
	getSetImages    = creator.SetImages
	getFollowing    = mediux.GetFollowedAndHiddenCreators
	getQueueJobs    = database.GetAllDownloadQueueJobs
	addToQueue      = downloadqueue.AddToQueue
	appliedRecently = downloadqueue.AppliedRecently
	refreshIndex    = mediux.RefreshTitleIndex
)

// FavoriteCreatorsResult is what a run did
type FavoriteCreatorsResult struct {
	Checked int `json:"checked"` // Items without a saved set
	Queued  int `json:"queued"`  // Items a set was added to the Download Queue for
	NoSet   int `json:"no_set"`  // Items none of the favorite creators have a set for
}

// favoriteCreatorsMu makes sure only one run goes at a time, so an item isn't queued twice
var favoriteCreatorsMu sync.Mutex

// DownloadFromFavoriteCreators queues the best set from a favorite creator for each item without a saved set,
// and the next sets for the Download Defaults types it doesn't have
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
	order := favoriteOrder(ctx, prefs)
	favorites := order.All()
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

		sets := setsForTypes(ctx, logAction, item, order, favorites, setsByRank, selectedTypes(prefs.DownloadDefaultsFor(item.LibraryTitle)))
		if len(sets) == 0 {
			result.NoSet++
			continue
		}
		// Why each set was picked, for the notification
		for i := range sets {
			pick := models.FavoritePick{Followed: !inFavoriteLists(prefs, sets[i].Creator)}
			if i > 0 {
				pick.FillsFor = sets[0].Creator
			}
			sets[i].FavoritePick = &pick
		}
		Err := addToQueue(ctx, models.DBSavedItem{
			MediaItem:  item,
			PosterSets: sets,
			Source:     source,
		})
		if Err.Message != "" {
			logAction.AppendWarning(fmt.Sprintf("%s_queue", item.Title), Err.Message)
			continue
		}
		result.Queued++
		names := []string{}
		for _, set := range sets {
			names = append(names, fmt.Sprintf("%s by %s (%s)", set.Title, set.Creator, strings.Join(typeNames(set.SelectedTypes), ", ")))
		}
		logAction.AppendResult(item.Title, strings.Join(names, ", "))
	}

	logAction.AppendResult("checked", result.Checked)
	logAction.AppendResult("queued", result.Queued)
	logAction.AppendResult("no_set", result.NoSet)
	return result, logging.LogErrorInfo{}
}

// FavoriteOrder is the favorite creators from the User Preferences, and each image type's own list, then followed creators, without hidden ones
func FavoriteOrder(ctx context.Context) models.FavoriteOrder {
	return favoriteOrder(ctx, config.Current.UserPreferences)
}

// favoriteOrder is the ranked favorites and each type's own list, each with the followed creators not in it after, without hidden ones
func favoriteOrder(ctx context.Context, prefs config.Config_UserPreferences) models.FavoriteOrder {
	creators, Err := getFollowing(ctx)
	if Err.Message != "" {
		creators = nil
	}
	hidden := map[string]bool{}
	for _, creator := range creators {
		if creator.Hide {
			hidden[strings.ToLower(creator.Username)] = true
		}
	}
	withFollowed := func(ranked []string) []string {
		favorites := slices.Clone(ranked)
		for _, creator := range creators {
			if creator.Follow && !creator.Hide && !slices.ContainsFunc(favorites, func(name string) bool { return strings.EqualFold(name, creator.Username) }) {
				favorites = append(favorites, creator.Username)
			}
		}
		return slices.DeleteFunc(favorites, func(name string) bool { return hidden[strings.ToLower(name)] })
	}

	order := models.FavoriteOrder{Main: withFollowed(prefs.FavoriteCreators)}
	for imageType, ranked := range prefs.FavoriteCreatorsByType {
		if len(ranked) == 0 {
			continue
		}
		if order.ByType == nil {
			order.ByType = map[string][]string{}
		}
		order.ByType[imageType] = withFollowed(ranked)
	}
	return order
}

// inFavoriteLists is whether the creator is in the Favorite Creators or an image type's own list
func inFavoriteLists(prefs config.Config_UserPreferences, username string) bool {
	same := func(name string) bool { return strings.EqualFold(name, username) }
	if slices.ContainsFunc(prefs.FavoriteCreators, same) {
		return true
	}
	for _, ranked := range prefs.FavoriteCreatorsByType {
		if slices.ContainsFunc(ranked, same) {
			return true
		}
	}
	return false
}

// typeRanks is the places in favorites of the image type's creators, best first
func typeRanks(order models.FavoriteOrder, favorites []string, imageType string) []int {
	ranks := []int{}
	for _, username := range order.For(imageType) {
		if i := slices.IndexFunc(favorites, func(name string) bool { return strings.EqualFold(name, username) }); i != -1 {
			ranks = append(ranks, i)
		}
	}
	return ranks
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

// withSetImages gives the favorite creators' sets for the items their images
func withSetImages(ctx context.Context, logAction *logging.LogAction, favorites []string, setsByRank []map[string][]models.SetRef,
	items []models.DBSavedItem) []map[string][]models.SetRef {
	out := make([]map[string][]models.SetRef, len(setsByRank))
	errs := make([]logging.LogErrorInfo, len(setsByRank))
	forEachAtOnce(len(setsByRank), mediuxLookups, func(rank int) {
		byItem := setsByRank[rank]
		out[rank] = byItem
		needed := []models.SetRef{}
		seen := map[string]bool{}
		for _, item := range items {
			for _, set := range byItem[item.MediaItem.TMDB_ID] {
				if key := set.Type + "|" + set.ID; set.Images == nil && !seen[key] {
					seen[key] = true
					needed = append(needed, set)
				}
			}
		}
		if len(needed) == 0 {
			return
		}
		loaded, Err := getSetImages(ctx, favorites[rank], needed)
		errs[rank] = Err
		byKey := map[string]models.SetRef{}
		for _, set := range loaded {
			byKey[set.Type+"|"+set.ID] = set
		}
		out[rank] = map[string][]models.SetRef{}
		for id, sets := range byItem {
			for _, set := range sets {
				if withImages, ok := byKey[set.Type+"|"+set.ID]; ok {
					set = withImages
				}
				out[rank][id] = append(out[rank][id], set)
			}
		}
	})
	for rank, Err := range errs {
		if Err.Message != "" {
			logAction.AppendWarning(fmt.Sprintf("%s_images", favorites[rank]), Err.Message)
		}
	}
	return out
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

// setsForTypes takes each wanted type from the best ranked set that has it, in the type's own creator order.
// The sets are in rank order. A wanted type no set has stays with the first set from a creator in its list, so it's downloaded if the set adds it later.
func setsForTypes(ctx context.Context, logAction *logging.LogAction, item models.MediaItem, order models.FavoriteOrder, favorites []string,
	setsByRank []map[string][]models.SetRef, wanted models.SelectedTypes) []models.DBPosterSetDetail {
	wanted = wanted.ForSetType(item.Type)

	// The creators' sets get their images once
	loaded := map[string]models.SetRef{}
	failed := map[string]bool{}
	withImages := func(rank int, set models.SetRef) (models.SetRef, bool) {
		if set.Images != nil {
			return set, true
		}
		key := set.Type + "|" + set.ID
		if done, found := loaded[key]; found {
			return done, true
		}
		if failed[key] {
			return set, false
		}
		got, Err := getSetImages(ctx, favorites[rank], []models.SetRef{set})
		if Err.Message != "" {
			logAction.AppendWarning(fmt.Sprintf("%s_images", item.Title), Err.Message)
			failed[key] = true
			return set, false
		}
		set = got[0]
		if set.Type == "collection" && item.Type == "movie" {
			set = collectionSetForItem(set, item.TMDB_ID)
		}
		loaded[key] = set
		return set, true
	}

	// The set each type comes from, with its creator's rank and its place in the creator's sets
	type pick struct {
		rank, place int
		set         models.SetRef
		types       []string
	}
	picks := []pick{}
	for _, imageType := range typeNames(wanted) {
	creators:
		for _, rank := range typeRanks(order, favorites, imageType) {
			for place, set := range rankedSets(item, setsByRank[rank], nil) {
				set, ok := withImages(rank, set)
				if !ok || !slices.Contains(typeNames(setImageTypes(item, set.PosterSet)), imageType) {
					continue
				}
				if i := slices.IndexFunc(picks, func(p pick) bool { return p.set.ID == set.ID }); i != -1 {
					picks[i].types = append(picks[i].types, imageType)
				} else {
					picks = append(picks, pick{rank: rank, place: place, set: set, types: []string{imageType}})
				}
				break creators
			}
		}
	}
	slices.SortStableFunc(picks, func(a, b pick) int {
		if a.rank != b.rank {
			return a.rank - b.rank
		}
		return a.place - b.place
	})

	// A wanted type no set has goes to the first set from a creator in its list
	for _, imageType := range typeNames(wanted) {
		if slices.ContainsFunc(picks, func(p pick) bool { return slices.Contains(p.types, imageType) }) {
			continue
		}
		if i := slices.IndexFunc(picks, func(p pick) bool { return order.Rank(imageType, p.set.Creator) < len(order.For(imageType)) }); i != -1 {
			picks[i].types = append(picks[i].types, imageType)
		}
	}

	sets := []models.DBPosterSetDetail{}
	for _, p := range picks {
		sets = append(sets, models.DBPosterSetDetail{PosterSet: p.set.PosterSet, SelectedTypes: selectedTypes(p.types), AutoDownload: true})
	}
	return sets
}

// bestSet returns the best ranked creator's most popular set for the item, unranked sets last, and the creator's place in ranks from 0.
// ranks is the creators to check, best first, nil for all of them in order.
// A movie can also come from a collection set, after the creator's movie sets. has, when given, keeps only the sets it returns true for.
func bestSet(item models.MediaItem, setsByRank []map[string][]models.SetRef, ranks []int, has func(set models.SetRef) bool) (models.SetRef, int, bool) {
	if ranks == nil {
		for rank := range setsByRank {
			ranks = append(ranks, rank)
		}
	}
	for place, rank := range ranks {
		if candidates := rankedSets(item, setsByRank[rank], has); len(candidates) > 0 {
			return candidates[0], place, true
		}
	}
	return models.SetRef{}, 0, false
}

// rankedSets is one creator's sets for the item, most downloaded first, collection sets after the movie sets
func rankedSets(item models.MediaItem, byItem map[string][]models.SetRef, has func(set models.SetRef) bool) []models.SetRef {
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
	slices.SortStableFunc(candidates, func(a, b models.SetRef) int {
		if (a.Type == "collection") != (b.Type == "collection") {
			if a.Type == "collection" {
				return 1
			}
			return -1
		}
		if byRank := compareDownloads(a.DownloadCount, b.DownloadCount); byRank != 0 {
			return byRank
		}
		return b.DateUpdated.Compare(a.DateUpdated)
	})
	return candidates
}

// collectionSetForItem is the collection set with only the movie's images, so the other movies' images aren't applied to it
func collectionSetForItem(set models.SetRef, tmdbID string) models.SetRef {
	set.Images = slices.DeleteFunc(slices.Clone(set.Images), func(image models.ImageFile) bool { return image.ItemTMDB_ID != tmdbID })
	set.ItemIDs = []string{tmdbID}
	return set
}

// compareDownloads puts the most downloaded first
func compareDownloads(a, b int) int {
	return b - a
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
