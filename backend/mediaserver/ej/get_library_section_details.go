package ej

import (
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"fmt"
	"net/url"
	"path"
	"strings"
)

func (e *EJ) GetLibrarySectionDetails(ctx context.Context, library *models.LibrarySection) (found bool, Err logging.LogErrorInfo) {
	serverType := e.Config.Type

	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("%s: Fetching Details for Library Section: %s", serverType, library.Title), logging.LevelDebug)
	defer logAction.Complete()

	found = false
	Err = logging.LogErrorInfo{}

	// Construct the URL for the EJ server API request
	u, err := url.Parse(e.Config.URL)
	if err != nil {
		logAction.SetError("Failed to parse base URL", "Ensure the URL is valid", map[string]any{"error": err.Error()})
		return found, *logAction.Error
	}
	u.Path = path.Join(u.Path, "Users", e.Config.UserID, "Items")
	URL := u.String()

	// Make the HTTP Request to EJ
	// Every library's details come from the same lists, they're asked for once a load
	resp, respBody, Err := makeRequest(httpx.Reusable(ctx), e.Config, URL, "GET", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return found, *logAction.Error
	}
	defer resp.Body.Close()

	// Decode the Response
	var ejResp EmbyJellyLibrarySectionsResponse
	Err = httpx.DecodeResponseToJSON(ctx, respBody, &ejResp, fmt.Sprintf("%s Library Sections Response", serverType))
	if Err.Message != "" {
		return found, Err
	}

	unsupportedType := ""
	for _, item := range ejResp.Items {
		if item.CollectionType == "" {
			item.CollectionType = "mixed"
		}
		// The server's other kinds of libraries, like home videos, aren't used
		if item.CollectionType != "movies" && item.CollectionType != "tvshows" && item.CollectionType != "mixed" {
			if strings.EqualFold(item.Name, library.Title) {
				unsupportedType = item.CollectionType
			}
			continue
		}
		if strings.EqualFold(item.Name, library.Title) {
			library.ID = item.ID
			library.Type = map[string]string{
				"movies":  "movie",
				"tvshows": "show",
				"mixed":   "mixed",
			}[item.CollectionType]
			found = true
			break
		}
	}
	switch {
	case unsupportedType != "":
		logAction.SetError(fmt.Sprintf("'%s' is a %s library, aura only uses movie and show libraries", library.Title, unsupportedType),
			fmt.Sprintf("Remove it from the %s libraries in Settings", serverType), map[string]any{"library": library.Title, "collection_type": unsupportedType})
		return found, *logAction.Error
	case !found:
		logAction.SetError("Library section not found", fmt.Sprintf("Ensure the library section '%s' exists on the %s server.", library.Title, serverType), map[string]any{
			"LibrarySectionTitle": library.Title,
		})
	}

	// Get the path for the library section
	u, err = url.Parse(e.Config.URL)
	if err != nil {
		logAction.SetError("Failed to parse base URL for section path", "Ensure the URL is valid", map[string]any{"error": err.Error()})
		return found, *logAction.Error
	}
	u.Path = path.Join(u.Path, "Library", "VirtualFolders")
	URL = u.String()

	// Make the HTTP Request to EJ for section path
	resp, respBody, Err = makeRequest(httpx.Reusable(ctx), e.Config, URL, "GET", nil)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return found, *logAction.Error
	}
	defer resp.Body.Close()

	// Decode the Response for section path
	var pathResps []EmbyJellyVirtualFoldersResponse
	Err = httpx.DecodeResponseToJSON(ctx, respBody, &pathResps, fmt.Sprintf("%s Library Section Path Response", serverType))
	if Err.Message != "" {
		return found, Err
	}

	for _, folder := range pathResps {
		if folder.Name == library.Title {
			// Prefer top-level Locations (present in Jellyfin/Emby virtual folders response)
			if len(folder.Locations) > 0 {
				library.Paths = folder.Locations
			} else if len(folder.PathInfos) > 0 {
				// Backward/alternate payload support
				library.Paths = []string{folder.PathInfos[0].Path}
			}
			break
		}
	}
	if len(library.Paths) > 0 {
		// Update the library section in the config with the path info
		for i, lib := range e.Config.Libraries {
			if lib.Title == library.Title {
				e.Config.Libraries[i].Paths = library.Paths
				break
			}
		}
	}

	if found {
		logAction.SetOutcomef("%s library, %d folders", library.Type, len(library.Paths))
	}
	return found, logging.LogErrorInfo{}
}
