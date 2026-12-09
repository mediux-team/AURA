package mediux

import (
	"aura/config"
	"aura/database"
	"aura/logging"
	"context"
	"maps"
	"strings"
)

// The database and config calls, swapped in tests
var (
	getCreatorNames   = database.GetCreatorNames
	saveCreatorNames  = database.SaveCreatorNames
	getStoredCreators = database.GetStoredCreators
	renameInDatabase  = database.RenameStoredCreators
	saveRenamedConfig = func(ctx context.Context, c config.Config) logging.LogErrorInfo { return c.Save(ctx) }
)

// renameStoredCreators changes the creator usernames aura keeps to the ones MediUX has now:
// mediux.pro usernames renamed by the move to mediux.io, and creators renamed since the last refresh.
// listed is the whole creator index.
func renameStoredCreators(ctx context.Context, listed []apiDirectoryCreator) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Renaming Old Creator Usernames", logging.LevelDebug)
	defer logAction.Complete()

	previous, Err := getCreatorNames(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}

	// Creators renamed since the last refresh, by their old username
	renamedSince := map[string]string{}
	names := map[string]string{}
	for _, creator := range listed {
		if creator.ID == "" || creator.Username == "" {
			continue
		}
		names[creator.ID] = creator.Username
		if old, found := previous[creator.ID]; found && normalizeUsername(old) != normalizeUsername(creator.Username) {
			renamedSince[normalizeUsername(old)] = creator.Username
		}
	}
	newName := func(username string) (string, bool) {
		return renamedUsername(username, renamedSince)
	}

	stored, Err := getStoredCreators(ctx)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}
	renames := map[string]string{}
	for _, username := range stored {
		if renamed, found := newName(username); found {
			renames[username] = renamed
		}
	}
	if Err := renameInDatabase(ctx, renames); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}

	configRenames, Err := renameConfigCreators(ctx, newName)
	if Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}

	// Kept only once everything is renamed, so a failed run tries again next time
	if Err := saveCreatorNames(ctx, names); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return
	}
	renamed := maps.Clone(renames)
	maps.Copy(renamed, configRenames)
	logAction.SetOutcomef("%d old usernames renamed", len(renamed))
	if len(renames) > 0 {
		logAction.AppendResult("renamed", renames)
	}
	if len(configRenames) > 0 {
		logAction.AppendResult("renamed_in_settings", configRenames)
	}
}

// renamedUsername is a stored username's new one, if MediUX renamed it. A username someone has now is never renamed.
func renamedUsername(username string, renamedSince map[string]string) (string, bool) {
	name := normalizeUsername(username)
	indexNames.RLock()
	_, isCurrent := indexNames.current[name]
	indexNames.RUnlock()
	if name == "" || isCurrent {
		return "", false
	}
	renamed, found := renamedSince[name]
	if !found {
		renamed = CurrentUsername(username)
	}
	if normalizeUsername(renamed) == name {
		return "", false
	}
	return renamed, true
}

// renameConfigCreators renames old usernames in the Favorite Creators and the Saved Sets creator filter
func renameConfigCreators(ctx context.Context, newName func(string) (string, bool)) (map[string]string, logging.LogErrorInfo) {
	// Only one config update at a time, so updates can't overwrite each other
	config.UpdateLock.Lock()
	defer config.UpdateLock.Unlock()

	newConfig := config.Current.Clone()
	renames := map[string]string{}
	rename := func(username string) string {
		if renamed, found := newName(username); found {
			renames[username] = renamed
			return renamed
		}
		return username
	}

	// A renamed favorite already in the list keeps its best rank
	favorites := []string{}
	seen := map[string]bool{}
	for _, username := range newConfig.UserPreferences.FavoriteCreators {
		username = rename(username)
		if seen[strings.ToLower(username)] {
			continue
		}
		seen[strings.ToLower(username)] = true
		favorites = append(favorites, username)
	}
	newConfig.UserPreferences.FavoriteCreators = favorites

	// The same for each image type's own list
	for imageType, usernames := range newConfig.UserPreferences.FavoriteCreatorsByType {
		list := []string{}
		seen := map[string]bool{}
		for _, username := range usernames {
			username = rename(username)
			if seen[strings.ToLower(username)] {
				continue
			}
			seen[strings.ToLower(username)] = true
			list = append(list, username)
		}
		newConfig.UserPreferences.FavoriteCreatorsByType[imageType] = list
	}

	if view, found := newConfig.UserPreferences.PageViews["saved_sets"]; found {
		if filtered, isList := view["filteredCreators"].([]any); isList {
			creators := make([]any, len(filtered))
			for i, value := range filtered {
				creators[i] = value
				if username, isString := value.(string); isString {
					creators[i] = rename(username)
				}
			}
			view["filteredCreators"] = creators
		}
	}

	if len(renames) == 0 {
		return renames, logging.LogErrorInfo{}
	}
	if Err := saveRenamedConfig(ctx, newConfig); Err.Message != "" {
		return renames, Err
	}
	config.Current = newConfig
	return renames, logging.LogErrorInfo{}
}
