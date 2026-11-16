package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"net/url"
	"path"
	"sort"
	"strconv"
)

func GetAllCreators(ctx context.Context) (creators []models.MediuxCreatorInfo, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Getting All Creators from MediUX", logging.LevelDebug)
	defer logAction.Complete()

	creators = []models.MediuxCreatorInfo{}
	Err = logging.LogErrorInfo{}

	// Construct the URL for the MediUX API request
	u, err := url.Parse(MediuxApiURL)
	if err != nil {
		logAction.SetError("Failed to parse base URL", "Ensure the URL is valid", map[string]any{"error": err.Error()})
		return creators, *logAction.Error
	}
	u.Path = path.Join(u.Path, "items", "contributors")
	q := u.Query()
	q.Set("limit", "-1")
	u.RawQuery = q.Encode()
	URL := u.String()

	// Make the HTTP Request to MediUX
	resp, respBody, Err := makeRequest(ctx, URL, "GET", nil, "", false)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return creators, *logAction.Error
	}
	defer resp.Body.Close()

	type MediuxCreatorInfoResponse struct {
		ID             string `json:"id"`
		DateUpdated    string `json:"date_updated"`
		ShowSets       int    `json:"show_sets"`
		MovieSets      int    `json:"movie_sets"`
		CollectionSets int    `json:"collection_sets"`
		Username       string `json:"username"`
		Avatar         string `json:"avatar"`
		TotalSets      string `json:"total_sets"`
	}

	type MediuxCreatorsResponse struct {
		Data []MediuxCreatorInfoResponse `json:"data"`
	}

	// Decode the Response
	var mediuxResp MediuxCreatorsResponse
	Err = httpx.DecodeResponseToJSON(ctx, respBody, &mediuxResp, "MediUX All Creators Response")
	if Err.Message != "" {
		return creators, Err
	}

	// Convert to MediuxCreatorInfo slice
	for _, creator := range mediuxResp.Data {
		if creator.Username == "" || (creator.TotalSets == "0" && creator.ShowSets == 0 && creator.MovieSets == 0 && creator.CollectionSets == 0) {
			continue
		}
		creatorInfo := models.MediuxCreatorInfo{
			ID:       creator.ID,
			Username: creator.Username,
			Avatar:   creator.Avatar,
			TotalSets: func() int {
				if creator.TotalSets != "" {
					val, err := strconv.Atoi(creator.TotalSets)
					if err == nil {
						return val
					}
				}
				return creator.ShowSets + creator.MovieSets + creator.CollectionSets
			}(),
		}
		creators = append(creators, creatorInfo)
	}

	// Sort the creators by Total Sets descending
	sort.SliceStable(creators, func(i, j int) bool {
		return creators[i].TotalSets > creators[j].TotalSets
	})

	// Load the list of creators into the cache for faster access later
	cache.MediuxCreators.StoreMediuxCreators(creators)
	logging.LOGGER.Info().Timestamp().Int("mediux_creators", len(creators)).Msg("Loaded MediUX creators into cache")

	return creators, Err
}
