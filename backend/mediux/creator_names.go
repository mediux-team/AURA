package mediux

import (
	_ "embed"
	"encoding/json"
	"maps"
	"strings"
	"sync"

	"golang.org/x/text/unicode/norm"
)

// MediUX's list of accounts renamed when mediux.pro moved to mediux.io, that aren't in the creator index
//
//go:embed legacy_usernames.json
var renamedAccountsJSON []byte

// renamedAccounts is the new username of each renamed account, by its old username
var renamedAccounts = sync.OnceValue(func() map[string]string {
	var list struct {
		Users []struct {
			LegacyUsername string `json:"legacyUsername"`
			Username       string `json:"username"`
		} `json:"users"`
	}
	_ = json.Unmarshal(renamedAccountsJSON, &list)

	// An old username that is now someone's username stays theirs
	newNames := map[string]bool{}
	for _, user := range list.Users {
		newNames[normalizeUsername(user.Username)] = true
	}
	renamed := map[string]string{}
	for _, user := range list.Users {
		old := normalizeUsername(user.LegacyUsername)
		if old != "" && user.Username != "" && !newNames[old] {
			renamed[old] = user.Username
		}
	}
	return renamed
})

// The usernames in MediUX's creator index, by lowercase username, old username and ID
var indexNames = struct {
	sync.RWMutex
	current map[string]string
	legacy  map[string]string
	byID    map[string]string
}{}

// keepIndexNames keeps the usernames of every creator in the index. Without the whole index, the ones kept before stay.
func keepIndexNames(creators []apiDirectoryCreator, wholeIndex bool) {
	indexNames.Lock()
	defer indexNames.Unlock()
	current, legacy, byID := map[string]string{}, map[string]string{}, map[string]string{}
	if !wholeIndex {
		maps.Copy(current, indexNames.current)
		maps.Copy(legacy, indexNames.legacy)
		maps.Copy(byID, indexNames.byID)
	}
	for _, creator := range creators {
		if creator.Username == "" {
			continue
		}
		current[normalizeUsername(creator.Username)] = creator.Username
		if creator.ID != "" {
			byID[creator.ID] = creator.Username
		}
	}
	for _, creator := range creators {
		if creator.LegacyUsername == nil || creator.Username == "" {
			continue
		}
		// An old username that is now someone's username stays theirs
		if old := normalizeUsername(*creator.LegacyUsername); old != "" {
			if _, taken := current[old]; !taken {
				legacy[old] = creator.Username
			}
		}
	}
	indexNames.current, indexNames.legacy, indexNames.byID = current, legacy, byID
}

// normalizeUsername is how MediUX compares usernames: NFC, trimmed and lowercase
func normalizeUsername(username string) string {
	return strings.ToLower(norm.NFC.String(strings.TrimSpace(username)))
}

// CurrentUsername is a creator's username on MediUX now. Old mediux.pro usernames are mapped to the new one.
// A username MediUX doesn't know is returned as it is.
func CurrentUsername(username string) string {
	name := normalizeUsername(username)
	indexNames.RLock()
	current, isCurrent := indexNames.current[name]
	renamed, isLegacy := indexNames.legacy[name]
	indexNames.RUnlock()
	switch {
	case isCurrent:
		return current
	case isLegacy:
		return renamed
	}
	if renamed, found := renamedAccounts()[name]; found {
		return renamed
	}
	return strings.TrimSpace(username)
}

// creatorKey is the creator's /users/{key} path segment, their current username in lowercase
func creatorKey(username string) string {
	return strings.ToLower(CurrentUsername(username))
}

// validCreatorKey is whether MediUX takes the key in a path. Old usernames with dots, spaces or accents aren't.
func validCreatorKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}
