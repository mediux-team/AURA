package models

import (
	"slices"
	"strings"
)

// FavoriteImageTypes are the image types that can have their own favorite creator list
var FavoriteImageTypes = []string{"poster", "backdrop", "season_poster", "special_season_poster", "titlecard"}

// FavoriteOrder is the favorite creators ranked best first, and the image types with their own list
type FavoriteOrder struct {
	Main   []string            // The Favorite Creators, then followed creators
	ByType map[string][]string // A type's own list, then followed creators
}

// For is the creators for the image type, best first. Collection posters and backdrops use the poster and backdrop lists.
func (o FavoriteOrder) For(imageType string) []string {
	imageType = strings.TrimPrefix(imageType, "collection_")
	if list, found := o.ByType[imageType]; found {
		return list
	}
	return o.Main
}

// Rank is the creator's rank for the image type from 0, a creator who isn't in its list ranks last
func (o FavoriteOrder) Rank(imageType, username string) int {
	list := o.For(imageType)
	if i := slices.IndexFunc(list, func(name string) bool { return strings.EqualFold(name, username) }); i != -1 {
		return i
	}
	return len(list)
}

// All is every creator in any list, the main list first
func (o FavoriteOrder) All() []string {
	all := slices.Clone(o.Main)
	for _, imageType := range FavoriteImageTypes {
		for _, username := range o.ByType[imageType] {
			if !slices.ContainsFunc(all, func(name string) bool { return strings.EqualFold(name, username) }) {
				all = append(all, username)
			}
		}
	}
	return all
}

// Has is whether the creator is in any list
func (o FavoriteOrder) Has(username string) bool {
	return slices.ContainsFunc(o.All(), func(name string) bool { return strings.EqualFold(name, username) })
}
