package autodownload

import (
	"aura/config"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"slices"
	"strings"
)

// Set in tests
var collectionImageSetsBy = mediux.CollectionImageSetsBy

// collectionImageTypes are the collection's own image types, in the order they're picked
var collectionImageTypes = []string{"collection_poster", "collection_backdrop"}

// CollectionImagesPick is a favorite creator's set and the collection images picked from it
type CollectionImagesPick struct {
	Set    models.BaseSetInfo `json:"set"`
	Images []models.ImageFile `json:"images"`
}

// FavoriteCollectionImages picks a collection's poster and backdrop from the best favorite creator that has each,
// for the collection types in the library's Download Defaults. A creator's set with both comes first, then the most downloaded, ties newest.
func FavoriteCollectionImages(ctx context.Context, collectionID, libraryTitle string) ([]CollectionImagesPick, logging.LogErrorInfo) {
	defaults := config.Current.UserPreferences.DownloadDefaultsFor(libraryTitle)
	wanted := slices.DeleteFunc(slices.Clone(collectionImageTypes), func(imageType string) bool { return !slices.Contains(defaults, imageType) })
	if len(wanted) == 0 {
		return nil, logging.LogErrorInfo{}
	}
	favorites := FavoriteCreators(ctx)
	if len(favorites) == 0 {
		return nil, logging.LogErrorInfo{}
	}
	sets, Err := collectionImageSetsBy(ctx, collectionID, favorites)
	if Err.Message != "" || len(sets) == 0 {
		return nil, Err
	}
	return pickCollectionImages(sets, favorites, wanted), logging.LogErrorInfo{}
}

// pickCollectionImages takes each wanted type from the first set that has it, by creator rank, the most wanted types,
// downloads, then newest
func pickCollectionImages(sets []models.SetRef, favorites []string, wanted []string) []CollectionImagesPick {
	rank := func(creator string) int {
		return slices.IndexFunc(favorites, func(name string) bool { return strings.EqualFold(name, creator) })
	}
	wantedTypes := func(set models.SetRef) int {
		n := 0
		for _, imageType := range wanted {
			if slices.ContainsFunc(set.Images, func(image models.ImageFile) bool { return image.Type == imageType }) {
				n++
			}
		}
		return n
	}
	slices.SortStableFunc(sets, func(a, b models.SetRef) int {
		if r := rank(a.Creator) - rank(b.Creator); r != 0 {
			return r
		}
		if t := wantedTypes(b) - wantedTypes(a); t != 0 {
			return t
		}
		if d := b.DownloadCount - a.DownloadCount; d != 0 {
			return d
		}
		return b.DateCreated.Compare(a.DateCreated)
	})
	picks := []CollectionImagesPick{}
	for _, set := range sets {
		if rank(set.Creator) == -1 {
			continue
		}
		pick := CollectionImagesPick{Set: set.BaseSetInfo}
		for _, imageType := range wanted {
			i := slices.IndexFunc(set.Images, func(image models.ImageFile) bool { return image.Type == imageType })
			if i != -1 {
				pick.Images = append(pick.Images, set.Images[i])
			}
		}
		if len(pick.Images) == 0 {
			continue
		}
		picks = append(picks, pick)
		wanted = slices.DeleteFunc(wanted, func(imageType string) bool {
			return slices.ContainsFunc(pick.Images, func(image models.ImageFile) bool { return image.Type == imageType })
		})
		if len(wanted) == 0 {
			break
		}
	}
	return picks
}

// QueueCollectionImages adds the picked images to the Download Queue for the media server collection.
// They're saved once applied, so Auto Download keeps them up to date.
func QueueCollectionImages(ctx context.Context, collection models.CollectionItem, collectionID string, picks []CollectionImagesPick, source string) (queued int, Err logging.LogErrorInfo) {
	collection.MediaItems = nil
	for _, pick := range picks {
		set := pick.Set
		images := &models.QueuedCollectionImages{Collection: collection, Images: pick.Images, Set: &set, CollectionID: collectionID}
		if Err = addToQueue(ctx, models.DBSavedItem{CollectionImages: images, Source: source}); Err.Message != "" {
			return queued, Err
		}
		queued++
	}
	return queued, logging.LogErrorInfo{}
}
