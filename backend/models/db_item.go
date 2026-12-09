package models

import (
	"fmt"
	"time"
)

// What is used to save a record into the database
// This contains the MediaItem details, as well as an array of PosterSets that are associated with it
type DBSavedItem struct {
	MediaItem  MediaItem           `json:"media_item"`
	PosterSets []DBPosterSetDetail `json:"poster_sets,omitempty"`
	Source     string              `json:"source,omitempty"` // What added it to the Download Queue, empty when it was the user
	// Saved sets of the item this replaces, they're removed once the new sets are saved
	ReplaceSetIDs []string `json:"replace_set_ids,omitempty"`
	// A collection's own poster and backdrop, applied to the media server collection after the sets. They aren't saved.
	CollectionImages *QueuedCollectionImages `json:"collection_images,omitempty"`
	// Set when the job retries a failed download, Source is still what added the download
	Retry *RetryInfo `json:"retry,omitempty"`
}

// RetryInfo is which retry of a failed download a job is
type RetryInfo struct {
	Number int  `json:"number"` // 1 for the first retry
	Manual bool `json:"manual"` // Retry on the Failed tab, otherwise automatic
}

// Label is the retry's part of the From line, like "Retry 1 of 3"
func (r RetryInfo) Label(retries int) string {
	if r.Manual {
		return "Retried from the Failed tab"
	}
	return fmt.Sprintf("Retry %d of %d", r.Number, retries)
}

// QueuedCollectionImages are a collection's own images, and the media server collection they apply to
type QueuedCollectionImages struct {
	Collection CollectionItem `json:"collection"`
	Images     []ImageFile    `json:"images"`
	Set        *BaseSetInfo   `json:"set,omitempty"` // The set the images are from, for the statistics
	// The TMDB collection, to save the images. Empty for jobs queued before it was sent.
	CollectionID string `json:"collection_id,omitempty"`
	// Why each image is downloaded, when Auto Download updates a saved collection
	OnlyImages []QueuedImage `json:"only_images,omitempty"`
}

// HasCollectionImages reports whether the item has collection images to apply
func (item DBSavedItem) HasCollectionImages() bool {
	return item.CollectionImages != nil && len(item.CollectionImages.Images) > 0
}

// IsCollectionOnly reports whether the item only has collection images to apply, and no sets
func (item DBSavedItem) IsCollectionOnly() bool {
	return len(item.PosterSets) == 0 && item.HasCollectionImages()
}

// QueueEntry returns the TMDB ID, library, edition and title the Download Queue lists the item by.
// An item with only collection images is listed by its collection.
func (item DBSavedItem) QueueEntry() (tmdbID, libraryTitle, edition, title string) {
	if item.IsCollectionOnly() {
		collection := item.CollectionImages.Collection
		return collection.TMDB_ID, collection.LibraryTitle, "", collection.Title
	}
	return item.MediaItem.TMDB_ID, item.MediaItem.LibraryTitle, item.MediaItem.Edition, item.MediaItem.Title
}

// WithSetImageTypes returns the item with each set's selected types limited to the image types the set can have
func (item DBSavedItem) WithSetImageTypes() DBSavedItem {
	sets := make([]DBPosterSetDetail, len(item.PosterSets))
	for i, set := range item.PosterSets {
		set.SelectedTypes = set.SelectedTypes.ForSetType(set.Type)
		sets[i] = set
	}
	item.PosterSets = sets
	return item
}

// The sources of Download Queue items that the user didn't add
const (
	SourceFavoriteCreatorsNewItem       = "favorite_creators_new_item"       // A new item, from a favorite creator
	SourceFavoriteCreatorsAllItems      = "favorite_creators_all_items"      // Run for All Items, from a favorite creator
	SourceFavoriteCreatorsNewCollection = "favorite_creators_new_collection" // A collection created from Collections to Create, from a favorite creator
	SourceSiloPlugin                    = "silo_plugin"                      // Silo used an image from the aura plugin
	SourceAutoUpgrade                   = "auto_upgrade"                     // A higher ranked favorite creator's set replaces a saved set
	SourceManualUpgrade                 = "manual_upgrade"                   // Upgrade to Favorite Creators on the Saved Items page
)

// PosterSetDetail groups poster set details per media item.
type DBPosterSetDetail struct {
	PosterSet
	LastDownloaded            time.Time     `json:"last_downloaded"`
	SelectedTypes             SelectedTypes `json:"selected_types"`
	AutoDownload              bool          `json:"auto_download"`
	AutoAddNewCollectionItems bool          `json:"auto_add_new_collection_items"`
	NoAutoUpgrade             bool          `json:"no_auto_upgrade"`         // Keep this set, Automatically Upgrade Sets doesn't replace it
	ToDelete                  bool          `json:"to_delete"`               // Flag to indicate if the poster set should be deleted (Not used in DB)
	OnlyImages                []QueuedImage `json:"only_images,omitempty"`   // The images a Download Queue job downloads, when it updates only some of the set (Not used in DB)
	Upgrades                  []TypeUpgrade `json:"upgrades,omitempty"`      // Why an upgrade gave this set each of its types (Not used in DB)
	RemovedSets               []string      `json:"removed_sets,omitempty"`  // The creators of the saved sets an upgrade removes, as they have no types left (Not used in DB)
	FavoritePick              *FavoritePick `json:"favorite_pick,omitempty"` // Why the favorite creators run picked this set (Not used in DB)
	SiloPick                  *SiloPick     `json:"silo_pick,omitempty"`     // The image Silo used from this set through the aura plugin (Not used in DB)
}

// SiloPick is the image Silo used from a set through the aura plugin, and how
type SiloPick struct {
	Image    ImageFile `json:"image"`               // Its type, season and episode
	Refresh  bool      `json:"refresh,omitempty"`   // Silo picked it on a refresh, otherwise you picked it in Silo
	WholeSet bool      `json:"whole_set,omitempty"` // The set was saved with the Download Defaults too
}

// FavoritePick is why the favorite creators run picked a set for an item without a saved set
type FavoritePick struct {
	Followed bool   `json:"followed,omitempty"`  // The creator is one you follow on MediUX, not one you ranked
	FillsFor string `json:"fills_for,omitempty"` // The creator of the item's first set, when this set has the types theirs doesn't
}

// TypeUpgrade is an image type an upgrade moved to a set, or added when the item didn't have it
type TypeUpgrade struct {
	Type         string `json:"type"`
	FromCreator  string `json:"from_creator,omitempty"`  // Empty when the item didn't have the type
	FromFavorite bool   `json:"from_favorite,omitempty"` // Whether FromCreator is a favorite creator, who ranks lower
	TypeList     bool   `json:"type_list,omitempty"`     // Whether the type's own favorite creator list ranked them
}

// QueuedImage is one of a set's images for a Download Queue job to download, and why
type QueuedImage struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	ReasonTitle string   `json:"reason_title,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	Changes     []string `json:"changes,omitempty"` // What changed on the media server, like "file path", for the notification
}

// Downloads reports whether a Download Queue job downloads the image, which is every image unless OnlyImages lists some
func (d DBPosterSetDetail) Downloads(image ImageFile) bool {
	if len(d.OnlyImages) == 0 {
		return true
	}
	_, ok := d.QueuedImage(image)
	return ok
}

// QueuedImage is the image as OnlyImages lists it, with why it's downloaded
func (d DBPosterSetDetail) QueuedImage(image ImageFile) (QueuedImage, bool) {
	for _, queued := range d.OnlyImages {
		if queued.ID == image.ID && queued.Type == image.Type {
			return queued, true
		}
	}
	return QueuedImage{}, false
}

type PosterSet struct {
	BaseSetInfo
	Images []ImageFile `json:"images"`
}

type DBFilter struct {
	ItemTMDB_ID       string   `json:"item_tmdb_id"`
	ItemLibraryTitle  string   `json:"item_library_title"`
	ItemYear          int      `json:"item_year"`
	ItemTitle         string   `json:"item_title"`
	SetID             string   `json:"set_id"`
	LibraryTitles     []string `json:"library_titles"`
	ImageTypes        []string `json:"image_types"`
	Autodownload      string   `json:"autodownload"`
	MultiSetOnly      bool     `json:"multiset_only"`
	Creators          []string `json:"creators"`
	MediaItemOnServer string   `json:"media_item_on_server"`
	ItemsPerPage      int      `json:"items_per_page"`
	PageNumber        int      `json:"page_number"`
	SortOption        string   `json:"sort_option"`
	SortOrder         string   `json:"sort_order"`
}
