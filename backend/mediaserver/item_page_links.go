package mediaserver

import (
	"aura/cache"
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
)

// ItemPageLink is an item's page in one media server's web app
type ItemPageLink struct {
	ServerName string `json:"server_name"`
	ServerType string `json:"server_type"`
	URL        string `json:"url"`
	Main       bool   `json:"main,omitempty"` // The main media server
}

// Creates the client of each media server for its links. Replaced in tests.
var newLinkClient = NewMediaServerClient

// CollectionPageLinks is the collection's page on the main media server. aura only has the main server's collections.
func CollectionPageLinks(ctx context.Context, collection models.CollectionItem) []ItemPageLink {
	links := []ItemPageLink{}
	main := config.Current.MediaServer
	msClient, Err := newLinkClient(&main)
	if Err.Message != "" {
		return links
	}
	url, Err := msClient.CollectionPageURL(ctx, collection)
	if Err.Message != "" || url == "" {
		logging.Event(ctx, logging.LevelDebug, "Couldn't link to the collection", map[string]any{"media_server": main.Name, "error": Err.Message})
		return links
	}
	return append(links, ItemPageLink{ServerName: main.Name, ServerType: main.Type, URL: url, Main: true})
}

// ItemPageLinks are the item's pages on the main media server and every other enabled one that has it, main first.
// A server whose link can't be worked out is left out.
func ItemPageLinks(ctx context.Context, mainItem models.MediaItem) []ItemPageLink {
	links := []ItemPageLink{}
	main := config.Current.MediaServer
	if msClient, Err := newLinkClient(&main); Err.Message == "" {
		if url, Err := msClient.ItemPageURL(ctx, mainItem); Err.Message == "" && url != "" {
			links = append(links, ItemPageLink{ServerName: main.Name, ServerType: main.Type, URL: url, Main: true})
		} else if Err.Message != "" {
			logging.Event(ctx, logging.LevelDebug, "Couldn't link to the item", map[string]any{"media_server": main.Name, "error": Err.Message})
		}
	}

	// The other media servers are matched by TMDB ID
	if mainItem.TMDB_ID == "" {
		return links
	}
	for _, server := range otherMediaServers(nil) {
		item, _, found := findInLibraryStore(cache.ServerLibraryStore(server.ID), mappedLibraries(server, mainItem.LibraryTitle), mainItem)
		if !found {
			continue
		}
		msClient, Err := newLinkClient(&server)
		if Err.Message != "" {
			continue
		}
		url, Err := msClient.ItemPageURL(ctx, item)
		if Err.Message != "" || url == "" {
			logging.Event(ctx, logging.LevelDebug, "Couldn't link to the item", map[string]any{"media_server": server.Name, "error": Err.Message})
			continue
		}
		links = append(links, ItemPageLink{ServerName: server.Name, ServerType: server.Type, URL: url})
	}
	return links
}
