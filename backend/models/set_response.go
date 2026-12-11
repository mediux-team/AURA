package models

import "time"

type BaseMediuxItemInfo struct {
	TMDB_ID     string    `json:"tmdb_id"`      // TMDB ID of the item
	Type        string    `json:"type"`         // Item type (movie, show)
	DateUpdated time.Time `json:"date_updated"` // Last update for the Movie/Show info
	Status      string    `json:"status"`       // Status of the item (returning, ended, etc.)
	Title       string    `json:"title"`        // Title of the item
	Tagline     string    `json:"tagline"`      // Tagline of the item
	ReleaseDate string    `json:"release_date"` // Release date of the item
	TvdbID      string    `json:"tvdb_id"`      // TVDB ID (for shows)
	ImdbID      string    `json:"imdb_id"`      // IMDB ID of the item
	TraktID     string    `json:"trakt_id"`     // Trakt ID of the item
	PosterURL   string    `json:"poster_url"`   // The item's own poster on MediUX
	BackdropURL string    `json:"backdrop_url"` // The item's own backdrop on MediUX
	AccentColor string    `json:"accent_color"` // MediUX's accent colour from the item's backdrop, as #rrggbb, empty when it has none
}

type BaseSetInfo struct {
	ID            string    `json:"id"`             // Set ID
	Title         string    `json:"title"`          // Set Title
	Type          string    `json:"type"`           // Set Type (movie, show, collection, boxset)
	Creator       string    `json:"creator"`        // Creator of the set
	DateCreated   time.Time `json:"date_created"`   // Creation date
	DateUpdated   time.Time `json:"date_updated"`   // Last updated date
	DownloadCount int       `json:"download_count"` // How many times the set was downloaded on MediUX
}

type ImageFile struct {
	ID            string    `json:"id"`                       // Unique asset ID for the poster file
	Type          string    `json:"type"`                     // (poster, backdrop, seasonPoster, specialSeasonPoster, titlecard)
	Modified      time.Time `json:"modified"`                 // Last modified date
	FileSize      int64     `json:"file_size"`                // Size of the file in bytes
	Extension     string    `json:"extension,omitempty"`      // File extension of the original, like jpg
	Width         int       `json:"width,omitempty"`          // Size of the original in pixels, 0 when unknown
	Height        int       `json:"height,omitempty"`         //
	OriginalURL   string    `json:"original_url,omitempty"`   // The full quality image on MediUX, empty when its file type isn't known
	Src           string    `json:"src"`                      // Source URL (ID+Date - calculated by MediUX API)
	Blurhash      string    `json:"blurhash"`                 // Blurhash string for preview
	Language      string    `json:"language"`                 // Language Name
	ItemTMDB_ID   string    `json:"item_tmdb_id"`             // TMDB ID of the parent item
	Title         string    `json:"title,omitempty"`          // Present for Titlecards
	SeasonNumber  *int      `json:"season_number,omitempty"`  // Present for Season Posters and Titlecards
	EpisodeNumber *int      `json:"episode_number,omitempty"` // Present for Titlecards

}

type SetRef struct {
	PosterSet
	ItemIDs      []string `json:"item_ids"`                // IDs of items in the set
	CollectionID string   `json:"collection_id,omitempty"` // For a collection set, its TMDB collection
	// For a collection set, its collection images that are saved, for the Saved badge
	SavedCollectionTypes []string        `json:"saved_collection_types,omitempty"`
	Collection           *CollectionItem `json:"collection,omitempty"`     // For a collection set, the media server collection its collection images apply to
	NewCollection        *NewCollection  `json:"new_collection,omitempty"` // For a collection set with no media server collection, the one aura can create
	// For a collection set, every media server collection its collection images can apply to, best first
	CollectionOptions []CollectionItem `json:"collection_options,omitempty"`
	// For a collection set, the library's movies each of those collections doesn't have, by rating key. aura adds them when the
	// collection images are downloaded to it. Only the collections for the TMDB collection, not a bigger one like a box set.
	CollectionMissingMovies map[string][]NewCollectionMovie `json:"collection_missing_movies,omitempty"`
}

// NewCollection is a media server collection aura can create for a TMDB collection, with the library's movies from it
type NewCollection struct {
	TMDB_ID      string               `json:"tmdb_id"` // The TMDB collection
	Title        string               `json:"title"`
	LibraryTitle string               `json:"library_title"`
	Movies       []NewCollectionMovie `json:"movies"`
}

// NewCollectionMovie is a movie a new collection would have
type NewCollectionMovie struct {
	TMDB_ID   string `json:"tmdb_id"`
	RatingKey string `json:"rating_key"`
	Title     string `json:"title"`
	Year      int    `json:"year"`
}

type BoxsetRef struct {
	BaseSetInfo
	SetIDs map[string][]string `json:"set_ids"` // IDs of sets (show, movie, collection) in this boxset
}

type IncludedItem struct {
	MediuxInfo BaseMediuxItemInfo `json:"mediux_info"` // MediUX item info
	MediaItem  MediaItem          `json:"media_item"`  // Full media item info from aura
}

type PosterSetsResponse struct {
	Sets          []SetRef                `json:"sets"`           // List of sets
	IncludedItems map[string]IncludedItem `json:"included_items"` // Map of included items by TMDB ID
}

type CreatorSetsResponse struct {
	ShowSets       []SetRef                `json:"show_sets"`       // List of show sets
	MovieSets      []SetRef                `json:"movie_sets"`      // List of movie sets
	CollectionSets []SetRef                `json:"collection_sets"` // List of collection sets
	Boxsets        []BoxsetRef             `json:"boxsets"`         // List of boxsets
	IncludedItems  map[string]IncludedItem `json:"included_items"`  // Map of included items by TMDB ID
}
