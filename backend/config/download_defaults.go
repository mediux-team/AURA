package config

import (
	"slices"
	"strings"
)

// DownloadDefaultsFor is the Download Defaults for an item in the library.
// A library with its own Download Defaults uses them, with the collection image types from DownloadDefaults.
func (prefs Config_UserPreferences) DownloadDefaultsFor(libraryTitle string) []string {
	libraryDefaults, found := prefs.LibraryDownloadDefaults[libraryTitle]
	if !found || len(libraryDefaults) == 0 {
		return slices.Clone(prefs.DownloadDefaults)
	}
	defaults := slices.Clone(libraryDefaults)
	for _, imageType := range prefs.DownloadDefaults {
		if strings.HasPrefix(imageType, "collection_") && !slices.Contains(defaults, imageType) {
			defaults = append(defaults, imageType)
		}
	}
	return defaults
}
