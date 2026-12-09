package utils

import (
	"aura/config"
	"aura/models"
	"fmt"
	maps0 "maps"
	"regexp"
	"strings"
	"time"
)

var templateVarRegex = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)

// RenderTemplate replaces {{Variable}} tokens with values from vars.
// Unknown variables are left unchanged.
func RenderTemplate(input string, vars map[string]string) string {
	if input == "" {
		return input
	}

	return templateVarRegex.ReplaceAllStringFunc(input, func(token string) string {
		m := templateVarRegex.FindStringSubmatch(token)
		if len(m) < 2 {
			return token
		}
		key := strings.TrimSpace(m[1])
		if val, ok := vars[key]; ok {
			return val
		}
		return token
	})
}

func MergeTemplateVars(maps ...map[string]string) map[string]string {
	out := make(map[string]string)
	for _, m := range maps {
		maps0.Copy(out, m)
	}
	return out
}

func BaseTemplateVars() map[string]string {
	return map[string]string{
		"AppName":         config.AppName,
		"AppVersion":      config.AppVersion,
		"AppPort":         fmt.Sprintf("%d", config.AppPort),
		"AppAuthor":       config.AppAuthor,
		"AppLicense":      config.AppLicense,
		"MediaServerName": config.MediaServerName,
		"MediaServerType": config.Current.MediaServer.Type,
		"Timestamp":       time.Now().Format("2006-01-02 15:04:05"),
		"NewLine":         "\n",
		"Tab":             "\t",
	}
}

func TemplateVars_AppStartup(appName, appVersion string, appPort int) map[string]string {
	servers := MediaServerNames()
	label := "Media Server"
	if len(servers) > 1 {
		label = "Media Servers"
	}
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaServers":     strings.Join(servers, ", "),
			"MediaServerLabel": label,
		},
	)
}

// MediaServerNames is each media server aura uses with its type, like "MooseBoxx (Plex)", the main one first
func MediaServerNames() []string {
	named := func(name, serverType string) string {
		if name == "" {
			return serverType
		}
		return name + " (" + serverType + ")"
	}
	// The main server's name is the one it reports
	mainName := config.MediaServerName
	if mainName == "" {
		mainName = config.Current.MediaServer.Name
	}
	names := []string{named(mainName, config.Current.MediaServer.Type)}
	for _, server := range config.Current.MediaServers {
		if server.Enabled && !server.IsMain() {
			names = append(names, named(server.Name, server.Type))
		}
	}
	return names
}

func TemplateVars_TestNotification() map[string]string {
	return MergeTemplateVars(
		BaseTemplateVars(),
	)
}

func TemplateVars_Autodownload(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, image models.ImageFile, reasonTitle string, reason string) map[string]string {
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaItemTitle":        mediaItem.Title,
			"MediaItemYear":         fmt.Sprintf("%d", mediaItem.Year),
			"MediaItemTMDBID":       mediaItem.TMDB_ID,
			"MediaItemLibraryTitle": mediaItem.LibraryTitle,
			"MediaItemRatingKey":    mediaItem.RatingKey,
			"MediaItemType":         mediaItem.Type,
			"SetID":                 setItem.ID,
			"SetTitle":              setItem.Title,
			"SetType":               setItem.Type,
			"SetCreator":            setItem.Creator,
			"ImageName":             GetFileDownloadName(mediaItem.Title, image),
			"ImageType":             image.Type,
			"ReasonTitle":           reasonTitle,
			"Reason":                reason,
		},
	)
}

// TemplateVars_NewSetsAvailableForIgnoredItems is the variables of an ignored item that has sets now.
// sets is every set, or only the new ones when newSets is true.
func TemplateVars_NewSetsAvailableForIgnoredItems(mediaItem models.MediaItem, sets []models.SetRef, newSets bool) map[string]string {
	count := countText(len(sets), "set", "sets")
	title := "Sets Now Available"
	reason := fmt.Sprintf("%s now has %s on MediUX. You ignored it until a set was available, so %s is no longer ignoring it.", mediaItem.Title, count, config.AppName)
	listTitle := "Sets"
	if newSets {
		count = countText(len(sets), "new set", "new sets")
		title = "New Sets Available"
		reason = fmt.Sprintf("%s has %s on MediUX since you ignored it, so %s is no longer ignoring it.", mediaItem.Title, count, config.AppName)
		listTitle = "New Sets"
	}
	if len(sets) == 1 {
		listTitle = strings.TrimSuffix(listTitle, "s")
	}
	if len(sets) > 0 {
		reason += "\n\n" + listTitle + ":\n" + bulletList(setList(sets, ignoredItemSetsListed))
	}
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaItemTitle":        mediaItem.Title,
			"MediaItemYear":         fmt.Sprintf("%d", mediaItem.Year),
			"MediaItemTMDBID":       mediaItem.TMDB_ID,
			"MediaItemLibraryTitle": mediaItem.LibraryTitle,
			"MediaItemRatingKey":    mediaItem.RatingKey,
			"MediaItemType":         mediaItem.Type,
			"SetCount":              fmt.Sprintf("%d", len(sets)),
			"SetCountText":          count,
			"ReasonTitle":           title,
			"Reason":                reason,
		},
	)
}

// ignoredItemSetsListed is how many sets an ignored item's notification lists
const ignoredItemSetsListed = 5

// setList is "Title by creator" for each set, up to limit, then "and 3 more"
func setList(sets []models.SetRef, limit int) []string {
	lines := []string{}
	for _, set := range sets[:min(len(sets), limit)] {
		lines = append(lines, fmt.Sprintf("%s by %s", set.Title, set.Creator))
	}
	if len(sets) > limit {
		lines = append(lines, fmt.Sprintf("and %d more", len(sets)-limit))
	}
	return lines
}

// TemplateVars_NewSetsAvailableForSavedItems is the variables of a watched saved item's new sets, and the sets you have saved
func TemplateVars_NewSetsAvailableForSavedItems(mediaItem models.MediaItem, newSets, saved []models.SetRef) map[string]string {
	count := countText(len(newSets), "new set", "new sets")
	listTitle := "New Sets"
	if len(newSets) == 1 {
		listTitle = "New Set"
	}
	reason := fmt.Sprintf("%s has %s on MediUX since %s last checked.\n\n%s:\n%s", mediaItem.Title, count, config.AppName, listTitle, bulletList(setList(newSets, ignoredItemSetsListed)))
	switch savedLines := setList(saved, len(saved)); len(savedLines) {
	case 0:
	case 1:
		reason += "\n\nSaved: " + savedLines[0]
	default:
		reason += "\n\nSaved:\n" + bulletList(savedLines)
	}
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaItemTitle":        mediaItem.Title,
			"MediaItemYear":         fmt.Sprintf("%d", mediaItem.Year),
			"MediaItemTMDBID":       mediaItem.TMDB_ID,
			"MediaItemLibraryTitle": mediaItem.LibraryTitle,
			"MediaItemRatingKey":    mediaItem.RatingKey,
			"MediaItemType":         mediaItem.Type,
			"SetCount":              fmt.Sprintf("%d", len(newSets)),
			"SetCountText":          count,
			"ReasonTitle":           "New Sets Available",
			"Reason":                reason,
		},
	)
}

// TemplateVars_CheckForMediaItemChangesJob is the variables of an item that isn't on the main media server anymore.
// saved is its saved sets, ignored is whether aura stopped ignoring it.
func TemplateVars_CheckForMediaItemChangesJob(mediaItem models.MediaItem, saved []models.SetRef, ignored bool) map[string]string {
	server := config.MediaServerName
	if server == "" {
		server = config.Current.MediaServer.Name
	}
	where := fmt.Sprintf("in %s on %s", mediaItem.LibraryTitle, server)
	if server == "" {
		where = fmt.Sprintf("in %s on your media server", mediaItem.LibraryTitle)
	}
	reason := fmt.Sprintf("%s wasn't found %s.", mediaItem.Title, where)
	action := fmt.Sprintf("It has saved sets, so %s is keeping them.", config.AppName)
	moreInfo := "Check that it still exists. If it was removed, delete its saved sets on the Saved Items page."
	if ignored {
		reason = fmt.Sprintf("%s wasn't found %s, so %s stopped ignoring it.", mediaItem.Title, where, config.AppName)
		action = ""
		moreInfo = "If it comes back and you still want it ignored, ignore it again."
	}
	text := strings.TrimSpace(strings.Join([]string{reason, action, moreInfo}, " "))
	text = strings.ReplaceAll(text, "  ", " ")
	switch lines := setList(saved, len(saved)); len(lines) {
	case 0:
	case 1:
		text += "\n\nSaved: " + lines[0]
	default:
		text += "\n\nSaved:\n" + bulletList(lines)
	}
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaItemTitle":        mediaItem.Title,
			"MediaItemYear":         fmt.Sprintf("%d", mediaItem.Year),
			"MediaItemTMDBID":       mediaItem.TMDB_ID,
			"MediaItemLibraryTitle": mediaItem.LibraryTitle,
			"MediaItemRatingKey":    mediaItem.RatingKey,
			"MediaItemType":         mediaItem.Type,
			"ReasonTitle":           "Item Missing from Media Server",
			"Reason":                text,
			"Action":                action,
			"MoreInfo":              moreInfo,
		},
	)
}

func TemplateVars_SonarrNotification(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, image models.ImageFile, reasonTitle string, reason string, result string) map[string]string {
	return MergeTemplateVars(
		BaseTemplateVars(),
		map[string]string{
			"MediaItemTitle":        mediaItem.Title,
			"MediaItemYear":         fmt.Sprintf("%d", mediaItem.Year),
			"MediaItemTMDBID":       mediaItem.TMDB_ID,
			"MediaItemLibraryTitle": mediaItem.LibraryTitle,
			"MediaItemRatingKey":    mediaItem.RatingKey,
			"MediaItemType":         mediaItem.Type,
			"SetID":                 setItem.ID,
			"SetTitle":              setItem.Title,
			"SetType":               setItem.Type,
			"SetCreator":            setItem.Creator,
			"ImageName":             GetFileDownloadName(mediaItem.Title, image),
			"ImageType":             image.Type,
			"ReasonTitle":           reasonTitle,
			"Reason":                reason,
			"Result":                result,
		},
	)
}
