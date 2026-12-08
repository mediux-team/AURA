package utils

import (
	"aura/models"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

var titleYearSuffixRe = regexp.MustCompile(`\s*\((\d{4})\)\s*$`)

// MediaItemInfo names an item for the logs, like "Star Wars (1977) · Movies". MediaItemIDs has its IDs.
func MediaItemInfo(item models.MediaItem) string {
	title, year := strings.TrimSpace(item.Title), item.Year

	// If title ends with "(YYYY)", pull that year and strip it from the title.
	if m := titleYearSuffixRe.FindStringSubmatch(title); len(m) == 2 {
		if y, err := strconv.Atoi(m[1]); err == nil {
			year = y
			title = strings.TrimSpace(titleYearSuffixRe.ReplaceAllString(title, ""))
		}
	}
	if title == "" {
		title = "<no title>"
	}
	if year > 0 {
		title = fmt.Sprintf("%s (%d)", title, year)
	}
	if item.LibraryTitle != "" {
		title += " · " + item.LibraryTitle
	}
	return title
}

// MediaItemIDs is an item's IDs, for a step's results
func MediaItemIDs(item models.MediaItem) map[string]any {
	ids := map[string]any{}
	if item.TMDB_ID != "" {
		ids["tmdb_id"] = item.TMDB_ID
	}
	if item.RatingKey != "" {
		ids["rating_key"] = item.RatingKey
	}
	return ids
}

func CollectionItemInfo(item models.CollectionItem) string {
	title := item.Title
	libraryTitle := item.LibraryTitle
	ratingKey := item.RatingKey

	if title == "" {
		title = "<no title>"
	}
	if libraryTitle == "" {
		libraryTitle = "<no library>"
	}
	if ratingKey == "" {
		ratingKey = "<no key>"
	}

	return fmt.Sprintf("%s · %s [Key: %s]",
		title, libraryTitle, ratingKey,
	)
}

// ImageLabel names an item's image for the logs, like "Star Wars (1977) - Movies - Poster"
func ImageLabel(title string, year int, library string, imageFile models.ImageFile) string {
	if m := titleYearSuffixRe.FindStringSubmatch(title); len(m) == 2 {
		title = strings.TrimSpace(titleYearSuffixRe.ReplaceAllString(title, ""))
		year, _ = strconv.Atoi(m[1])
	}
	parts := []string{title}
	if year > 0 {
		parts[0] = fmt.Sprintf("%s (%d)", title, year)
	}
	if library != "" {
		parts = append(parts, library)
	}
	return strings.Join(append(parts, ImageName(imageFile)), " - ")
}

// ImageName is an image's type for people, like "Poster" or "S01E02 Titlecard"
func ImageName(imageFile models.ImageFile) string {
	switch imageFile.Type {
	case "poster", "backdrop", "season_poster", "special_season_poster", "titlecard":
		return GetFileDownloadName("", imageFile)
	case "":
		return "Image"
	}
	words := strings.Fields(strings.ReplaceAll(imageFile.Type, "_", " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}

// LibraryPageOutcome says what a page of a library had, like "items 1-1000 of 3169, 998 kept"
func LibraryPageOutcome(start string, fetched, kept, total int) string {
	if fetched == 0 {
		return "no more items"
	}
	first, _ := strconv.Atoi(start)
	text := fmt.Sprintf("items %d-%d", first+1, first+fetched)
	if total > 0 {
		text += fmt.Sprintf(" of %d", total)
	}
	if kept != fetched {
		text += fmt.Sprintf(", %d kept", kept)
	}
	return text
}

// MediaItemContents says what was loaded for an item, like "3 seasons, 24 episodes" or a movie's file name
func MediaItemContents(item models.MediaItem) string {
	switch {
	case item.Series != nil:
		episodes := 0
		for _, season := range item.Series.Seasons {
			episodes += len(season.Episodes)
		}
		return fmt.Sprintf("%d seasons, %d episodes", len(item.Series.Seasons), episodes)
	case item.Movie != nil && item.Movie.File.Path != "":
		return path.Base(strings.ReplaceAll(item.Movie.File.Path, `\`, "/"))
	}
	return "found"
}
