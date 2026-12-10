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

// CollectionPageURL is the collection's page in the Silo web app, its library's catalog showing the collection
func (s *Silo) CollectionPageURL(ctx context.Context, collection models.CollectionItem) (string, logging.LogErrorInfo) {
	if collection.RatingKey == "" {
		return "", logging.LogErrorInfo{}
	}
	libraryID, Err := s.libraryID(ctx, collection.LibraryTitle)
	if Err.Message != "" {
		return "", Err
	}
	query := "source=library_collection&collection_id=" + url.QueryEscape(collection.RatingKey) +
		"&title=" + url.QueryEscape(collection.Title) + "&library_id=" + url.QueryEscape(libraryID)
	return s.Config.WebURL() + "/catalog?" + query, logging.LogErrorInfo{}
}
