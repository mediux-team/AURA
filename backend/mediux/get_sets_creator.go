package mediux

import (
	"aura/logging"
	"aura/models"
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// apiCreatorSetSummary is a Set in a creator's catalogue
type apiCreatorSetSummary struct {
	apiSetSummary
	Kind   string `json:"kind"`
	Entity struct {
		ID    int    `json:"id"`
		Title string `json:"title"`
		Year  int    `json:"year"`
	} `json:"entity"`
	MovieIDs []int `json:"movieIds"` // A collection set's movies
}

// apiBoxset is a Boxset, with the full body of each of its Sets
type apiBoxset struct {
	ID        int        `json:"id"`
	Title     string     `json:"title"`
	Creator   apiCreator `json:"creator"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	Sets      []apiSet   `json:"sets"`
}

type apiCreatorProfile struct {
	Content struct {
		Boxsets struct{ TotalPages int } `json:"boxsets"`
	} `json:"content"`
}

// apiSetKindList is one kind of a creator's sets, and where its pages are
type apiSetKindList struct {
	Kind       string `json:"kind"`
	Path       string `json:"path"` // The first page, like /users/{name}/sets/show-sets/pages/1
	TotalPages int    `json:"totalPages"`
}

// The Set types of each kind
var setTypeOfKind = map[string]string{"showSet": "show", "movieSet": "movie", "collectionSet": "collection"}

// The API family of each Set type
var setFamilyOfType = map[string]string{"show": "show-set", "movie": "movie-set", "collection": "collection-set"}

// GetAllCreatorSets gets a creator's sets and boxsets. Sets don't have their images, LoadSetImages gets them
// when they're needed. Sets in a boxset do. A collection set's movies only have their TMDB IDs until then.
func GetAllCreatorSets(ctx context.Context, username string) (creatorSets models.CreatorSetsResponse, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Get All Creator Sets", logging.LevelDebug)
	defer logAction.Complete()

	creatorSets = models.CreatorSetsResponse{
		ShowSets: []models.SetRef{}, MovieSets: []models.SetRef{}, CollectionSets: []models.SetRef{},
		Boxsets: []models.BoxsetRef{}, IncludedItems: map[string]models.IncludedItem{},
	}

	// Creators are addressed by their current username in lowercase, old mediux.pro usernames are mapped first
	key := creatorKey(username)
	if !validCreatorKey(key) {
		logAction.SetError("The creator isn't on MediUX", "The username isn't one the new MediUX site takes, like old usernames with dots. Check the creator's new username on MediUX.",
			map[string]any{"username": username})
		return creatorSets, *logAction.Error
	}
	userPath := "/users/" + url.PathEscape(key)
	var profile apiCreatorProfile
	if status, Err := getAPI(ctx, userPath, &profile, nil); Err.Message != "" {
		switch status {
		case http.StatusNotFound:
			Err.Help = "The creator isn't on MediUX, or was renamed"
		case http.StatusBadRequest:
			Err.Help = "The username isn't one the new MediUX site takes, like old usernames with dots. Check the creator's new username on MediUX."
		}
		logAction.SetErrorFromInfo(Err)
		return creatorSets, *logAction.Error
	}

	// The sets are listed by kind
	var kinds []apiSetKindList
	if _, Err := getAPI(ctx, userPath+"/sets", &kinds, nil); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return creatorSets, *logAction.Error
	}
	summaries := []apiCreatorSetSummary{}
	for _, kind := range kinds {
		if _, known := setTypeOfKind[kind.Kind]; !known || kind.TotalPages == 0 {
			continue
		}
		pages, Err := readPages[apiCreatorSetSummary](ctx, kind.Path[:strings.LastIndex(kind.Path, "/")+1], kind.TotalPages)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return creatorSets, *logAction.Error
		}
		summaries = append(summaries, pages...)
	}
	boxsetSummaries, Err := readPages[apiBoxset](ctx, userPath+"/boxsets/pages/", profile.Content.Boxsets.TotalPages)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return creatorSets, *logAction.Error
	}

	// Each Set from its summary, without its images
	sets := map[string]*models.SetRef{}
	order := []string{}
	for _, summary := range summaries {
		setType, known := setTypeOfKind[summary.Kind]
		if !known {
			continue
		}
		entity := apiTitleArtwork{ID: summary.Entity.ID, Title: summary.Entity.Title, Year: summary.Entity.Year}
		set := &models.SetRef{PosterSet: models.PosterSet{
			BaseSetInfo: setInfo(apiSet{Kind: summary.Kind, ID: summary.ID, Title: summary.Title, Creator: summary.Creator,
				DownloadCount: summary.DownloadCount, CreatedAt: summary.CreatedAt, UpdatedAt: summary.UpdatedAt}, setType, &entity),
		}}
		if setType == "collection" {
			// Only the movies' IDs, their titles come with the set's images
			set.ItemIDs = []string{}
			if entity.ID != 0 {
				set.CollectionID = strconv.Itoa(entity.ID)
			}
			for _, id := range summary.MovieIDs {
				set.ItemIDs = append(set.ItemIDs, strconv.Itoa(id))
				addIncludedItem(&creatorSets, models.BaseMediuxItemInfo{TMDB_ID: strconv.Itoa(id), Type: "movie"})
			}
		} else {
			set.ItemIDs = []string{strconv.Itoa(entity.ID)}
			addIncludedItem(&creatorSets, itemInfo(entity, setType))
		}
		key := setType + "|" + strconv.Itoa(summary.ID)
		sets[key] = set
		order = append(order, key)
	}

	// Each Boxset has the full body of its Sets
	boxsets := make([]apiBoxset, len(boxsetSummaries))
	errs := make([]logging.LogErrorInfo, len(boxsetSummaries))
	forEachLimited(len(boxsetSummaries), setReadsAtOnce, func(i int) {
		_, errs[i] = getAPI(ctx, "/boxsets/"+strconv.Itoa(boxsetSummaries[i].ID), &boxsets[i], nil)
	})
	for i, boxset := range boxsets {
		if errs[i].Message != "" {
			logAction.SetErrorFromInfo(errs[i])
			return creatorSets, *logAction.Error
		}
		setIDs := map[string][]string{}
		latest := boxset.UpdatedAt
		for _, member := range boxset.Sets {
			setType, known := setTypeOfKind[member.Kind]
			if !known {
				continue
			}
			setIDs[setType] = append(setIDs[setType], strconv.Itoa(member.ID))
			if member.UpdatedAt.After(latest) {
				latest = member.UpdatedAt
			}
			if set, found := sets[setType+"|"+strconv.Itoa(member.ID)]; found {
				fillSetContent(ctx, &creatorSets, set, member)
			}
		}
		creatorSets.Boxsets = append(creatorSets.Boxsets, models.BoxsetRef{
			BaseSetInfo: models.BaseSetInfo{
				ID: strconv.Itoa(boxset.ID), Title: boxset.Title, Type: "boxset", Creator: boxset.Creator.Username,
				DateCreated: boxset.CreatedAt, DateUpdated: latest,
			},
			SetIDs: setIDs,
		})
	}

	for _, key := range order {
		set := *sets[key]
		switch set.Type {
		case "show":
			creatorSets.ShowSets = append(creatorSets.ShowSets, set)
		case "movie":
			creatorSets.MovieSets = append(creatorSets.MovieSets, set)
		case "collection":
			// A collection set without movies isn't for any item
			if len(set.ItemIDs) > 0 {
				creatorSets.CollectionSets = append(creatorSets.CollectionSets, set)
			}
		}
	}
	markSavedCollectionTypes(ctx, creatorSets.CollectionSets)
	logAction.AppendResult("sets", len(order))
	logAction.AppendResult("boxsets", len(creatorSets.Boxsets))
	return creatorSets, logging.LogErrorInfo{}
}

// LoadSetImages gets the images of the sets that don't have them yet
func LoadSetImages(ctx context.Context, sets []models.SetRef) ([]models.SetRef, logging.LogErrorInfo) {
	loaded, _, Err := LoadSetImagesWithItems(ctx, sets)
	return loaded, Err
}

// LoadSetImagesWithItems is LoadSetImages, with MediUX's info for the movies of the collection sets
func LoadSetImagesWithItems(ctx context.Context, sets []models.SetRef) ([]models.SetRef, map[string]models.IncludedItem, logging.LogErrorInfo) {
	loaded, bodies, Err := loadSetBodies(ctx, sets)
	items := models.CreatorSetsResponse{IncludedItems: map[string]models.IncludedItem{}}
	for i := range loaded {
		if bodies[i] != nil {
			fillSetContent(ctx, &items, &loaded[i], *bodies[i])
		}
	}
	markSavedCollectionTypes(ctx, loaded)
	return loaded, items.IncludedItems, Err
}

// loadSetBodies reads the body of each set without images, a few at a time. A set that's gone has an empty body.
func loadSetBodies(ctx context.Context, sets []models.SetRef) ([]models.SetRef, []*apiSet, logging.LogErrorInfo) {
	loaded := append([]models.SetRef(nil), sets...)
	bodies := make([]*apiSet, len(sets))
	errs := make([]logging.LogErrorInfo, len(sets))
	forEachLimited(len(sets), setReadsAtOnce, func(i int) {
		family, known := setFamilyOfType[sets[i].Type]
		if sets[i].Images != nil || !known {
			return
		}
		var body apiSet
		status, Err := getAPI(ctx, "/"+family+"/"+url.PathEscape(sets[i].ID), &body, nil)
		switch {
		case status == http.StatusNotFound || status == http.StatusGone:
			bodies[i] = &apiSet{}
		case Err.Message != "":
			errs[i] = Err
		default:
			bodies[i] = &body
		}
	})
	for _, Err := range errs {
		if Err.Message != "" {
			return loaded, bodies, Err
		}
	}
	return loaded, bodies, logging.LogErrorInfo{}
}

// fillSetContent gives a set its images from its body, and its movies and own images for a collection set. A set that's gone has no images.
// With creatorSets, the set's items are added to its included items.
func fillSetContent(ctx context.Context, creatorSets *models.CreatorSetsResponse, set *models.SetRef, body apiSet) {
	switch {
	case body.Show != nil:
		set.Images = showImages(ctx, *body.Show)
	case body.Movie != nil:
		set.Images = movieImages(ctx, *body.Movie)
	case body.Collection != nil:
		set.Images = []models.ImageFile{}
		set.ItemIDs = []string{}
		for _, movie := range body.Collection.Movies {
			images := movieImages(ctx, movie)
			if len(images) == 0 {
				continue
			}
			set.Images = append(set.Images, images...)
			set.ItemIDs = append(set.ItemIDs, strconv.Itoa(movie.ID))
			if creatorSets != nil {
				addIncludedItem(creatorSets, itemInfo(movie, "movie"))
			}
		}
		// The collection's own poster and backdrop
		set.Images = append(set.Images, collectionImages(ctx, *body.Collection)...)
		if body.Collection.ID != 0 {
			set.CollectionID = strconv.Itoa(body.Collection.ID)
		}
	default:
		set.Images = []models.ImageFile{}
	}
}

// addIncludedItem adds the item's info, or replaces one with only its ID
func addIncludedItem(creatorSets *models.CreatorSetsResponse, info models.BaseMediuxItemInfo) {
	if existing, exists := creatorSets.IncludedItems[info.TMDB_ID]; !exists || existing.MediuxInfo.Title == "" {
		creatorSets.IncludedItems[info.TMDB_ID] = models.IncludedItem{MediuxInfo: info}
	}
}

// readPages reads pages 1 to totalPages of a paged list, a few at a time, in order
func readPages[T any](ctx context.Context, pagesPath string, totalPages int) ([]T, logging.LogErrorInfo) {
	pages := make([][]T, totalPages)
	errs := make([]logging.LogErrorInfo, totalPages)
	forEachLimited(totalPages, setReadsAtOnce, func(i int) {
		_, errs[i] = getAPI(ctx, pagesPath+strconv.Itoa(i+1), &pages[i], nil)
	})
	all := []T{}
	for i, page := range pages {
		if errs[i].Message != "" {
			return all, errs[i]
		}
		all = append(all, page...)
	}
	return all, logging.LogErrorInfo{}
}
