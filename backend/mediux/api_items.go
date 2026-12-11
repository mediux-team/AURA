package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// How many Sets are read at once for one title
const setReadsAtOnce = 6

// apiSetSummary is a Set in a title's list of Sets
type apiSetSummary struct {
	ID            int        `json:"id"`
	Title         string     `json:"title"`
	Creator       apiCreator `json:"creator"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	DownloadCount int        `json:"downloadCount"`
}

// apiTitleInfo is a show or movie's details
type apiTitleInfo struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Year         int     `json:"year"`
	Status       string  `json:"status"`
	Tagline      *string `json:"tagline"`
	FirstAirDate string  `json:"firstAirDate"`
	ReleaseDate  string  `json:"releaseDate"`
	ExternalIDs  struct {
		IMDB  *string `json:"imdb"`
		TVDB  *string `json:"tvdb"`
		Trakt *string `json:"trakt"`
	} `json:"externalIds"`
	MetadataImages struct {
		Poster   *apiImage `json:"poster"`
		Backdrop *apiImage `json:"backdrop"`
	} `json:"metadataImages"`
	Collection *struct {
		ID     int `json:"id"`
		Movies []struct {
			ID          int    `json:"id"`
			Title       string `json:"title"`
			Year        int    `json:"year"`
			ReleaseDate string `json:"releaseDate"`
		} `json:"movies"`
	} `json:"collection"`
}

// forEachLimited runs fn for each index, at most limit at once
func forEachLimited(n, limit int, fn func(i int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, limit)
	for i := range n {
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			fn(i)
		}()
	}
	wg.Wait()
}

// getTitleInfo reads a show or movie's details, family is shows or movies
func getTitleInfo(ctx context.Context, family, tmdbID string) (info apiTitleInfo, Err logging.LogErrorInfo) {
	if _, err := strconv.Atoi(tmdbID); err != nil {
		return info, logging.LogErrorInfo{Message: "'" + tmdbID + "' isn't a TMDB ID"}
	}
	_, Err = getAPI(ctx, "/"+family+"/"+tmdbID, &info, nil)
	return info, Err
}

// getTitleSets lists a title's Sets, family is shows, movies or collections. A title MediUX doesn't have has none.
func getTitleSets(ctx context.Context, family, tmdbID string) (summaries []apiSetSummary, Err logging.LogErrorInfo) {
	if _, err := strconv.Atoi(tmdbID); err != nil {
		return nil, logging.LogErrorInfo{Message: "'" + tmdbID + "' isn't a TMDB ID"}
	}
	if hasNoSets(family, tmdbID) {
		_, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: Skipped GET /%s/%s/sets", family, tmdbID), logging.LevelTrace)
		logAction.AppendResult("reason", "no sets in the MediUX title index")
		logAction.Complete()
		return nil, logging.LogErrorInfo{}
	}
	status, Err := getAPI(ctx, "/"+family+"/"+tmdbID+"/sets", &summaries, nil)
	if status == http.StatusNotFound {
		return nil, logging.LogErrorInfo{}
	}
	return summaries, Err
}

// getSetBodies reads each Set in the list, a few at a time, in the list's order. Sets that are gone are left out.
func getSetBodies(ctx context.Context, family string, summaries []apiSetSummary) ([]apiSet, logging.LogErrorInfo) {
	bodies := make([]*apiSet, len(summaries))
	errs := make([]logging.LogErrorInfo, len(summaries))
	forEachLimited(len(summaries), setReadsAtOnce, func(i int) {
		var set apiSet
		status, Err := getAPI(ctx, "/"+family+"/"+strconv.Itoa(summaries[i].ID), &set, nil)
		switch {
		case status == http.StatusNotFound || status == http.StatusGone:
		case Err.Message != "":
			errs[i] = Err
		default:
			bodies[i] = &set
		}
	})

	sets := []apiSet{}
	for i, body := range bodies {
		if errs[i].Message != "" {
			return sets, errs[i]
		}
		if body != nil {
			sets = append(sets, *body)
		}
	}
	return sets, logging.LogErrorInfo{}
}

// titleItemInfo is a show or movie's details for aura
func titleItemInfo(info apiTitleInfo, itemType string) models.BaseMediuxItemInfo {
	itemInfo := models.BaseMediuxItemInfo{
		TMDB_ID:     strconv.Itoa(info.ID),
		Type:        itemType,
		Status:      statusName(info.Status),
		Title:       info.Title,
		ReleaseDate: info.ReleaseDate,
		TvdbID:      stringOrEmpty(info.ExternalIDs.TVDB),
		ImdbID:      stringOrEmpty(info.ExternalIDs.IMDB),
		TraktID:     stringOrEmpty(info.ExternalIDs.Trakt),
		Tagline:     stringOrEmpty(info.Tagline),
		PosterURL:   metadataImageURL(info.MetadataImages.Poster),
		BackdropURL: metadataImageURL(info.MetadataImages.Backdrop),
		AccentColor: accentColor(info.MetadataImages.Backdrop),
	}
	if itemType == "show" {
		itemInfo.ReleaseDate = info.FirstAirDate
	}
	return itemInfo
}

// metadataImageURL is a show or movie's own image on MediUX, empty when it has none
func metadataImageURL(image *apiImage) string {
	if image == nil || image.ID == "" || image.Extension == "" {
		return ""
	}
	return fillImageTemplate(imageTemplatesFor().Original, "metadata", "", image.ID, image.Extension)
}

// accentColor is the image's accent as #rrggbb, empty when it has none or it isn't a plain colour
func accentColor(image *apiImage) string {
	if image == nil || image.Accent == nil || !hexColor.MatchString(image.Accent.Color) {
		return ""
	}
	return strings.ToLower(image.Accent.Color)
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// statusName turns MediUX's status, like returningSeries, into words, like Returning Series
func statusName(status string) string {
	var b strings.Builder
	for i, r := range status {
		switch {
		case i == 0:
			b.WriteRune(unicode.ToUpper(r))
		case unicode.IsUpper(r):
			b.WriteRune(' ')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func stringOrEmpty(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// collectionImages are a collection Set's own poster and backdrop, which aren't for one of its movies
func collectionImages(ctx context.Context, collection apiTitleArtwork) []models.ImageFile {
	images := []models.ImageFile{}
	for _, image := range []struct {
		image     *apiImage
		imageType string
	}{{collection.Poster, "collection_poster"}, {collection.Backdrop, "collection_backdrop"}} {
		if img := imageFile(ctx, image.image, image.imageType, collection.ID); img != nil {
			img.ItemTMDB_ID = ""
			images = append(images, *img)
		}
	}
	return images
}
