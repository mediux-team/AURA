package tmdb

import (
	"aura/config"
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The TMDB API, set in tests
var APIURL = "https://api.themoviedb.org/3"

// A TVDB ID TMDB doesn't know is asked again after this long
const notFoundMaxAge = 24 * time.Hour

type findResponse struct {
	MovieResults []struct {
		ID int `json:"id"`
	} `json:"movie_results"`
	TVResults []struct {
		ID int `json:"id"`
	} `json:"tv_results"`
}

type foundID struct {
	tmdbID  string
	askedAt time.Time
}

// The TMDB ID of each TVDB ID, by item type and TVDB ID
var found = struct {
	sync.Mutex
	ids map[string]foundID
}{ids: map[string]foundID{}}

// TMDBIDFromTVDBID finds the TMDB ID of a movie or show from its TVDB ID.
// Without a TMDB token it finds nothing, and isn't an error.
func TMDBIDFromTVDBID(ctx context.Context, tvdbID string, itemType string) (tmdbID string, isFound bool, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Find TMDB ID from TVDB ID", logging.LevelTrace)
	defer logAction.Complete()

	token := strings.TrimSpace(config.Current.TMDB.ApiToken)
	if tvdbID == "" || token == "" || (itemType != "movie" && itemType != "show") {
		logAction.AppendResult("skipped", "no TVDB ID, TMDB token or known item type")
		return "", false, logging.LogErrorInfo{}
	}

	key := itemType + "|" + tvdbID
	found.Lock()
	known, isKnown := found.ids[key]
	found.Unlock()
	if isKnown && (known.tmdbID != "" || time.Since(known.askedAt) < notFoundMaxAge) {
		return known.tmdbID, known.tmdbID != "", logging.LogErrorInfo{}
	}

	var result findResponse
	if Err := get(ctx, token, "/find/"+url.PathEscape(tvdbID)+"?external_source=tvdb_id", &result); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return "", false, *logAction.Error
	}
	switch {
	case itemType == "movie" && len(result.MovieResults) > 0:
		tmdbID = strconv.Itoa(result.MovieResults[0].ID)
	case itemType == "show" && len(result.TVResults) > 0:
		tmdbID = strconv.Itoa(result.TVResults[0].ID)
	}

	found.Lock()
	found.ids[key] = foundID{tmdbID: tmdbID, askedAt: time.Now()}
	found.Unlock()
	logAction.AppendResult("tmdb_id", tmdbID)
	return tmdbID, tmdbID != "", logging.LogErrorInfo{}
}

// CheckToken checks that TMDB takes the token
func CheckToken(ctx context.Context, token string) logging.LogErrorInfo {
	return get(ctx, strings.TrimSpace(token), "/authentication", nil)
}

// get reads a TMDB API path into out. A Read Access Token is sent as a bearer token, an API key in the query.
func get(ctx context.Context, token, apiPath string, out any) logging.LogErrorInfo {
	headers := map[string]string{"Accept": "application/json", "User-Agent": "aura/" + config.AppVersion}
	requestURL := APIURL + apiPath
	if isReadAccessToken(token) {
		headers["Authorization"] = "Bearer " + token
	} else {
		separator := "?"
		if strings.Contains(apiPath, "?") {
			separator = "&"
		}
		requestURL += separator + "api_key=" + url.QueryEscape(token)
	}

	resp, body, Err := httpx.MakeHTTPRequest(ctx, requestURL, http.MethodGet, headers, 30, nil, "TMDB")
	if Err.Message != "" {
		return Err
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return logging.LogErrorInfo{Message: "TMDB didn't accept the token", Help: "Check the TMDB token in Settings > TMDB",
			Detail: map[string]any{"status_code": resp.StatusCode}}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return logging.LogErrorInfo{Message: fmt.Sprintf("TMDB returned %d", resp.StatusCode), Help: "Try again later",
			Detail: map[string]any{"status_code": resp.StatusCode}}
	}
	if out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			return logging.LogErrorInfo{Message: "Failed to read the TMDB response", Detail: map[string]any{"error": err.Error()}}
		}
	}
	return logging.LogErrorInfo{}
}

// isReadAccessToken is whether the token is TMDB's long Read Access Token, not the short API key
func isReadAccessToken(token string) bool {
	return strings.Count(token, ".") == 2
}
