package mediux

import (
	"aura/config"
	"aura/logging"
	"context"
	"maps"
	"slices"
	"testing"
)

// useIndexNames swaps in the usernames of these creators, as if read from the whole index
func useIndexNames(t *testing.T, creators []apiDirectoryCreator) {
	t.Helper()
	indexNames.RLock()
	current, legacy, byID := indexNames.current, indexNames.legacy, indexNames.byID
	indexNames.RUnlock()
	t.Cleanup(func() {
		indexNames.Lock()
		indexNames.current, indexNames.legacy, indexNames.byID = current, legacy, byID
		indexNames.Unlock()
	})
	keepIndexNames(creators, true)
}

func legacyName(name string) *string { return &name }

func TestCurrentUsernameMapsOldUsernames(t *testing.T) {
	useIndexNames(t, []apiDirectoryCreator{
		{ID: "1", Username: "prestonf22", LegacyUsername: legacyName("preston.f22")},
		{ID: "2", Username: "a"},
		{ID: "3", Username: "Kept", LegacyUsername: legacyName("a")},
	})
	for _, test := range []struct{ username, want string }{
		{"prestonf22", "prestonf22"},
		{" Preston.F22 ", "prestonf22"},        // The index's old username, compared trimmed and in lowercase
		{"zukk.17", "Zukk17"},                  // The list of renamed accounts
		{"clémino62", "cl_mino62"},            // Compared as NFC
		{"a", "a"},                             // A username someone has now stays theirs
		{"brandonsels", "brandonsels"},         // The same, in the list of renamed accounts
		{"never.on.mediux", "never.on.mediux"}, // Unknown usernames are kept
	} {
		if got := CurrentUsername(test.username); got != test.want {
			t.Errorf("CurrentUsername(%q) = %q, want %q", test.username, got, test.want)
		}
	}

	if got := CreatorPageURL("Preston.F22"); got != SiteURL+"/users/prestonf22" {
		t.Errorf("CreatorPageURL = %q, want the new username in lowercase", got)
	}
	if validCreatorKey("never.on.mediux") || !validCreatorKey("look_shinji") {
		t.Error("only lowercase letters, digits and underscores make a valid key")
	}
}

// useStoredCreators swaps the database and config calls for these stored usernames and creator names
func useStoredCreators(t *testing.T, stored []string, previous map[string]string) (renamed map[string]string, savedNames *map[string]string, savedConfig *config.Config) {
	t.Helper()
	before := struct {
		getNames   func(context.Context) (map[string]string, logging.LogErrorInfo)
		saveNames  func(context.Context, map[string]string) logging.LogErrorInfo
		getStored  func(context.Context) ([]string, logging.LogErrorInfo)
		rename     func(context.Context, map[string]string) logging.LogErrorInfo
		saveConfig func(context.Context, config.Config) logging.LogErrorInfo
		current    config.Config
	}{getCreatorNames, saveCreatorNames, getStoredCreators, renameInDatabase, saveRenamedConfig, config.Current}
	t.Cleanup(func() {
		getCreatorNames, saveCreatorNames, getStoredCreators, renameInDatabase, saveRenamedConfig = before.getNames, before.saveNames, before.getStored, before.rename, before.saveConfig
		config.Current = before.current
	})

	renamed, savedNames, savedConfig = map[string]string{}, &map[string]string{}, &config.Config{}
	getCreatorNames = func(context.Context) (map[string]string, logging.LogErrorInfo) {
		return previous, logging.LogErrorInfo{}
	}
	saveCreatorNames = func(_ context.Context, names map[string]string) logging.LogErrorInfo {
		*savedNames = names
		return logging.LogErrorInfo{}
	}
	getStoredCreators = func(context.Context) ([]string, logging.LogErrorInfo) { return stored, logging.LogErrorInfo{} }
	renameInDatabase = func(_ context.Context, renames map[string]string) logging.LogErrorInfo {
		maps.Copy(renamed, renames)
		return logging.LogErrorInfo{}
	}
	saveRenamedConfig = func(_ context.Context, c config.Config) logging.LogErrorInfo {
		*savedConfig = c
		return logging.LogErrorInfo{}
	}
	return renamed, savedNames, savedConfig
}

func TestRenameStoredCreators(t *testing.T) {
	listed := []apiDirectoryCreator{
		{ID: "1", Username: "prestonf22", LegacyUsername: legacyName("preston.f22")},
		{ID: "2", Username: "NewName"},
		{ID: "3", Username: "Kept"},
	}
	useIndexNames(t, listed)
	renamed, savedNames, savedConfig := useStoredCreators(t,
		[]string{"preston.f22", "OldName", "Kept", "zukk.17", "never.on.mediux"},
		map[string]string{"2": "OldName", "3": "Kept"})
	config.Current.UserPreferences.FavoriteCreators = []string{"Kept", "preston.f22", "PrestonF22", "OldName"}
	config.Current.UserPreferences.FavoriteCreatorsByType = map[string][]string{"titlecard": {"OldName", "Kept"}}
	config.Current.UserPreferences.PageViews = map[string]map[string]any{"saved_sets": {"filteredCreators": []any{"preston.f22", "Kept"}}}

	renameStoredCreators(testContext(), listed)

	// Old mediux.pro usernames, and a creator renamed since the last refresh
	want := map[string]string{"preston.f22": "prestonf22", "OldName": "NewName", "zukk.17": "Zukk17"}
	if !maps.Equal(renamed, want) {
		t.Errorf("renamed = %v, want %v", renamed, want)
	}
	if !maps.Equal(*savedNames, map[string]string{"1": "prestonf22", "2": "NewName", "3": "Kept"}) {
		t.Errorf("creator names = %v", *savedNames)
	}

	// A renamed favorite already in the list keeps its best rank
	if got := savedConfig.UserPreferences.FavoriteCreators; !slices.Equal(got, []string{"Kept", "prestonf22", "NewName"}) {
		t.Errorf("favorites = %v", got)
	}
	if got := savedConfig.UserPreferences.FavoriteCreatorsByType["titlecard"]; !slices.Equal(got, []string{"NewName", "Kept"}) {
		t.Errorf("titlecard favorites = %v", got)
	}
	if got := config.Current.UserPreferences.PageViews["saved_sets"]["filteredCreators"]; !slices.Equal(got.([]any), []any{"prestonf22", "Kept"}) {
		t.Errorf("saved sets filter = %v", got)
	}

	// Nothing to rename saves nothing
	renamed, _, savedConfig = useStoredCreators(t, []string{"prestonf22"}, *savedNames)
	renameStoredCreators(testContext(), listed)
	if len(renamed) != 0 || savedConfig.UserPreferences.FavoriteCreators != nil {
		t.Errorf("renamed = %v, config saved = %v", renamed, savedConfig.UserPreferences.FavoriteCreators != nil)
	}
}

func TestOldUsernamesAreOnlyRenamedWithTheWholeIndex(t *testing.T) {
	chunks, missing, mu := creatorIndexServer(t)
	renamed, savedNames, _ := useStoredCreators(t, []string{"look.shinji"}, map[string]string{})
	chunks["a"], chunks["b"] = []string{"lookshinji"}, []string{"Other"}

	mu.Lock()
	missing["b"] = true
	mu.Unlock()
	if _, Err := GetAllCreators(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if len(renamed) != 0 || len(*savedNames) != 0 {
		t.Errorf("renamed = %v with a chunk skipped, want nothing renamed", renamed)
	}

	mu.Lock()
	missing["b"] = false
	mu.Unlock()
	forgetMisses()
	if _, Err := GetAllCreators(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if renamed["look.shinji"] != "lookshinji" {
		t.Errorf("renamed = %v, want look.shinji renamed", renamed)
	}
}
