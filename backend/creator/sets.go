package creator

import (
	"aura/cache"
	"aura/logging"
	"aura/mediux"
	"aura/models"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// A creator's sets are kept for a while, so MediUX isn't asked on every page
const setsMaxAge = 10 * time.Minute

type savedSets struct {
	sets      models.CreatorSetsResponse
	loaded    map[string]loadedSet           // Key: set type|set ID, the sets that got their images since
	items     map[string]models.IncludedItem // MediUX's info for the movies of those collection sets
	fetchedAt time.Time
}

// loadedSet is what a set got with its images
type loadedSet struct {
	images  []models.ImageFile
	itemIDs []string
}

var (
	setsMu    sync.Mutex
	setsCache = map[string]savedSets{}
)

// Replaced in tests
var (
	getAllCreatorSets = mediux.GetAllCreatorSets
	loadSetImages     = mediux.LoadSetImagesWithItems
)

// creatorSets returns the creator's sets, from MediUX if they aren't kept or are too old
func creatorSets(ctx context.Context, username string, refresh bool) (models.CreatorSetsResponse, logging.LogErrorInfo) {
	key := strings.ToLower(username)
	setsMu.Lock()
	saved, ok := setsCache[key]
	setsMu.Unlock()
	if ok && !refresh && time.Since(saved.fetchedAt) < setsMaxAge {
		return saved.sets, logging.LogErrorInfo{}
	}

	sets, Err := getAllCreatorSets(ctx, username)
	if Err.Message != "" {
		return sets, Err
	}
	setsMu.Lock()
	setsCache[key] = savedSets{sets: sets, loaded: map[string]loadedSet{}, items: map[string]models.IncludedItem{}, fetchedAt: time.Now()}
	setsMu.Unlock()
	return sets, logging.LogErrorInfo{}
}

// SetImages gives the creator's sets their images. The images are kept with the creator's sets.
func SetImages(ctx context.Context, username string, list []models.SetRef) ([]models.SetRef, logging.LogErrorInfo) {
	out, _, Err := setImages(ctx, username, list)
	return out, Err
}

// setImages is SetImages, with MediUX's info for the movies of the collection sets
func setImages(ctx context.Context, username string, list []models.SetRef) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
	key := strings.ToLower(username)
	out := slices.Clone(list)
	items := map[string]models.IncludedItem{}
	missing := false
	setsMu.Lock()
	saved := setsCache[key]
	for i := range out {
		if out[i].Images != nil {
			continue
		}
		if set, ok := saved.loaded[out[i].Type+"|"+out[i].ID]; ok {
			out[i].Images, out[i].ItemIDs = set.images, set.itemIDs
			for _, id := range set.itemIDs {
				if item, ok := saved.items[id]; ok {
					items[id] = item
				}
			}
			continue
		}
		missing = true
	}
	setsMu.Unlock()
	if !missing {
		return out, items, logging.LogErrorInfo{}
	}

	out, loadedItems, Err := loadSetImages(ctx, out)
	maps.Copy(items, loadedItems)
	setsMu.Lock()
	// Not when the creator's sets were got again meanwhile
	if current, ok := setsCache[key]; ok && current.fetchedAt.Equal(saved.fetchedAt) {
		for _, set := range out {
			if set.Images != nil {
				current.loaded[set.Type+"|"+set.ID] = loadedSet{images: set.Images, itemIDs: set.ItemIDs}
			}
		}
		maps.Copy(current.items, loadedItems)
	}
	setsMu.Unlock()
	return out, items, Err
}

// imagesWhere gives the sets that need them their images, and MediUX's info for the movies of the collection sets
func imagesWhere(ctx context.Context, username string, list []models.SetRef, need func(set models.SetRef) bool) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
	indexes := []int{}
	subset := []models.SetRef{}
	for i, set := range list {
		if set.Images == nil && need(set) {
			indexes = append(indexes, i)
			subset = append(subset, set)
		}
	}
	if len(subset) == 0 {
		return list, nil, logging.LogErrorInfo{}
	}
	loaded, items, Err := setImages(ctx, username, subset)
	out := slices.Clone(list)
	for j, i := range indexes {
		out[i] = loaded[j]
	}
	return out, items, Err
}

// Tabs of the creator page
const (
	TabShowSets       = "showSets"
	TabMovieSets      = "movieSets"
	TabCollectionSets = "collectionSets"
	TabBoxSets        = "boxSets"
)

// Query is what the creator page asks for
type Query struct {
	Username string
	Library  string // The library to match the sets against, empty lists the libraries
	Tab      string // showSets, movieSets, collectionSets or boxSets
	Search   string // Set title or the title of an item in the set
	InDB     string // inDB, notInDB, otherSetInDB, upgradeAvailable, missingTypes, updatedSinceDownload or empty
	Sort     string // title or dateLastUpdate
	Order    string // asc or desc
	Page     int    // From 1
	PerPage  int
	Refresh  bool // Get the sets from MediUX again

	Favorites        models.FavoriteOrder               // The favorite creators ranked best first, and each image type's own list, for upgradeAvailable
	DownloadDefaults func(libraryTitle string) []string // The image types to download for an item in the library, for missingTypes
}

// LibrarySummary is a library and how many of the creator's sets match it
type LibrarySummary struct {
	Title string `json:"title"`
	Type  string `json:"type"`
	Sets  int    `json:"sets"`
}

// TabCounts is how many sets each tab has, after the filters
type TabCounts struct {
	ShowSets       int `json:"show_sets"`
	MovieSets      int `json:"movie_sets"`
	CollectionSets int `json:"collection_sets"`
	BoxSets        int `json:"box_sets"`
}

// Boxset is a boxset with its sets that match the library
type Boxset struct {
	models.BoxsetRef
	Sets []models.SetRef `json:"sets"`
}

// Result is one page of one tab, with the counts of every tab
type Result struct {
	Libraries     []LibrarySummary               `json:"libraries"`
	Totals        TabCounts                      `json:"totals"` // Sets of each type the creator has
	Counts        TabCounts                      `json:"counts"` // Sets of each type matching the library and filters
	Tab           string                         `json:"tab"`
	Sets          []models.SetRef                `json:"sets"`    // The page, for the set tabs
	Boxsets       []Boxset                       `json:"boxsets"` // The page, for the boxsets tab
	IncludedItems map[string]models.IncludedItem `json:"included_items"`
	Total         int                            `json:"total"`
	Page          int                            `json:"page"`
	PerPage       int                            `json:"per_page"`
	TotalPages    int                            `json:"total_pages"`
}

const defaultPerPage = 20

// Find matches a creator's sets against a library and returns one page of a tab
func Find(ctx context.Context, store *cache.MediaServerLibraryCache, q Query) (Result, logging.LogErrorInfo) {
	result := Result{Libraries: []LibrarySummary{}, Sets: []models.SetRef{}, Boxsets: []Boxset{}, IncludedItems: map[string]models.IncludedItem{}, Tab: q.Tab}
	sets, Err := creatorSets(ctx, q.Username, q.Refresh)
	if Err.Message != "" {
		return result, Err
	}
	result.Totals = TabCounts{ShowSets: len(sets.ShowSets), MovieSets: len(sets.MovieSets), CollectionSets: len(sets.CollectionSets), BoxSets: len(sets.Boxsets)}

	libraries := libraryItems(store)
	for _, library := range libraries {
		m := match(sets, library)
		result.Libraries = append(result.Libraries, LibrarySummary{
			Title: library.title, Type: library.kind,
			Sets: len(m.showSets) + len(m.movieSets) + len(m.collectionSets),
		})
	}

	selected := -1
	for i, library := range libraries {
		if library.title == q.Library {
			selected = i
		}
	}
	if selected == -1 {
		result.Page, result.PerPage, result.TotalPages = 1, max(q.PerPage, defaultPerPage), 1
		return result, logging.LogErrorInfo{}
	}
	library := libraries[selected]
	m := match(sets, library)

	// These filters look at the images of the sets saved in the library
	if q.InDB == "missingTypes" || q.InDB == "updatedSinceDownload" {
		for _, list := range []*[]models.SetRef{&m.showSets, &m.movieSets, &m.collectionSets} {
			if *list, _, Err = imagesWhere(ctx, q.Username, *list, library.savedWith); Err.Message != "" {
				return result, Err
			}
		}
	}

	f := filter{query: q, lib: library}
	showSets := f.sets(m.showSets)
	movieSets := f.sets(m.movieSets)
	collectionSets := f.sets(m.collectionSets)
	boxsets := f.boxsets(m.boxsets)
	result.Counts = TabCounts{ShowSets: len(showSets), MovieSets: len(movieSets), CollectionSets: len(collectionSets), BoxSets: len(boxsets)}

	switch q.Tab {
	case TabShowSets, TabMovieSets, TabCollectionSets:
		tabSets := map[string][]models.SetRef{TabShowSets: showSets, TabMovieSets: movieSets, TabCollectionSets: collectionSets}[q.Tab]
		sortByTitleOrDate(tabSets, q, func(s models.SetRef) (string, time.Time) { return s.Title, setDate(s) })
		start, end := page(&result, len(tabSets), q)
		var loadedItems map[string]models.IncludedItem
		if result.Sets, loadedItems, Err = imagesWhere(ctx, q.Username, tabSets[start:end], func(models.SetRef) bool { return true }); Err.Message != "" {
			return result, Err
		}
		withCollections(ctx, result.Sets, library)
		info := maps.Clone(sets.IncludedItems)
		maps.Copy(info, loadedItems)
		for _, set := range result.Sets {
			addIncludedItems(&result, set, info, library.itemsFor(set.Type))
		}
	default:
		result.Tab = TabBoxSets
		sortByTitleOrDate(boxsets, q, func(b Boxset) (string, time.Time) { return b.Title, boxsetDate(b) })
		start, end := page(&result, len(boxsets), q)
		result.Boxsets = boxsets[start:end]
		for _, boxset := range result.Boxsets {
			for _, set := range boxset.Sets {
				addIncludedItems(&result, set, sets.IncludedItems, library.itemsFor(set.Type))
			}
		}
	}
	return result, logging.LogErrorInfo{}
}

// library is a library's movies and shows by TMDB ID, kept apart as a movie and a show can share an ID
type library struct {
	title  string
	kind   string // movie, show or mixed
	movies map[string]models.MediaItem
	shows  map[string]models.MediaItem
}

// itemsFor returns the library's items a set of this type can have
func (lib library) itemsFor(setType string) map[string]models.MediaItem {
	if setType == "show" {
		return lib.shows
	}
	return lib.movies
}

// savedWith is whether an item of the library is saved with the set
func (lib library) savedWith(set models.SetRef) bool {
	items := lib.itemsFor(set.Type)
	return slices.ContainsFunc(set.ItemIDs, func(id string) bool {
		item, ok := items[id]
		return ok && slices.ContainsFunc(item.DBSavedSets, func(saved models.DBSavedSet) bool { return saved.ID == set.ID })
	})
}

// libraryItems returns the movie, show and mixed libraries, with the first item of each TMDB ID
func libraryItems(store *cache.MediaServerLibraryCache) []library {
	var libraries []library
	index := map[string]int{}
	store.ForEachMediaItem(func(section models.LibrarySectionBase, item *models.MediaItem) {
		if section.Type != "movie" && section.Type != "show" && section.Type != "mixed" {
			return
		}
		i, ok := index[section.Title]
		if !ok {
			i = len(libraries)
			index[section.Title] = i
			libraries = append(libraries, library{title: section.Title, kind: section.Type, movies: map[string]models.MediaItem{}, shows: map[string]models.MediaItem{}})
		}
		// A mixed library has both, its items say which they are
		itemType := section.Type
		if itemType == "mixed" {
			itemType = item.Type
		}
		items := libraries[i].movies
		switch itemType {
		case "show":
			items = libraries[i].shows
		case "movie":
		default:
			return
		}
		if _, exists := items[item.TMDB_ID]; item.TMDB_ID != "" && !exists {
			items[item.TMDB_ID] = *item
		}
	})
	return libraries
}

// matched is the creator's sets that have an item in a library
type matched struct {
	showSets, movieSets, collectionSets []models.SetRef
	boxsets                             []Boxset
}

// match finds the creator's sets with an item in the library
func match(sets models.CreatorSetsResponse, lib library) matched {
	inLibrary := func(set models.SetRef) bool {
		items := lib.itemsFor(set.Type)
		return slices.ContainsFunc(set.ItemIDs, func(id string) bool {
			_, ok := items[id]
			return ok
		})
	}
	// Sets on their own also need MediUX's info for the item
	withInfo := func(list []models.SetRef) []models.SetRef {
		out := []models.SetRef{}
		for _, set := range list {
			items := lib.itemsFor(set.Type)
			if slices.ContainsFunc(set.ItemIDs, func(id string) bool {
				_, inLib := items[id]
				_, hasInfo := sets.IncludedItems[id]
				return inLib && hasInfo
			}) {
				out = append(out, set)
			}
		}
		return out
	}

	// A mixed library matches both show and movie sets
	m := matched{}
	setsByID := map[string]models.SetRef{}
	boxsetTypes := []string{}
	if len(lib.shows) > 0 {
		m.showSets = withInfo(sets.ShowSets)
		boxsetTypes = append(boxsetTypes, "show")
		for _, set := range sets.ShowSets {
			if inLibrary(set) {
				setsByID[set.Type+"|"+set.ID] = set
			}
		}
	}
	if len(lib.movies) > 0 {
		m.movieSets = withInfo(sets.MovieSets)
		m.collectionSets = withInfo(sets.CollectionSets)
		boxsetTypes = append(boxsetTypes, "movie", "collection")
		for _, set := range append(slices.Clone(sets.MovieSets), sets.CollectionSets...) {
			if inLibrary(set) {
				setsByID[set.Type+"|"+set.ID] = set
			}
		}
	}

	// Boxsets keep only their sets that match the library
	m.boxsets = []Boxset{}
	for _, boxset := range sets.Boxsets {
		b := Boxset{BoxsetRef: boxset, Sets: []models.SetRef{}}
		for _, setType := range boxsetTypes {
			for _, id := range boxset.SetIDs[setType] {
				if set, ok := setsByID[setType+"|"+id]; ok {
					b.Sets = append(b.Sets, set)
				}
			}
		}
		if len(b.Sets) > 0 {
			m.boxsets = append(m.boxsets, b)
		}
	}
	return m
}

// filter applies the search and the saved filter
type filter struct {
	query Query
	lib   library
}

func (f filter) sets(list []models.SetRef) []models.SetRef {
	out := []models.SetRef{}
	for _, set := range list {
		if f.matchesSearch(set.Title, set) && f.setSaved(set) {
			out = append(out, set)
		}
	}
	return out
}

func (f filter) boxsets(list []Boxset) []Boxset {
	out := []Boxset{}
	for _, boxset := range list {
		if !f.boxsetMatchesSearch(boxset) {
			continue
		}
		if !slices.ContainsFunc(boxset.Sets, f.setSaved) {
			continue
		}
		out = append(out, boxset)
	}
	return out
}

// setSaved is whether the set matches the database filter, by the state of its items in the library.
// A set with items in more than one state, like a collection set, matches each of them.
func (f filter) setSaved(set models.SetRef) bool {
	var match func(item models.MediaItem) bool
	switch f.query.InDB {
	case "inDB":
		match = f.savedFromCreator
	case "notInDB":
		match = func(item models.MediaItem) bool { return len(item.DBSavedSets) == 0 }
	case "otherSetInDB":
		match = func(item models.MediaItem) bool {
			return len(item.DBSavedSets) > 0 && !f.savedFromCreator(item)
		}
	case "upgradeAvailable":
		match = f.canUpgrade
	case "missingTypes":
		match = func(item models.MediaItem) bool { return f.missingTypes(set, item) }
	case "updatedSinceDownload":
		match = func(item models.MediaItem) bool { return updatedSinceDownload(set, item) }
	default:
		return true
	}
	items := f.lib.itemsFor(set.Type)
	return slices.ContainsFunc(set.ItemIDs, func(id string) bool {
		item, ok := items[id]
		return ok && match(item)
	})
}

// canUpgrade is whether the item is saved only from creators ranked below this one, for each type they have, so Auto Upgrade would move it here
func (f filter) canUpgrade(item models.MediaItem) bool {
	if len(item.DBSavedSets) == 0 || f.savedFromCreator(item) {
		return false
	}
	ranksBelow := func(imageType, creator string) bool {
		return f.query.Favorites.Rank(imageType, creator) > f.query.Favorites.Rank(imageType, f.query.Username)
	}
	return all(item.DBSavedSets, func(saved models.DBSavedSet) bool {
		types := 0
		for imageType, selected := range typeFlags(saved.SelectedTypes) {
			if !selected {
				continue
			}
			types++
			if !ranksBelow(imageType, saved.Creator) {
				return false
			}
		}
		// A set without types uses the Favorite Creators
		return types > 0 || ranksBelow("", saved.Creator)
	})
}

// missingTypes is whether the item is saved with this set, but the set has a Download Defaults type for it that no saved set downloads
func (f filter) missingTypes(set models.SetRef, item models.MediaItem) bool {
	if !slices.ContainsFunc(item.DBSavedSets, func(saved models.DBSavedSet) bool { return saved.ID == set.ID }) {
		return false
	}
	downloaded := map[string]bool{}
	for _, saved := range item.DBSavedSets {
		for name, selected := range typeFlags(saved.SelectedTypes) {
			downloaded[name] = downloaded[name] || selected
		}
	}
	for _, image := range set.Images {
		if !appliesTo(image, item) {
			continue
		}
		name := image.Type
		if name == "season_poster" && image.SeasonNumber != nil && *image.SeasonNumber == 0 {
			name = "special_season_poster"
		}
		if _, known := downloaded[name]; known && !downloaded[name] && f.query.DownloadDefaults != nil && slices.Contains(f.query.DownloadDefaults(item.LibraryTitle), name) {
			return true
		}
	}
	return false
}

// updatedSinceDownload is whether the item is saved with this set, and an image the set applies to it changed after it was last downloaded.
// Like Auto Download, only the selected types count, and season posters and titlecards only for the seasons and episodes the item has.
func updatedSinceDownload(set models.SetRef, item models.MediaItem) bool {
	return slices.ContainsFunc(item.DBSavedSets, func(saved models.DBSavedSet) bool {
		if saved.ID != set.ID || saved.LastDownloaded.IsZero() {
			return false
		}
		return slices.ContainsFunc(set.Images, func(image models.ImageFile) bool {
			return appliesTo(image, item) && models.ImageIsSelected(item, saved.SelectedTypes, image) &&
				image.Modified.After(saved.LastDownloaded)
		})
	})
}

// allTypes selects every image type
var allTypes = models.SelectedTypes{Poster: true, Backdrop: true, SeasonPoster: true, SpecialSeasonPoster: true, Titlecard: true}

// appliesTo is whether the image is for the item, and for a season or episode it has
func appliesTo(image models.ImageFile, item models.MediaItem) bool {
	return (image.ItemTMDB_ID == "" || image.ItemTMDB_ID == item.TMDB_ID) && models.ImageIsSelected(item, allTypes, image)
}

// typeFlags is each image type of an item and whether it's selected
func typeFlags(types models.SelectedTypes) map[string]bool {
	return map[string]bool{
		"poster":                types.Poster,
		"backdrop":              types.Backdrop,
		"season_poster":         types.SeasonPoster,
		"special_season_poster": types.SpecialSeasonPoster,
		"titlecard":             types.Titlecard,
	}
}

// savedFromCreator is whether the item is saved with any of the creator's sets
func (f filter) savedFromCreator(item models.MediaItem) bool {
	return slices.ContainsFunc(item.DBSavedSets, func(saved models.DBSavedSet) bool {
		return strings.EqualFold(saved.Creator, f.query.Username)
	})
}

func (f filter) matchesSearch(title string, set models.SetRef) bool {
	search := strings.ToLower(strings.TrimSpace(f.query.Search))
	if search == "" || strings.Contains(strings.ToLower(title), search) {
		return true
	}
	items := f.lib.itemsFor(set.Type)
	return slices.ContainsFunc(set.ItemIDs, func(id string) bool {
		item, ok := items[id]
		return ok && strings.Contains(strings.ToLower(item.Title), search)
	})
}

func (f filter) boxsetMatchesSearch(boxset Boxset) bool {
	search := strings.ToLower(strings.TrimSpace(f.query.Search))
	if search == "" || strings.Contains(strings.ToLower(boxset.Title), search) {
		return true
	}
	return slices.ContainsFunc(boxset.Sets, func(set models.SetRef) bool { return f.matchesSearch(set.Title, set) })
}

// sortByTitleOrDate sorts by title, or by when the set was last updated
func sortByTitleOrDate[T any](list []T, q Query, key func(T) (string, time.Time)) {
	var compare func(a, b T) int
	if q.Sort == "title" {
		collator := collate.New(language.English)
		compare = func(a, b T) int {
			titleA, _ := key(a)
			titleB, _ := key(b)
			return collator.CompareString(titleA, titleB)
		}
	} else {
		compare = func(a, b T) int {
			_, dateA := key(a)
			_, dateB := key(b)
			return dateA.Compare(dateB)
		}
	}
	if q.Order != "asc" {
		ascending := compare
		compare = func(a, b T) int { return ascending(b, a) }
	}
	slices.SortStableFunc(list, compare)
}

// setDate is when the set was last updated, or created, or its first image was changed
func setDate(set models.SetRef) time.Time {
	switch {
	case !set.DateUpdated.IsZero():
		return set.DateUpdated
	case !set.DateCreated.IsZero():
		return set.DateCreated
	case len(set.Images) > 0:
		return set.Images[0].Modified
	}
	return time.Time{}
}

func boxsetDate(boxset Boxset) time.Time {
	if !boxset.DateUpdated.IsZero() {
		return boxset.DateUpdated
	}
	return boxset.DateCreated
}

// page sets the page numbers and returns where the page starts and ends
func page(result *Result, total int, q Query) (start, end int) {
	result.PerPage = q.PerPage
	if result.PerPage <= 0 {
		result.PerPage = defaultPerPage
	}
	result.Total = total
	result.TotalPages = max(1, (total+result.PerPage-1)/result.PerPage)
	result.Page = min(max(q.Page, 1), result.TotalPages)
	start = min((result.Page-1)*result.PerPage, total)
	end = min(start+result.PerPage, total)
	return start, end
}

// addIncludedItems adds MediUX's info for each item of the set, and the library item when it's in the library
func addIncludedItems(result *Result, set models.SetRef, info map[string]models.IncludedItem, items map[string]models.MediaItem) {
	for _, id := range set.ItemIDs {
		included, hasInfo := info[id]
		if !hasInfo {
			continue
		}
		if item, inLibrary := items[id]; inLibrary {
			included.MediaItem = item
		}
		result.IncludedItems[id] = included
	}
}

func all[T any](list []T, fn func(T) bool) bool {
	for _, v := range list {
		if !fn(v) {
			return false
		}
	}
	return true
}

// Sets returns a creator's sets, kept for a few minutes
func Sets(ctx context.Context, username string) (models.CreatorSetsResponse, logging.LogErrorInfo) {
	return creatorSets(ctx, username, false)
}
