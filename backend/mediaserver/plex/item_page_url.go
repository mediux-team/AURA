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

// ItemPageURL is the item's page on app.plex.tv, which opens it on this server from anywhere
func (p *Plex) ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo) {
	if item.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	machineID, ok := machineIDs.Load(p.Config.URL)
	if !ok {
		id, Err := p.machineIdentifier(ctx)
		if Err.Message != "" {
			return "", Err
		}
		machineIDs.Store(p.Config.URL, id)
		machineID = id
	}
	return "https://app.plex.tv/desktop/#!/server/" + machineID.(string) + "/details?key=" +
		url.QueryEscape("/library/metadata/"+item.RatingKey), logging.LogErrorInfo{}
}
