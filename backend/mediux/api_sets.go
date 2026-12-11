package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"strconv"
	"time"
)

// apiSet is a Show, Movie or Collection Set from the MediUX API
type apiSet struct {
	Kind          string           `json:"kind"`
	ID            int              `json:"id"`
	Title         string           `json:"title"`
	Creator       apiCreator       `json:"creator"`
	Language      string           `json:"language"`
	Edition       string           `json:"edition"`
	DownloadCount int              `json:"downloadCount"`
	CreatedAt     time.Time        `json:"createdAt"`
	UpdatedAt     time.Time        `json:"updatedAt"`
	Show          *apiTitleArtwork `json:"show"`
	Movie         *apiTitleArtwork `json:"movie"`
	Collection    *apiTitleArtwork `json:"collection"`
}

type apiCreator struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

// apiTitleArtwork is a show, movie or collection in a Set, with the Set's images for it
type apiTitleArtwork struct {
	ID       int               `json:"id"`
	Title    string            `json:"title"`
	Year     int               `json:"year"`
	Poster   *apiImage         `json:"poster"`
	Backdrop *apiImage         `json:"backdrop"`
	Seasons  []apiSeason       `json:"seasons"`
	Movies   []apiTitleArtwork `json:"movies"`
}

type apiSeason struct {
	ID           int          `json:"id"`
	SeasonNumber int          `json:"seasonNumber"`
	Poster       *apiImage    `json:"poster"`
	Episodes     []apiEpisode `json:"episodes"`
}

type apiEpisode struct {
	ID            int       `json:"id"`
	EpisodeNumber int       `json:"episodeNumber"`
	Title         string    `json:"title"`
	Titlecard     *apiImage `json:"titlecard"`
}

type apiImage struct {
	ID        string    `json:"id"`
	Extension string    `json:"extension"`
	Language  string    `json:"language"`
	FileSize  int64     `json:"fileSize"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	UpdatedAt time.Time `json:"updatedAt"`
	// A title's own backdrop has MediUX's accent colour for it, from its BEAM engine
	Accent *struct {
		Color string `json:"color"`
	} `json:"accent"`
}

// getAPISet reads a Set by its ID, family is show-set, movie-set or collection-set
func getAPISet(ctx context.Context, family, setID string) (set apiSet, Err logging.LogErrorInfo) {
	if _, err := strconv.Atoi(setID); err != nil {
		return set, logging.LogErrorInfo{Message: fmt.Sprintf("'%s' isn't a MediUX set ID", setID)}
	}
	_, Err = getAPI(ctx, "/"+family+"/"+setID, &set, nil)
	return set, Err
}

// setInfo is a Set's info for aura
func setInfo(set apiSet, setType string, entity *apiTitleArtwork) models.BaseSetInfo {
	return models.BaseSetInfo{
		ID:            strconv.Itoa(set.ID),
		Title:         setTitle(set, entity),
		Type:          setType,
		Creator:       set.Creator.Username,
		DateCreated:   set.CreatedAt,
		DateUpdated:   set.UpdatedAt,
		DownloadCount: set.DownloadCount,
	}
}

// setTitle names an untitled Set after its show, movie or collection, like MediUX used to
func setTitle(set apiSet, entity *apiTitleArtwork) string {
	if set.Title != fmt.Sprintf("Set #%d", set.ID) || entity == nil || entity.Title == "" {
		return set.Title
	}
	if set.Kind == "collectionSet" || entity.Year == 0 {
		return entity.Title + " Set"
	}
	return fmt.Sprintf("%s (%d) Set", entity.Title, entity.Year)
}

// itemInfo is a show or movie's info for aura, the Set only has its title and year
func itemInfo(entity apiTitleArtwork, itemType string) models.BaseMediuxItemInfo {
	info := models.BaseMediuxItemInfo{
		TMDB_ID: strconv.Itoa(entity.ID),
		Type:    itemType,
		Title:   entity.Title,
	}
	if entity.Year != 0 {
		info.ReleaseDate = strconv.Itoa(entity.Year)
	}
	return info
}

// imageFile is a Set image for aura, nil when the slot is empty
func imageFile(ctx context.Context, image *apiImage, imageType string, tmdbID int) *models.ImageFile {
	if image == nil || image.ID == "" {
		return nil
	}
	return &models.ImageFile{
		ID:          image.ID,
		Type:        imageType,
		Modified:    image.UpdatedAt,
		FileSize:    image.FileSize,
		Extension:   image.Extension,
		Width:       image.Width,
		Height:      image.Height,
		Language:    languageName(ctx, image.Language),
		ItemTMDB_ID: strconv.Itoa(tmdbID),
		OriginalURL: originalImageURL(image.ID, image.Extension),
	}
}

// showImages are a show's poster, backdrop, season posters and titlecards
func showImages(ctx context.Context, show apiTitleArtwork) []models.ImageFile {
	images := []models.ImageFile{}
	if img := imageFile(ctx, show.Poster, "poster", show.ID); img != nil {
		images = append(images, *img)
	}
	if img := imageFile(ctx, show.Backdrop, "backdrop", show.ID); img != nil {
		images = append(images, *img)
	}
	for _, season := range show.Seasons {
		if img := imageFile(ctx, season.Poster, "season_poster", show.ID); img != nil {
			seasonNumber := season.SeasonNumber
			img.SeasonNumber = &seasonNumber
			images = append(images, *img)
		}
	}
	for _, season := range show.Seasons {
		for _, episode := range season.Episodes {
			if img := imageFile(ctx, episode.Titlecard, "titlecard", show.ID); img != nil {
				seasonNumber, episodeNumber := season.SeasonNumber, episode.EpisodeNumber
				img.SeasonNumber = &seasonNumber
				img.EpisodeNumber = &episodeNumber
				img.Title = episode.Title
				images = append(images, *img)
			}
		}
	}
	return images
}

// movieImages are a movie's poster and backdrop
func movieImages(ctx context.Context, movie apiTitleArtwork) []models.ImageFile {
	images := []models.ImageFile{}
	if img := imageFile(ctx, movie.Poster, "poster", movie.ID); img != nil {
		images = append(images, *img)
	}
	if img := imageFile(ctx, movie.Backdrop, "backdrop", movie.ID); img != nil {
		images = append(images, *img)
	}
	return images
}
