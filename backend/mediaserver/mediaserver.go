package mediaserver

import (
	"aura/config"
	"aura/logging"
	"aura/mediaserver/ej"
	"aura/mediaserver/plex"
	"aura/mediaserver/silo"
	"aura/models"
	"context"
	"fmt"
)

type MediaServerInterface interface {
	// Test Connection (returns the Server Version if connection is successful)
	TestConnection(ctx context.Context, msConfig config.Config_MediaServer) (connectionOk bool, serverName string, serverVersion string, Err logging.LogErrorInfo)

	// Get Admin User (this is for Emby/Jellyfin/Silo)
	GetAdminUser(ctx context.Context, msConfig config.Config_MediaServer) (userID string, Err logging.LogErrorInfo)

	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	// Get a list of all library sections
	GetLibrarySections(ctx context.Context, msConfig config.Config_MediaServer) (sections []models.LibrarySection, Err logging.LogErrorInfo)

	// Get full details about a specific library section
	GetLibrarySectionDetails(ctx context.Context, library *models.LibrarySection) (found bool, Err logging.LogErrorInfo)

	// Get items in a specific library section, the section's total and how many entries were sent
	GetLibrarySectionItems(ctx context.Context, section models.LibrarySection, sectionStartIndex string, limit string) (items []models.MediaItem, totalSize int, fetched int, Err logging.LogErrorInfo)

	// Get items in a specific library section, newest first
	GetNewestLibrarySectionItems(ctx context.Context, section models.LibrarySection, sectionStartIndex string, limit string) (items []models.MediaItem, totalSize int, fetched int, Err logging.LogErrorInfo)

	// Get Movie Collections for a specific library section
	GetMovieCollections(ctx context.Context, section models.LibrarySection) (collections []models.CollectionItem, Err logging.LogErrorInfo)

	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	// Get the image for a specific media item
	GetMediaItemImage(ctx context.Context, item *models.MediaItem, imageRatingKey string, imageType string) (imageData []byte, Err logging.LogErrorInfo)

	// Get the image for a specific media item
	GetCollectionItemImage(ctx context.Context, item *models.CollectionItem, imageType string) (imageData []byte, Err logging.LogErrorInfo)

	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	// Get a collection's children items
	GetMovieCollectionChildrenItems(ctx context.Context, collection *models.CollectionItem) (Err logging.LogErrorInfo)

	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	// Get full details about a specific media item
	GetMediaItemDetails(ctx context.Context, item *models.MediaItem) (found bool, Err logging.LogErrorInfo)

	// The item's page in the media server's web app
	ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo)

	// The collection's page in the media server's web app
	CollectionPageURL(ctx context.Context, collection models.CollectionItem) (string, logging.LogErrorInfo)

	// Refresh the metadata for a specific media item
	RefreshMediaItemMetadata(ctx context.Context, item *models.MediaItem, refreshRatingKey string, updateImage bool) (Err logging.LogErrorInfo)

	// Handle Labels (Plex Exclusive)
	AddLabelToMediaItem(ctx context.Context, item models.MediaItem, selectedTypes models.SelectedTypes, posterApplied bool) (Err logging.LogErrorInfo)

	// Rate a specific media item (Plex and Silo)
	RateMediaItem(ctx context.Context, item *models.MediaItem, rating float64) (Err logging.LogErrorInfo)

	///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	// Download an image for a specific Media Item
	DownloadApplyImageToMediaItem(ctx context.Context, item *models.MediaItem, imageFile models.ImageFile) (Err logging.LogErrorInfo)

	// Apply a collection image to a specific Collection Item
	ApplyCollectionImage(ctx context.Context, collectionItem *models.CollectionItem, imageFile models.ImageFile) (Err logging.LogErrorInfo)

	// Create a collection in a movie library with the movies, tmdbID is the TMDB collection it's for, overview is its description
	CreateMovieCollection(ctx context.Context, library models.LibrarySection, title string, tmdbID string, overview string, items []models.MediaItem) (collection models.CollectionItem, Err logging.LogErrorInfo)

	// Set a collection's description
	SetCollectionSummary(ctx context.Context, collection models.CollectionItem, summary string) (Err logging.LogErrorInfo)

	// Add movies to a collection
	AddToMovieCollection(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) (Err logging.LogErrorInfo)
}

func resolveMediaServerConfig(ms *config.Config_MediaServer) *config.Config_MediaServer {
	if ms == nil {
		return &config.Current.MediaServer
	}
	return ms
}

func NewMediaServerClient(mediaServerConfig *config.Config_MediaServer) (MediaServerInterface, logging.LogErrorInfo) {
	cfg := resolveMediaServerConfig(mediaServerConfig)

	switch cfg.Type {
	case "Plex":
		return &plex.Plex{Config: *cfg}, logging.LogErrorInfo{}
	case "Jellyfin", "Emby":
		return &ej.EJ{Config: *cfg}, logging.LogErrorInfo{}
	case "Silo":
		return &silo.Silo{Config: *cfg}, logging.LogErrorInfo{}
	default:
		return nil, logging.LogErrorInfo{
			Message: fmt.Sprintf("unsupported media server type: %s", cfg.Type),
		}
	}
}

func TestConnection(ctx context.Context, mediaServerConfig *config.Config_MediaServer) (connectionOk bool, serverName string, serverVersion string, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(mediaServerConfig)
	if Err.Message != "" {
		return false, "", "", Err
	}
	return msClient.TestConnection(ctx, *mediaServerConfig)
}

func GetAdminUser(ctx context.Context, mediaServerConfig *config.Config_MediaServer) (userID string, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(mediaServerConfig)
	if Err.Message != "" {
		return "", Err
	}
	return msClient.GetAdminUser(ctx, *mediaServerConfig)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func GetLibrarySections(ctx context.Context, mediaServerConfig *config.Config_MediaServer) (sections []models.LibrarySection, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(mediaServerConfig)
	if Err.Message != "" {
		return nil, Err
	}
	return msClient.GetLibrarySections(ctx, *mediaServerConfig)
}

func GetLibrarySectionDetails(ctx context.Context, library *models.LibrarySection) (found bool, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return false, Err
	}
	return msClient.GetLibrarySectionDetails(ctx, library)
}

func GetMovieCollections(ctx context.Context, section models.LibrarySection) (collections []models.CollectionItem, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return nil, Err
	}
	return msClient.GetMovieCollections(ctx, section)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func GetMediaItemImage(ctx context.Context, item *models.MediaItem, imageRatingKey string, imageType string) (imageData []byte, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return nil, Err
	}
	return msClient.GetMediaItemImage(ctx, item, imageRatingKey, imageType)
}

func GetCollectionItemImage(ctx context.Context, item *models.CollectionItem, imageType string) (imageData []byte, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return nil, Err
	}
	return msClient.GetCollectionItemImage(ctx, item, imageType)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func GetCollectionChildrenItems(ctx context.Context, collection *models.CollectionItem) (Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.GetMovieCollectionChildrenItems(ctx, collection)
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

func GetMediaItemDetails(ctx context.Context, item *models.MediaItem) (found bool, Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return false, Err
	}
	return msClient.GetMediaItemDetails(ctx, item)
}

func RefreshMediaItemMetadata(ctx context.Context, item *models.MediaItem, refreshRatingKey string, updateImage bool) (Err logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.RefreshMediaItemMetadata(ctx, item, refreshRatingKey, updateImage)
}

// AddLabelToMediaItem adds labels on every Plex media server. posterApplied is whether the job applied the item's poster, for the Overlay label.
func AddLabelToMediaItem(ctx context.Context, item models.MediaItem, selectedTypes models.SelectedTypes, posterApplied bool) (Err logging.LogErrorInfo) {
	if len(config.Current.LabelsAndTags.Applications) == 0 {
		return logging.LogErrorInfo{}
	}
	if config.Current.MediaServer.Type == "Plex" {
		msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
		if Err.Message != "" {
			return Err
		}
		Err = msClient.AddLabelToMediaItem(ctx, item, selectedTypes, posterApplied)
		if Err.Message != "" {
			return Err
		}
	}

	applyToOtherMediaServers(ctx, item, "labels", isPlex, func(ctx context.Context, msClient MediaServerInterface, otherItem *models.MediaItem) logging.LogErrorInfo {
		return msClient.AddLabelToMediaItem(ctx, *otherItem, selectedTypes, posterApplied)
	})
	return logging.LogErrorInfo{}
}

// RateMediaItem rates the item on every Plex and Silo media server
func RateMediaItem(ctx context.Context, item *models.MediaItem, rating float64) (Err logging.LogErrorInfo) {
	if supportsRating(config.Current.MediaServer) {
		msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
		if Err.Message != "" {
			return Err
		}
		Err = msClient.RateMediaItem(ctx, item, rating)
		if Err.Message != "" {
			return Err
		}
	}

	applyToOtherMediaServers(ctx, *item, "the rating", supportsRating, func(ctx context.Context, msClient MediaServerInterface, otherItem *models.MediaItem) logging.LogErrorInfo {
		return msClient.RateMediaItem(ctx, otherItem, rating)
	})
	return logging.LogErrorInfo{}
}

func isPlex(server config.Config_MediaServer) bool {
	return server.Type == "Plex"
}

func supportsRating(server config.Config_MediaServer) bool {
	return server.Type == "Plex" || server.Type == "Silo"
}

///////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// DownloadApplyImageToMediaItem applies an image on every media server, once a download slot is free
func DownloadApplyImageToMediaItem(ctx context.Context, item *models.MediaItem, imageFile models.ImageFile) (Err logging.LogErrorInfo) {
	return withDownloadSlot(ctx, func() logging.LogErrorInfo {
		return downloadApplyImageToMediaItem(ctx, item, imageFile)
	})
}

func downloadApplyImageToMediaItem(ctx context.Context, item *models.MediaItem, imageFile models.ImageFile) (Err logging.LogErrorInfo) {
	Err = DownloadApplyImageToMainMediaServer(ctx, item, imageFile)
	if Err.Message != "" {
		return Err
	}

	applyToOtherMediaServers(ctx, *item, fmt.Sprintf("the %s image", imageFile.Type), nil, func(ctx context.Context, msClient MediaServerInterface, otherItem *models.MediaItem) logging.LogErrorInfo {
		return msClient.DownloadApplyImageToMediaItem(ctx, otherItem, imageFile)
	})
	return logging.LogErrorInfo{}
}

// BeforeApplyImage runs before each image is applied, set by the test sandbox in dev builds
var BeforeApplyImage func(ctx context.Context, item models.MediaItem, image models.ImageFile) logging.LogErrorInfo

// DownloadApplyImageToMainMediaServer applies an image on the main media server only
func DownloadApplyImageToMainMediaServer(ctx context.Context, item *models.MediaItem, imageFile models.ImageFile) (Err logging.LogErrorInfo) {
	if BeforeApplyImage != nil {
		if Err := BeforeApplyImage(ctx, *item, imageFile); Err.Message != "" {
			return Err
		}
	}
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.DownloadApplyImageToMediaItem(ctx, item, imageFile)
}

// ApplyCollectionImage applies a collection image on the main media server, once a download slot is free
// SetCollectionSummary sets a collection's description on the main media server
func SetCollectionSummary(ctx context.Context, collection models.CollectionItem, summary string) logging.LogErrorInfo {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.SetCollectionSummary(ctx, collection, summary)
}

// CreateMovieCollection creates a collection on the main media server, tmdbID is the TMDB collection it's for, overview is its description
func CreateMovieCollection(ctx context.Context, library models.LibrarySection, title string, tmdbID string, overview string, items []models.MediaItem) (models.CollectionItem, logging.LogErrorInfo) {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return models.CollectionItem{}, Err
	}
	return msClient.CreateMovieCollection(ctx, library, title, tmdbID, overview, items)
}

// AddToMovieCollection adds movies to a collection on the main media server
func AddToMovieCollection(ctx context.Context, collection models.CollectionItem, items []models.MediaItem) logging.LogErrorInfo {
	msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
	if Err.Message != "" {
		return Err
	}
	return msClient.AddToMovieCollection(ctx, collection, items)
}

func ApplyCollectionImage(ctx context.Context, collectionItem *models.CollectionItem, imageFile models.ImageFile) (Err logging.LogErrorInfo) {
	return withDownloadSlot(ctx, func() logging.LogErrorInfo {
		msClient, Err := NewMediaServerClient(&config.Current.MediaServer)
		if Err.Message != "" {
			return Err
		}
		return msClient.ApplyCollectionImage(ctx, collectionItem, imageFile)
	})
}
