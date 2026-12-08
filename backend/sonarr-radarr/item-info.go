package sonarr_radarr

import (
	"aura/config"
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/url"
	"path"
)

func (s *SonarrApp) GetItemInfoFromTMDBID(ctx context.Context, app config.Config_SonarrRadarrApp, tmdbID int) (resp any, Err logging.LogErrorInfo) {
	return srGetItemInfoFromTMDBID(ctx, app, tmdbID)
}

func (r *RadarrApp) GetItemInfoFromTMDBID(ctx context.Context, app config.Config_SonarrRadarrApp, tmdbID int) (resp any, Err logging.LogErrorInfo) {
	return srGetItemInfoFromTMDBID(ctx, app, tmdbID)
}

func GetItemInfoFromTMDBID(ctx context.Context, app config.Config_SonarrRadarrApp, tmdbID int) (resp any, Err logging.LogErrorInfo) {
	interfaceSR, Err := NewSonarrRadarrInterface(ctx, app)
	if Err.Message != "" {
		return nil, Err
	}
	return interfaceSR.GetItemInfoFromTMDBID(ctx, app, tmdbID)
}

func srGetItemInfoFromTMDBID(ctx context.Context, app config.Config_SonarrRadarrApp, tmdbID int) (resp any, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Fetching full item info from TMDB ID %d from %s (%s)", tmdbID, app.Type, app.Library), logging.LevelDebug)
	defer logAction.Complete()

	urlEndpoint := ""
	switch app.Type {
	case "Sonarr":
		urlEndpoint = "series"
	case "Radarr":
		urlEndpoint = "movie"
	default:
		logAction.SetError("Unsupported application type", "Ensure the application type is either 'Sonarr' or 'Radarr'", map[string]any{"appType": app.Type})
		return nil, *logAction.Error
	}

	// Construct the URL
	u, err := url.Parse(app.URL)
	if err != nil {
		logAction.SetError(fmt.Sprintf("Invalid %s URL", app.Type),
			"Make sure that the URL is properly formatted",
			map[string]any{
				"url":   app.URL,
				"error": err.Error(),
			})
		return nil, *logAction.Error
	}
	lookup := *u
	lookup.Path = path.Join(u.Path, "api", "v3", urlEndpoint, "lookup")
	query := lookup.Query()
	query.Set("term", fmt.Sprintf("tmdb:%d", tmdbID))
	lookup.RawQuery = query.Encode()

	// Make the request to Sonarr/Radarr
	_, respBody, Err := makeRequest(ctx, app, lookup.String(), "GET", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return nil, *logAction.Error
	}

	// Decode the response body
	var resultsResp []struct {
		ID      int `json:"id"`
		TMDB_ID int `json:"tmdbId"`
	}
	Err = httpx.DecodeResponseToJSON(ctx, respBody, &resultsResp, fmt.Sprintf("Decoding %s Item Info Response", app.Type))
	if Err.Message != "" {
		logAction.SetError(fmt.Sprintf("Failed to Decode %s Item Info Response", app.Type),
			"Ensure that the Sonarr/Radarr server is running a compatible version",
			map[string]any{
				"response": string(respBody),
			})
		return nil, *logAction.Error
	}
	if len(resultsResp) == 0 {
		logAction.SetError("No item found with the provided TMDB ID",
			"Ensure that the TMDB ID is correct and that the item exists in Sonarr/Radarr",
			map[string]any{
				"tmdb_id": tmdbID,
			})
		return nil, *logAction.Error
	}

	result := resultsResp[0]

	// Make sure that the TMDB ID matches
	if result.TMDB_ID != tmdbID {
		logAction.SetError("TMDB ID mismatch in response",
			"Ensure that the TMDB ID is correct and that the item exists in Sonarr/Radarr",
			map[string]any{
				"requested_tmdb_id": tmdbID,
				"response_tmdb_id":  result.TMDB_ID,
			})
		return nil, *logAction.Error
	}

	// If the ID is not found, then the item is not in Sonarr/Radarr
	if result.ID == 0 {
		logAction.SetError("Item not found in Sonarr/Radarr",
			"Ensure that the item exists in Sonarr/Radarr",
			map[string]any{
				"tmdb_id": tmdbID,
			})
		return nil, *logAction.Error
	}

	// Now that we have the base info, fetch the full item info
	full := *u
	full.Path = path.Join(u.Path, "api", "v3", urlEndpoint, fmt.Sprintf("%d", result.ID))
	_, respBody, Err = makeRequest(ctx, app, full.String(), "GET", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return nil, *logAction.Error
	}

	// Parse the full item response body
	item, err := parseSRItem(respBody)
	if err != nil {
		logAction.SetError(fmt.Sprintf("Failed to decode %s item info", app.Type), "Ensure the response format is correct", map[string]any{"error": err.Error()})
		return nil, *logAction.Error
	}
	logAction.SetOutcomef("%s %d", urlEndpoint, result.ID)
	return item, logging.LogErrorInfo{}
}
