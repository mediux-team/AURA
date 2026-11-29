package silo

import (
	"aura/logging"
	"aura/models"
	"context"
	"net/url"
)

// ItemPageURL is the item's page in the Silo web app
func (s *Silo) ItemPageURL(ctx context.Context, item models.MediaItem) (string, logging.LogErrorInfo) {
	if item.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	return s.Config.WebURL() + "/item/" + url.PathEscape(item.RatingKey), logging.LogErrorInfo{}
}
