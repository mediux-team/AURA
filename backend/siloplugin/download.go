package siloplugin

import (
	"aura/database"
	autodownload "aura/download/auto"
	downloadqueue "aura/download/queue"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"fmt"
	"strings"
	"sync"
)

// Set in tests
var (
	getImage     = mediux.GetImage
	getQueueJobs = database.GetAllDownloadQueueJobs
	addToQueue   = downloadqueue.AddToQueue
)

// queueMu makes sure two downloads at once don't queue the same set twice
var queueMu sync.Mutex

// QueueOptions are the plugin's settings for the set of a used image
type QueueOptions struct {
	AutoDownload bool // The set is saved with Auto Download on
	WholeSet     bool // The set is saved with the Download Defaults' types, otherwise only the used image's type
}

// Download returns the original image for a token, then queues its set in the background
func Download(ctx context.Context, token DownloadToken, options QueueOptions) (imageData []byte, imageType string, Err logging.LogErrorInfo) {
	image := models.ImageFile{ID: token.ImageID, Modified: token.Modified, Type: token.ImageType, SeasonNumber: token.SeasonNumber, EpisodeNumber: token.EpisodeNumber}
	imageData, imageType, Err = getImage(ctx, image, mediux.ImageQualityOriginal, mediux.ItemImageLabel(token.TMDB_ID, token.ItemType, "", image))
	if Err.Message != "" {
		return nil, "", Err
	}

	QueueInBackground(token, options)
	return imageData, imageType, logging.LogErrorInfo{}
}

// QueueInBackground queues the token's set without holding up the request
func QueueInBackground(token DownloadToken, options QueueOptions) {
	go func() {
		defer logging.RecoverPanic("Silo Plugin Download")
		ctx, ld := logging.CreateLoggingContext(context.Background(), "Silo Plugin Download")
		logAction := ld.AddAction(fmt.Sprintf("Queue Set %s for %s %s", token.SetID, token.ItemType, token.TMDB_ID), logging.LevelInfo)
		ctx = logging.WithCurrentAction(ctx, logAction)
		defer ld.Log()
		QueueSetForDownload(ctx, token, options)
	}()
}

// QueueSetForDownload saves the used image's type from the token's set, through the Download Queue, for each library item.
// With WholeSet, the Download Defaults' types are saved with it.
// A type saved from this set takes over that type from the item's other saved sets.
// Types the set already has saved, or already waiting in the Download Queue, are kept.
// From a refresh, only a favorite creator's set is saved, and only with the types no better set has.
func QueueSetForDownload(ctx context.Context, token DownloadToken, options QueueOptions) (queued int) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Silo Plugin: Queueing the Downloaded Set", logging.LevelDebug)
	defer logAction.Complete()

	// Silo picked the image on a refresh, only a favorite creator's set is saved for it
	fromFavorite := !token.Refresh || isFavorite(ctx, token.Creator)

	queueMu.Lock()
	defer queueMu.Unlock()

	items := libraryItems(token.TMDB_ID, NormalizeItemType(token.ItemType))
	if len(items) == 0 {
		logAction.AppendResult("skipped", "the item isn't in aura's libraries")
		return 0
	}

	// The sets waiting in the Download Queue for each item.
	// A job saves the set with only its own types, so a new job keeps the waiting ones.
	waiting := queuedTypes(ctx)

	used := onlyType(token.ImageType, token.SeasonNumber)
	usedKind := kindKey(models.ImageFile{Type: token.ImageType, SeasonNumber: token.SeasonNumber})
	var sets []models.SetRef
	var set *models.SetRef
	for _, item := range items {
		key := itemKey(item)
		kept := mergeSelectedTypes(savedTypes(item, token.SetID), waiting[key][token.SetID])
		switch {
		case item.IgnoredInDB:
			logAction.AppendResult(key, "ignored")
			continue
		case hasTypes(kept, used):
			logAction.AppendResult(key, "the image's type is already saved or queued from the set")
			continue
		case !fromFavorite:
			logAction.AppendResult(key, fmt.Sprintf("%s isn't a favorite creator", token.Creator))
			continue
		}

		// The sets are fetched once, for the first item that needs them
		if set == nil {
			found, Err := itemSets(ctx, item)
			if Err.Message != "" {
				logAction.SetErrorFromInfo(Err)
				return queued
			}
			for i := range found {
				if found[i].ID == token.SetID {
					set = &found[i]
				}
			}
			if set == nil {
				logAction.SetError(fmt.Sprintf("Set %s isn't one of the item's sets on MediUX", token.SetID), "", nil)
				return queued
			}
			sets = found
		}

		selected := mergeSelectedTypes(kept, used)
		defaults := autodownload.DownloadDefaultTypes(item.LibraryTitle)
		if token.Refresh {
			// A saved, queued or better ranked set keeps its types
			claimed := map[string]models.SelectedTypes{}
			for _, saved := range item.DBSavedSets {
				claimed[saved.ID] = saved.SelectedTypes
			}
			for id, types := range waiting[key] {
				claimed[id] = mergeSelectedTypes(claimed[id], types)
			}
			owners := typeOwners(rankSets(ctx, item, sets), claimed, favoriteCreators(ctx), defaults)
			if owner, ok := owners[usedKind]; ok && owner != token.SetID {
				logAction.AppendResult(key, fmt.Sprintf("set %s has the image's type", owner))
				continue
			}
			defaults = bothTypes(defaults, ownedTypes(owners, token.SetID))
		}
		if options.WholeSet {
			selected = mergeSelectedTypes(selected, defaults)
		}
		Err := addToQueue(ctx, models.DBSavedItem{
			MediaItem: item,
			PosterSets: []models.DBPosterSetDetail{{PosterSet: set.PosterSet, SelectedTypes: selected, AutoDownload: options.AutoDownload, SiloPick: &models.SiloPick{
				Image:    models.ImageFile{Type: token.ImageType, SeasonNumber: token.SeasonNumber, EpisodeNumber: token.EpisodeNumber},
				Refresh:  token.Refresh,
				WholeSet: options.WholeSet,
			}}},
			Source: models.SourceSiloPlugin,
		})
		if Err.Message != "" {
			logAction.AppendWarning(key, Err.Message)
			continue
		}
		queued++
		logAction.AppendResult(key, fmt.Sprintf("queued %s by %s", set.Title, set.Creator))
	}
	return queued
}

// savedTypes is the types the item has saved from a set
func savedTypes(item models.MediaItem, setID string) models.SelectedTypes {
	for _, set := range item.DBSavedSets {
		if set.ID == setID {
			return set.SelectedTypes
		}
	}
	return models.SelectedTypes{}
}

// hasTypes is whether have has every type in want
func hasTypes(have, want models.SelectedTypes) bool {
	return mergeSelectedTypes(have, want) == have
}

func isFavorite(ctx context.Context, username string) bool {
	for _, favorite := range getFavorites(ctx) {
		if strings.EqualFold(favorite, username) {
			return true
		}
	}
	return false
}
