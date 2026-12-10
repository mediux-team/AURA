package plex

import (
	"aura/logging"
	"aura/models"
	"context"
	"net/url"
	"sync"
)

// The Plex server ID of each server URL, it never changes
var machineIDs sync.Map

// ItemPageURL is the item's page in Plex Web at the External URL, or on app.plex.tv, which opens it on this server from anywhere
func (p *Plex) ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo) {
	if item.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	return p.pageURL(ctx, "/library/metadata/"+item.RatingKey)
}

// CollectionPageURL is the collection's page in Plex Web, which Plex opens by its collections key
func (p *Plex) CollectionPageURL(ctx context.Context, collection models.CollectionItem) (string, logging.LogErrorInfo) {
	if collection.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	return p.pageURL(ctx, "/library/collections/"+collection.RatingKey)
}

// pageURL is the Plex Web page for the key
func (p *Plex) pageURL(ctx context.Context, key string) (string, logging.LogErrorInfo) {
	machineID, ok := machineIDs.Load(p.Config.URL)
	if !ok {
		id, Err := p.machineIdentifier(ctx)
		if Err.Message != "" {
			return "", Err
		}
		machineIDs.Store(p.Config.URL, id)
		machineID = id
	}
	page := "#!/server/" + machineID.(string) + "/details?key=" + url.QueryEscape(key)
	if p.Config.ExternalURL != "" {
		return p.Config.WebURL() + "/web/index.html" + page, logging.LogErrorInfo{}
	}
	return "https://app.plex.tv/desktop/" + page, logging.LogErrorInfo{}
}
