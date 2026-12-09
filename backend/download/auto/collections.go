package autodownload

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"aura/notification"
	"aura/utils"
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Set in tests
var (
	listSavedCollections  = database.ListSavedCollections
	setSavedCollection    = database.SetSavedCollectionMatch
	getCollectionSet      = mediux.GetCollectionSetImages
	getCollectionMovieIDs = mediux.CollectionMovieIDs
	findSavedCollection   = func(tmdbID, library string, movieIDs []string) (cache.CollectionMatch, bool) {
		return cache.CollectionsStore.FindSavedCollection(tmdbID, library, movieIDs)
	}
	findCollectionByKey = func(library, ratingKey string) (models.CollectionItem, bool) {
		return cache.CollectionsStore.FindLibraryCollection(library, ratingKey, "", "")
	}
	sendSkippedCollection = sendCollectionSkippedNotification
)

// savedCollection is a saved collection's images in a library, one for each image type
type savedCollection struct {
	library, tmdbID, title string
	images                 []database.SavedCollection
}

// groupSavedCollections groups the saved images by collection. onlyAutoDownload keeps only the collections with Auto Download on.
func groupSavedCollections(saved []database.SavedCollection, onlyAutoDownload bool) []*savedCollection {
	groups := []*savedCollection{}
	for _, c := range saved {
		if onlyAutoDownload && !c.AutoDownload {
			continue
		}
		i := slices.IndexFunc(groups, func(g *savedCollection) bool {
			return g.library == c.LibraryTitle && ((g.tmdbID != "" && g.tmdbID == c.CollectionTMDB_ID) || g.title == c.CollectionTitle)
		})
		if i == -1 {
			groups = append(groups, &savedCollection{library: c.LibraryTitle, tmdbID: c.CollectionTMDB_ID, title: c.CollectionTitle})
			i = len(groups) - 1
		}
		if groups[i].tmdbID == "" {
			groups[i].tmdbID = c.CollectionTMDB_ID
		}
		groups[i].images = append(groups[i].images, c)
	}
	return groups
}

// CheckSavedCollections queues the saved collections' images that changed on MediUX, for the collections with Auto Download on.
// setIDs limits it to those sets, nil checks every saved collection. source is what started the check.
func CheckSavedCollections(ctx context.Context, setIDs map[string]bool, source string) (queued int) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Checking Saved Collections for Updates", logging.LevelInfo)
	defer logAction.Complete()

	saved, Err := listSavedCollections(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return 0
	}
	for _, group := range groupSavedCollections(saved, true) {
		if setIDs != nil && !slices.ContainsFunc(group.images, func(c database.SavedCollection) bool { return setIDs[c.SetID] }) {
			continue
		}
		n, _ := checkSavedCollection(ctx, logAction, group, source, false)
		queued += n
	}
	logAction.AppendResult("queued", queued)
	return queued
}

// collectionUpdate is the images of one set that changed for a saved collection
type collectionUpdate struct {
	set    mediux.CollectionSet
	images []models.ImageFile
}

// checkSavedCollection queues the collection's images that changed on MediUX, each set in its own job.
// redownload queues every saved image, with its latest version. problem says why nothing was queued.
func checkSavedCollection(ctx context.Context, logAction *logging.LogAction, group *savedCollection, source string, redownload bool) (queued int, problem string) {
	key := group.library + " | " + group.title
	updates := []collectionUpdate{}
	sets := map[string]mediux.CollectionSet{}
	for _, c := range group.images {
		set, found := sets[c.SetID]
		if !found {
			var Err logging.LogErrorInfo
			set, Err = getCollectionSet(ctx, c.SetID)
			if Err.Message != "" {
				logAction.AppendWarning(key, Err.Message)
				return 0, Err.Message
			}
			sets[c.SetID] = set
		}
		if group.tmdbID == "" {
			group.tmdbID = set.CollectionID
		}
		i := slices.IndexFunc(set.Images, func(image models.ImageFile) bool { return image.Type == c.ImageType })
		if i == -1 {
			continue
		}
		image := set.Images[i]
		// A different image than the one saved, or the same one changed since it was downloaded
		if redownload || (c.ImageID != "" && image.ID != c.ImageID) || image.Modified.After(c.LastDownloaded) {
			u := slices.IndexFunc(updates, func(u collectionUpdate) bool { return u.set.Set.ID == c.SetID })
			if u == -1 {
				updates = append(updates, collectionUpdate{set: set})
				u = len(updates) - 1
			}
			updates[u].images = append(updates[u].images, image)
		}
	}
	if len(updates) == 0 {
		logAction.AppendResult(key, "no changes")
		return 0, ""
	}

	// The collection on the media server, found by its movies
	collection, ok, reason := matchSavedCollection(ctx, group, updates[0].set.MovieIDs)
	if !ok {
		logAction.AppendResult(key, reason)
		if reason == "" {
			return 0, "the collection isn't on your media server"
		}
		for _, u := range updates {
			sendSkippedCollection(ctx, group, u, reason)
		}
		return 0, reason
	}
	if Err := setSavedCollection(ctx, group.library, group.title, group.tmdbID, collection.RatingKey); Err.Message != "" {
		logAction.AppendWarning(key, Err.Message)
	}
	for _, u := range updates {
		images := &models.QueuedCollectionImages{Collection: collection, Images: u.images, Set: &u.set.Set, CollectionID: group.tmdbID}
		reasonTitle := "Image Updated"
		if redownload {
			reasonTitle = "Redownload"
		}
		for _, image := range u.images {
			images.OnlyImages = append(images.OnlyImages, models.QueuedImage{ID: image.ID, Type: image.Type, ReasonTitle: reasonTitle})
		}
		if Err := addToQueue(ctx, models.DBSavedItem{CollectionImages: images, Source: source}); Err.Message != "" {
			logAction.AppendWarning(key, Err.Message)
			problem = Err.Message
			continue
		}
		queued++
	}
	logAction.AppendResult(key, fmt.Sprintf("queued %d of its images", len(updates)))
	if queued > 0 {
		problem = ""
	}
	return queued, problem
}

// matchSavedCollection is the media server collection a saved collection's images go to. It's the one they were applied to
// before, like the one picked in the Download Modal, while the library has it. When it's a different collection, like one that
// was recreated, it's only used when it's clearly the same collection.
// reason says why there's none, empty when the collection isn't in the library.
func matchSavedCollection(ctx context.Context, group *savedCollection, setMovieIDs []string) (collection models.CollectionItem, ok bool, reason string) {
	before := group.images[0].ServerRatingKey
	if before != "" {
		if collection, found := findCollectionByKey(group.library, before); found {
			return collection, true, ""
		}
	}
	movieIDs := setMovieIDs
	if group.tmdbID != "" {
		if ids, Err := getCollectionMovieIDs(ctx, group.tmdbID); Err.Message == "" && len(ids) > 0 {
			movieIDs = ids
		}
	}
	match, found := findSavedCollection(group.tmdbID, group.library, movieIDs)
	if !found {
		return collection, false, ""
	}
	if before == "" || before == match.Collection.RatingKey || match.SameTMDB {
		return match.Collection, true, ""
	}
	// Most of the collection's movies in the library, and more of them than other movies
	inLibrary := 0
	for _, id := range movieIDs {
		if _, found := cache.LibraryStore.GetMediaItemFromSectionByTMDBID(group.library, id); found {
			inLibrary++
		}
	}
	if match.Overlap >= match.Others && match.Overlap*2 >= inLibrary {
		return match.Collection, true, ""
	}
	return collection, false, fmt.Sprintf("the %s collection on your media server changed, and %s isn't clearly the same collection", group.title, match.Collection.Title)
}

// skippedNotified is the collection updates already told about, so a skipped update is only told once
var skippedNotified sync.Map

// sendCollectionSkippedNotification says a saved collection's update wasn't applied, as its media server collection changed
func sendCollectionSkippedNotification(ctx context.Context, group *savedCollection, u collectionUpdate, reason string) {
	ids := []string{}
	for _, image := range u.images {
		ids = append(ids, image.ID+"|"+image.Modified.String())
	}
	if _, told := skippedNotified.LoadOrStore(group.library+"|"+group.title+"|"+strings.Join(ids, ","), true); told {
		return
	}
	template := config.Current.Notifications.NotificationTemplate.Autodownload
	if !config.Current.Notifications.Enabled || len(config.Current.Notifications.Providers) == 0 || !template.Enabled {
		return
	}
	names := []string{}
	for _, image := range u.images {
		names = append(names, strings.ReplaceAll(strings.TrimPrefix(image.Type, "collection_"), "_", " "))
	}
	vars := utils.MergeTemplateVars(utils.BaseTemplateVars(), map[string]string{
		"MediaItemTitle":        group.title,
		"MediaItemTMDBID":       group.tmdbID,
		"MediaItemLibraryTitle": group.library,
		"MediaItemType":         "collection",
		"SetID":                 u.set.Set.ID,
		"SetTitle":              u.set.Set.Title,
		"SetType":               "collection",
		"SetCreator":            u.set.Set.Creator,
		"ReasonTitle":           "Collection Update Skipped",
		"Reason": fmt.Sprintf("%s updated the collection %s on MediUX, but %s, so %s didn't apply it. Download it again from the set to apply it to the collection you want.",
			u.set.Set.Creator, strings.Join(names, " and "), reason, config.AppName),
		"Source": models.SourceLabel(models.SourceAutoDownload),
	})
	msg := notification.Message{
		Title:   utils.RenderTemplate(template.Title, vars),
		Body:    strings.TrimSpace(utils.RenderTemplate(template.Message, vars)),
		Item:    group.title,
		ItemURL: mediux.SetPageURL("collection", u.set.Set.ID),
		Library: group.library,
		Result:  notification.ResultWarning,
		Links:   []notification.Link{{Label: u.set.Set.Creator, URL: mediux.CreatorPageURL(u.set.Set.Creator)}},
	}
	ctx, ld := logging.CreateLoggingContext(logging.FollowUp(ctx), "Notification - Collection Update Skipped")
	logAction := ld.AddAction("Sending Collection Update Skipped Notification", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer ld.Log()
	defer logAction.Complete()
	notification.SendToAll(ctx, msg)
}
