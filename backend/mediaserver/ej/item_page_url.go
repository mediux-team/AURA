package ej

import (
	"aura/logging"
	"aura/models"
	"aura/utils/httpx"
	"context"
	"net/url"
	"path"
	"sync"
)

// The server ID of each server URL, it never changes
var serverIDs sync.Map

// ItemPageURL is the item's page in the Emby or Jellyfin web app
func (ej *EJ) ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo) {
	if item.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	serverID, ok := serverIDs.Load(ej.Config.URL)
	if !ok {
		id, Err := ej.serverID(ctx)
		if Err.Message != "" {
			return "", Err
		}
		serverIDs.Store(ej.Config.URL, id)
		serverID = id
	}
	base := ej.Config.WebURL()
	query := "id=" + url.QueryEscape(item.RatingKey) + "&serverId=" + url.QueryEscape(serverID.(string))
	if ej.Config.Type == "Jellyfin" {
		return base + "/web/#/details?" + query, logging.LogErrorInfo{}
	}
	return base + "/web/index.html#!/item?" + query, logging.LogErrorInfo{}
}

// CollectionPageURL is the collection's page in the Emby or Jellyfin web app, the same as an item's
func (ej *EJ) CollectionPageURL(ctx context.Context, collection models.CollectionItem) (string, logging.LogErrorInfo) {
	return ej.ItemPageURL(ctx, models.MediaItem{RatingKey: collection.RatingKey})
}

// serverID is the Emby or Jellyfin server's ID
func (ej *EJ) serverID(ctx context.Context) (string, logging.LogErrorInfo) {
	u, err := url.Parse(ej.Config.URL)
	if err != nil {
		message, help, detail := logging.Error_BaseUrlParsing(err)
		return "", logging.LogErrorInfo{Message: message, Help: help, Detail: detail}
	}
	u.Path = path.Join(u.Path, "System", "Info")
	_, respBody, Err := makeRequest(ctx, ej.Config, u.String(), "GET", nil)
	if Err.Message != "" {
		return "", Err
	}
	var info struct {
		ID string `json:"Id"`
	}
	if Err = httpx.DecodeResponseToJSON(ctx, respBody, &info, "Server Info"); Err.Message != "" {
		return "", Err
	}
	if info.ID == "" {
		return "", logging.LogErrorInfo{Message: ej.Config.Type + " didn't say its server ID"}
	}
	return info.ID, logging.LogErrorInfo{}
}
