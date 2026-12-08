package sonarr_radarr

import (
	"aura/config"
	"aura/logging"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/http"
)

func makeRequest(ctx context.Context, app config.Config_SonarrRadarrApp, url string, method string, body []byte) (resp *http.Response, respBody []byte, Err logging.LogErrorInfo) {
	// Make the HTTP Headers for this request
	headers := makeAuthHeader(app.ApiToken)

	// Make the HTTP request to Sonarr/Radarr
	resp, respBody, Err = httpx.MakeHTTPRequest(ctx, url, method, headers, 60, body, app.Type)
	if Err.Message != "" {
		return nil, nil, Err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		help := fmt.Sprintf("Check the error from %s below", app.Type)
		switch resp.StatusCode {
		case http.StatusUnauthorized, http.StatusForbidden:
			help = fmt.Sprintf("Check the %s API key in Settings > Sonarr & Radarr", app.Type)
		case http.StatusNotFound:
			help = fmt.Sprintf("Check the %s URL in Settings > Sonarr & Radarr, including any URL base", app.Type)
		}
		return nil, nil, logging.LogErrorInfo{
			Message: fmt.Sprintf("%s answered %s", app.Type, resp.Status),
			Help:    help,
			Detail:  map[string]any{"status_code": resp.StatusCode, "error_body": string(respBody)},
		}
	}

	return resp, respBody, logging.LogErrorInfo{}
}

func makeAuthHeader(token string) (headers map[string]string) {
	headers = make(map[string]string)
	headers["X-Api-Key"] = token
	headers["Accept"] = "application/json"
	return headers
}
