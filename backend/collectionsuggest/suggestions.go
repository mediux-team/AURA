// Package collectionsuggest finds the TMDB collections that the main media server's movie libraries could have a
// collection for, and creates the ones picked. Both run as background tasks.
package collectionsuggest

import (
	"aura/cache"
	"aura/models"
	"aura/tasks"
	"cmp"
	"slices"
	"strings"
	"sync"
	"time"
)

// MinMovies is the fewest of a TMDB collection's movies a library needs for the collection to be suggested
const MinMovies = 2

// Suggestion is a collection a library could have, for a TMDB collection with sets on MediUX
type Suggestion struct {
	TMDB_ID      string                      `json:"tmdb_id"` // The TMDB collection
	Title        string                      `json:"title"`
	LibraryTitle string                      `json:"library_title"`
	Movies       []models.NewCollectionMovie `json:"movies"`           // The library's movies from it, the collection is created with them
	MovieCount   int                         `json:"movie_count"`      // How many movies the TMDB collection has
	SetCount     int                         `json:"set_count"`        // How many sets MediUX has for it
	Images       []FavoriteImages            `json:"images,omitempty"` // The images from your favorite creators, from the scan
	Poster       *models.ImageFile           `json:"poster,omitempty"` // The favorite creator's collection poster, for a preview
	movieIDs     []string                    // The TMDB collection's movies
}

// FavoriteImages are the collection images a favorite creator's set has for a suggestion
type FavoriteImages struct {
	Creator  string   `json:"creator"`
	SetID    string   `json:"set_id"`
	SetTitle string   `json:"set_title"`
	Types    []string `json:"types"` // collection_poster, collection_backdrop
}

// Suggestions are the collections the last scan found that the libraries still don't have
type Suggestions struct {
	ScannedAt     *time.Time   `json:"scanned_at,omitempty"` // When the last scan finished, none before the first
	MoviesChecked int          `json:"movies_checked"`       // How many movies the last scan checked
	Scan          *tasks.Task  `json:"scan,omitempty"`       // The scan running now
	Suggestions   []Suggestion `json:"suggestions"`
}

// The last scan's suggestions, kept until the next scan or a restart
var store struct {
	sync.Mutex
	scannedAt     *time.Time
	moviesChecked int
	suggestions   []Suggestion
}

// Get returns the suggestions the libraries still don't have a collection for, most movies first
func Get() Suggestions {
	store.Lock()
	result := Suggestions{ScannedAt: store.scannedAt, MoviesChecked: store.moviesChecked, Suggestions: []Suggestion{}}
	for _, s := range store.suggestions {
		if stillMissing(s) {
			result.Suggestions = append(result.Suggestions, s)
		}
	}
	store.Unlock()
	if task, running := tasks.Running(tasks.KindCollectionSuggestions); running {
		result.Scan = &task
	}
	return result
}

// keep replaces the suggestions with a scan's
func keep(suggestions []Suggestion, moviesChecked int) {
	slices.SortFunc(suggestions, func(a, b Suggestion) int {
		return cmp.Or(cmp.Compare(len(b.Movies), len(a.Movies)), strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)),
			strings.Compare(a.LibraryTitle, b.LibraryTitle))
	})
	now := time.Now()
	store.Lock()
	defer store.Unlock()
	store.scannedAt, store.moviesChecked, store.suggestions = &now, moviesChecked, suggestions
}

// find returns a kept suggestion
func find(tmdbID, libraryTitle string) (Suggestion, bool) {
	store.Lock()
	defer store.Unlock()
	for _, s := range store.suggestions {
		if s.TMDB_ID == tmdbID && s.LibraryTitle == libraryTitle {
			return s, true
		}
	}
	return Suggestion{}, false
}

// remove drops a suggestion once its collection is there
func remove(tmdbID, libraryTitle string) {
	store.Lock()
	defer store.Unlock()
	store.suggestions = slices.DeleteFunc(store.suggestions, func(s Suggestion) bool {
		return s.TMDB_ID == tmdbID && s.LibraryTitle == libraryTitle
	})
}

// stillMissing is whether the library still has no collection that matches the suggestion
func stillMissing(s Suggestion) bool {
	for _, movie := range s.Movies {
		if cache.CollectionsStore.HasMatchInLibrary(s.TMDB_ID, s.Title, s.LibraryTitle, movie.TMDB_ID, s.movieIDs) {
			return false
		}
	}
	return true
}
