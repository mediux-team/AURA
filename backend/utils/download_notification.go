package utils

import (
	"aura/config"
	"aura/models"
	"fmt"
	"slices"
	"strings"
	"time"
)

// DownloadOutcome is what a Download Queue job did with one set
type DownloadOutcome struct {
	Applied       []models.ImageFile // The images that were applied
	Failed        []models.ImageFile // The images that failed
	FailedReasons []string           // Why each of Failed failed, in the same order
	Errors        []string           // Why each image failed, or why the set couldn't be downloaded
	Warnings      []string
	Retrying      bool          // aura tries the failed images again automatically
	RetryIn       time.Duration // How long until it does
	GaveUp        bool          // aura retried as many times as it does, and won't again
	Tries         int           // How many times aura retried it, when it gave up
	Redownload    bool          // It isn't retried, it's downloaded again from its set, like a collection's images
}

// Empty is whether nothing was applied and nothing failed, which doesn't send a notification
func (o DownloadOutcome) Empty() bool {
	return len(o.Applied) == 0 && len(o.Failed) == 0 && len(o.Errors) == 0
}

// PartialResult is a warning when some images were applied and others failed, otherwise the Result
func (o DownloadOutcome) PartialResult() string {
	if len(o.Applied) > 0 && len(o.Failed) > 0 {
		return ResultWarning
	}
	return o.Result()
}

// Results of a download, for the notification's color
const (
	ResultSuccess = "success"
	ResultWarning = "warning"
	ResultError   = "error"
)

// Result is success, warning or error
func (o DownloadOutcome) Result() string {
	switch {
	case len(o.Errors) > 0:
		return ResultError
	case len(o.Warnings) > 0:
		return ResultWarning
	default:
		return ResultSuccess
	}
}

// OnlyImage is the job's image when it had just one
func (o DownloadOutcome) OnlyImage() (models.ImageFile, bool) {
	switch {
	case len(o.Applied) == 1 && len(o.Failed) == 0:
		return o.Applied[0], true
	case len(o.Applied) == 0 && len(o.Failed) == 1:
		return o.Failed[0], true
	}
	return models.ImageFile{}, false
}

func (o DownloadOutcome) failedCount() int {
	return max(len(o.Failed), len(o.Errors))
}

// failedTitle is how many of the noun failed, such as "3 of 9 Images Failed"
func (o DownloadOutcome) failedTitle(noun string) string {
	failed := o.failedCount()
	total := max(len(o.Applied)+len(o.Failed), failed)
	switch {
	case total <= 1:
		return noun + " Failed"
	case failed == total:
		return fmt.Sprintf("All %d %ss Failed", total, noun)
	default:
		return fmt.Sprintf("%d of %d %ss Failed", failed, total, noun)
	}
}

// failedReason lists the failures and warnings, and whether aura tries them again
func (o DownloadOutcome) failedReason() string {
	parts := []string{"Failed:\n" + bulletList(o.Errors)}
	if len(o.Warnings) > 0 {
		parts = append(parts, "Warnings:\n"+bulletList(o.Warnings))
	}
	parts = append(parts, o.retryLine())
	return strings.Join(parts, "\n\n")
}

// withWarnings adds the warnings to a reason
func (o DownloadOutcome) withWarnings(reason string) string {
	if len(o.Warnings) == 0 {
		return reason
	}
	return reason + "\n\nWarnings:\n" + bulletList(o.Warnings)
}

func bulletList(lines []string) string {
	return "- " + strings.Join(lines, "\n- ")
}

func countText(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func imageNames(mediaItem models.MediaItem, images []models.ImageFile) []string {
	names := []string{}
	for _, image := range images {
		names = append(names, GetFileDownloadName(mediaItem.Title, image))
	}
	return names
}

func downloadVars(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, reasonTitle, reason string) map[string]string {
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
			"ReasonTitle":           reasonTitle,
			"Reason":                reason,
			"Note":                  "",
		},
	)
}

// setVars is the variables of a set applied from the Download Queue, success is the reason when nothing went wrong
func setVars(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome, applied, success string) map[string]string {
	switch o.Result() {
	case ResultError:
		return downloadVars(mediaItem, setItem, o.failedTitle("Image"), o.failedReason())
	case ResultWarning:
		return downloadVars(mediaItem, setItem, applied+" With Warnings", o.withWarnings(success))
	default:
		return downloadVars(mediaItem, setItem, applied, success)
	}
}

// TemplateVars_DownloadQueue is the variables of a set from the Download window, Add to Queue, Upgrades, Retry or Redownload
func TemplateVars_DownloadQueue(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	success := "The image was applied."
	if len(o.Applied) != 1 {
		success = fmt.Sprintf("All %d images were applied.", len(o.Applied))
	}
	return setVars(mediaItem, setItem, o, "Set Applied", success)
}

// TemplateVars_DownloadWindow is the variables of a set from the Download window
func TemplateVars_DownloadWindow(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	return imagesVars(mediaItem, setItem, o, nil, downloadedWords)
}

// TemplateVars_Redownload is the variables of a saved set downloaded again from the Saved Items page
func TemplateVars_Redownload(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	return imagesVars(mediaItem, setItem, o, nil, redownloadedWords)
}

// TemplateVars_Upgrade is the variables of a set an upgrade moved image types to, with why and the saved sets it removed
func TemplateVars_Upgrade(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	vars := imagesVars(mediaItem, setItem, o, upgradeWhy(mediaItem, setItem), downloadedWords)
	notes := []string{}
	for _, creator := range setItem.RemovedSets {
		notes = append(notes, creator+"'s set was removed from your saved sets, as it has no image types left.")
	}
	vars["Note"] = strings.Join(notes, "\n")
	return vars
}

// upgradeTypeNames is each image type's name in an upgrade's why
var upgradeTypeNames = map[string]string{
	"poster":                "Poster",
	"backdrop":              "Backdrop",
	"season_poster":         "Season Posters",
	"special_season_poster": "Specials Poster",
	"titlecard":             "Titlecards",
}

// upgradeWhy is a line for each creator the set's types moved from, and one for the types the item didn't have
func upgradeWhy(mediaItem models.MediaItem, setItem models.DBPosterSetDetail) []string {
	type group struct {
		from     string
		favorite bool
		typeList bool // The types' own favorite creator lists ranked them
		types    []string
	}
	groups := []group{}
	added := []string{}
	for _, u := range setItem.Upgrades {
		name := upgradeTypeNames[u.Type]
		if name == "" {
			name = u.Type
		}
		if u.FromCreator == "" {
			added = append(added, name)
			continue
		}
		i := slices.IndexFunc(groups, func(g group) bool { return g.from == u.FromCreator && g.typeList == u.TypeList })
		if i == -1 {
			groups = append(groups, group{from: u.FromCreator, favorite: u.FromFavorite, typeList: u.TypeList})
			i = len(groups) - 1
		}
		groups[i].types = append(groups[i].types, name)
	}
	lines := []string{}
	for _, g := range groups {
		line := fmt.Sprintf("Moved %s from %s to %s", joinNames(g.types), g.from, setItem.Creator)
		if g.favorite && g.typeList {
			line += ", who ranks higher in your favorite creators for " + joinNames(g.types)
		} else if g.favorite {
			line += ", who ranks higher in your favorite creators"
		}
		lines = append(lines, line+".")
	}
	if len(added) > 0 {
		lines = append(lines, fmt.Sprintf("Added %s, which %s didn't have yet.", joinNames(added), mediaItem.Title))
	}
	return lines
}

// downloadWords are the words for what happened to the images, like "Downloaded" or "Redownloaded", and the header's "Failed to Download"
type downloadWords struct{ title, past, verb, titleVerb string }

var (
	downloadedWords   = downloadWords{"Downloaded", "downloaded", "download", "Download"}
	redownloadedWords = downloadWords{"Redownloaded", "redownloaded", "redownload", "Redownload"}
)

// imagesVars is the variables of a set's images: the intro lines, what was downloaded and what failed
func imagesVars(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome, intro []string, words downloadWords) map[string]string {
	applied, failed := len(o.Applied), len(o.Failed)
	paragraphs := []string{}
	if len(intro) > 0 {
		paragraphs = append(paragraphs, strings.Join(intro, "\n"))
	}
	if applied > 0 {
		paragraphs = append(paragraphs, imageSummary(o.Applied, "was successfully "+words.past+".", "were successfully "+words.past+"."))
	}
	if failed > 0 {
		paragraphs = append(paragraphs, imageSummary(o.Failed, "failed to "+words.verb+".", "failed to "+words.verb+"."))
	}
	if failed > 0 || len(o.Errors) > 0 {
		paragraphs = append(paragraphs, o.failureReasons()+"\n"+o.retryLine())
	}
	if len(o.Warnings) > 0 {
		paragraphs = append(paragraphs, "Warnings:\n"+bulletList(o.Warnings))
	}

	var title string
	switch {
	case failed == 0 && len(o.Errors) > 0:
		title = "Set Failed to " + words.titleVerb
	case applied > 0 && failed > 0:
		title = countText(applied, "Image", "Images") + " " + words.title + ", " + countText(failed, "Image", "Images") + " Failed"
	case failed > 0:
		title = countText(failed, "Image", "Images") + " Failed to " + words.titleVerb
	case len(o.Warnings) > 0:
		title = countText(applied, "Image", "Images") + " " + words.title + " With Warnings"
	default:
		title = countText(applied, "Image", "Images") + " " + words.title
	}
	return downloadVars(mediaItem, setItem, title, strings.Join(paragraphs, "\n\n"))
}

// imageKinds is the order images are listed in, with each kind's name for one and for more
var imageKinds = []struct{ kind, one, many string }{
	{"poster", "Poster", "Posters"},
	{"backdrop", "Backdrop", "Backdrops"},
	{"season_poster", "Season Poster", "Season Posters"},
	{"special_season_poster", "Specials Poster", "Specials Posters"},
	{"titlecard", "Titlecard", "Titlecards"},
	{"collection_poster", "Collection Poster", "Collection Posters"},
	{"collection_backdrop", "Collection Backdrop", "Collection Backdrops"},
}

// imageKind is the image's kind, a season 0 poster is a specials poster
func imageKind(image models.ImageFile) string {
	if image.Type == "season_poster" && image.SeasonNumber != nil && *image.SeasonNumber == 0 {
		return "special_season_poster"
	}
	return image.Type
}

// imageSummary lists the images by kind, like "Poster, Backdrop and 2 Season Posters were successfully downloaded."
func imageSummary(images []models.ImageFile, one, many string) string {
	counts := map[string]int{}
	for _, image := range images {
		counts[imageKind(image)]++
	}
	names := []string{}
	for _, k := range imageKinds {
		switch n := counts[k.kind]; {
		case n == 1:
			names = append(names, k.one)
		case n > 1:
			names = append(names, fmt.Sprintf("%d %s", n, k.many))
		}
		delete(counts, k.kind)
	}
	// Kinds aura doesn't name, by their type
	for _, image := range images {
		if n := counts[image.Type]; n > 0 {
			names = append(names, countText(n, image.Type, image.Type))
			delete(counts, image.Type)
		}
	}
	verb := many
	if len(images) == 1 {
		verb = one
	}
	return joinNames(names) + " " + verb
}

// JoinNames is "A", "A and B" or "A, B and C"
func JoinNames(names []string) string { return joinNames(names) }

// joinNames is "A", "A and B" or "A, B and C"
func joinNames(names []string) string {
	if len(names) <= 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
}

// imageLabel names one image, like "Season 2 Poster" or "Season 1 Episode 3 Titlecard"
func imageLabel(image models.ImageFile) string {
	switch kind := imageKind(image); {
	case kind == "season_poster" && image.SeasonNumber != nil:
		return fmt.Sprintf("Season %d Poster", *image.SeasonNumber)
	case kind == "titlecard" && image.SeasonNumber != nil && image.EpisodeNumber != nil:
		return fmt.Sprintf("Season %d Episode %d Titlecard", *image.SeasonNumber, *image.EpisodeNumber)
	default:
		for _, k := range imageKinds {
			if k.kind == kind {
				return k.one
			}
		}
		return image.Type
	}
}

// failureReasons is "Reason: …" when every failure has the same reason, or a reason for each image
func (o DownloadOutcome) failureReasons() string {
	if len(o.Failed) == 0 || len(o.FailedReasons) != len(o.Failed) {
		reasons := []string{}
		for _, reason := range o.Errors {
			if !slices.Contains(reasons, reason) {
				reasons = append(reasons, reason)
			}
		}
		if len(reasons) == 1 {
			return "Reason: " + reasons[0]
		}
		return "Reasons:\n" + bulletList(reasons)
	}
	same := true
	for _, reason := range o.FailedReasons {
		same = same && reason == o.FailedReasons[0]
	}
	if same {
		return "Reason: " + o.FailedReasons[0]
	}
	lines := []string{}
	for i, image := range o.Failed {
		lines = append(lines, imageLabel(image)+": "+o.FailedReasons[i])
	}
	return "Reasons:\n" + bulletList(lines)
}

// retryLine says when aura tries the failures again, or that it won't
func (o DownloadOutcome) retryLine() string {
	them := "them"
	if o.failedCount() == 1 {
		them = "it"
	}
	switch {
	case o.Retrying && o.RetryIn > 0:
		return fmt.Sprintf("%s will try %s again in %s.", config.AppName, them, retryWait(o.RetryIn))
	case o.Retrying:
		return fmt.Sprintf("%s will try %s again automatically.", config.AppName, them)
	case o.Redownload:
		return fmt.Sprintf("Download %s again from the set to try again.", them)
	case o.GaveUp:
		return fmt.Sprintf("%s tried %d times and won't try again. Retry %s from the Failed tab on the Download Queue page.", config.AppName, o.Tries, them)
	}
	return fmt.Sprintf("Retry %s from the Failed tab on the Download Queue page.", them)
}

// retryWait is a wait like "10 minutes", "2 hours" or "1 hour 30 minutes"
func retryWait(d time.Duration) string {
	minutes := int(d.Round(time.Minute).Minutes())
	hours, minutes := minutes/60, minutes%60
	parts := []string{}
	if hours > 0 {
		parts = append(parts, countText(hours, "hour", "hours"))
	}
	if minutes > 0 || hours == 0 {
		parts = append(parts, countText(max(minutes, 1), "minute", "minutes"))
	}
	return strings.Join(parts, " ")
}

// TemplateVars_NewItemAutoDownload is the variables of a set applied from a favorite creator, for a new item or Run for All Items
func TemplateVars_NewItemAutoDownload(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome, newItem bool) map[string]string {
	return imagesVars(mediaItem, setItem, o, []string{favoritePickWhy(mediaItem, setItem, newItem)}, downloadedWords)
}

// favoritePickWhy says why the favorite creators run picked the set
func favoritePickWhy(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, newItem bool) string {
	pick := models.FavoritePick{}
	if setItem.FavoritePick != nil {
		pick = *setItem.FavoritePick
	}
	// A set that has the types the first set doesn't
	if pick.FillsFor != "" {
		names := []string{}
		for _, imageType := range typeNamesOf(setItem.SelectedTypes) {
			names = append(names, upgradeTypeNames[imageType])
		}
		if len(names) == 1 && !strings.HasSuffix(names[0], "s") {
			return fmt.Sprintf("%s's set doesn't have a %s, so it came from %s, the next creator with one.", pick.FillsFor, names[0], setItem.Creator)
		}
		return fmt.Sprintf("%s's set doesn't have %s, so they came from %s, the next creator with them.", pick.FillsFor, joinNames(names), setItem.Creator)
	}

	why := fmt.Sprintf("%s had no saved set", mediaItem.Title)
	if newItem {
		why = fmt.Sprintf("%s is new in %s", mediaItem.Title, mediaItem.LibraryTitle)
	}
	if pick.Followed {
		return fmt.Sprintf("%s, and %s, a creator you follow on MediUX, has a set for it.", why, setItem.Creator)
	}
	return fmt.Sprintf("%s, and %s is your highest ranked favorite creator with a set for it.", why, setItem.Creator)
}

// typeNamesOf is the selected image types, in the order they're applied
func typeNamesOf(types models.SelectedTypes) []string {
	names := []string{}
	for _, t := range []struct {
		name     string
		selected bool
	}{{"poster", types.Poster}, {"backdrop", types.Backdrop}, {"season_poster", types.SeasonPoster}, {"special_season_poster", types.SpecialSeasonPoster}, {"titlecard", types.Titlecard}} {
		if t.selected {
			names = append(names, t.name)
		}
	}
	return names
}

// TemplateVars_SiloPlugin is the variables of a set Silo used from the aura Silo plugin
func TemplateVars_SiloPlugin(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	return imagesVars(mediaItem, setItem, o, []string{siloPickWhy(setItem)}, downloadedWords)
}

// siloPickWhy says which image Silo used from the set, and why aura saved it
func siloPickWhy(setItem models.DBPosterSetDetail) string {
	pick := setItem.SiloPick
	if pick == nil {
		return fmt.Sprintf("Silo used an image from this set through the %s plugin, so %s saved the set.", config.AppName, config.AppName)
	}
	saved := fmt.Sprintf("so %s saved the set", config.AppName)
	if pick.WholeSet {
		saved += " with your Download Defaults"
	}
	if pick.Refresh {
		return fmt.Sprintf("Silo used the %s from this set on a refresh, and %s is one of your favorite creators, %s.", imageLabel(pick.Image), setItem.Creator, saved)
	}
	return fmt.Sprintf("You picked the %s from this set in Silo, %s.", imageLabel(pick.Image), saved)
}

// SiloSourceLabel is the From line of a Silo Plugin download, which says how Silo picked the image
func SiloSourceLabel(setItem models.DBPosterSetDetail) string {
	switch {
	case setItem.SiloPick == nil:
		return models.SourceLabel(models.SourceSiloPlugin)
	case setItem.SiloPick.Refresh:
		return "Silo Plugin, Silo Refresh"
	default:
		return "Silo Plugin, Picked in Silo"
	}
}

// mediuxReasonTitles are the Auto Download reasons that come from the set changing on MediUX
var mediuxReasonTitles = []string{"New Image in Set", "Image Updated", "Image Updated Since Last Download"}

// TemplateVars_AutodownloadSet is the variables of the images Auto Download applied after a saved set or its item changed
func TemplateVars_AutodownloadSet(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	images := slices.Concat(o.Applied, o.Failed)
	vars := imagesVars(mediaItem, setItem, o, autodownloadWhy(mediaItem, setItem, images), downloadedWords)
	names := imageNames(mediaItem, images)
	types := []string{}
	for _, image := range images {
		if !slices.Contains(types, image.Type) {
			types = append(types, image.Type)
		}
	}
	vars["ImageName"] = strings.Join(names, ", ")
	vars["ImageType"] = strings.Join(types, ", ")
	return vars
}

// autodownloadWhy is a line for each reason Auto Download applied the images, like the set changing on MediUX or the item on the media server
func autodownloadWhy(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, images []models.ImageFile) []string {
	// The images of each line, in the order the lines first come up
	type line struct {
		key     string
		images  []models.ImageFile
		changes []string
	}
	lines := []*line{}
	add := func(key string, image models.ImageFile, changes []string) {
		for _, l := range lines {
			if l.key == key {
				l.images = append(l.images, image)
				return
			}
		}
		lines = append(lines, &line{key: key, images: []models.ImageFile{image}, changes: changes})
	}
	for _, image := range images {
		queued, _ := setItem.QueuedImage(image)
		switch title := queued.ReasonTitle; {
		case title == "New Image in Set":
			add("added", image, nil)
		case title == "" || slices.Contains(mediuxReasonTitles, title):
			add("updated", image, nil)
		case title == "Episode Changed":
			// Each episode has its own changes
			add(fmt.Sprintf("episode|%s", imageLabel(image)), image, queued.Changes)
		default:
			add(title, image, queued.Changes)
		}
	}

	sentences := []string{}
	for _, l := range lines {
		labels := []string{}
		for _, image := range l.images {
			if label := imageLabel(image); !slices.Contains(labels, label) {
				labels = append(labels, label)
			}
		}
		changed := ""
		if len(l.changes) > 0 {
			changed = " (" + joinNames(l.changes) + " changed)"
		}
		switch {
		case l.key == "added":
			sentences = append(sentences, fmt.Sprintf("%s added the %s to the set on MediUX.", setItem.Creator, joinNames(labels)))
		case l.key == "updated":
			sentences = append(sentences, fmt.Sprintf("%s updated the %s on MediUX.", setItem.Creator, joinNames(labels)))
		case l.key == "New Collection Item":
			sentences = append(sentences, fmt.Sprintf("%s is new in %s, and this collection set has its images.", mediaItem.Title, mediaItem.LibraryTitle))
		case l.key == "Season Added" || l.key == "Special Season Added":
			sentences = append(sentences, seasonsAdded(mediaItem, l.images))
		case l.key == "Episode Added":
			sentences = append(sentences, episodesAdded(mediaItem, l.images))
		case strings.HasPrefix(l.key, "episode|"):
			sentences = append(sentences, fmt.Sprintf("%s changed on your media server%s.", episodeName(l.images[0]), changed))
		case l.key == "Plex Refresh":
			sentences = append(sentences, fmt.Sprintf("Plex refreshed %s, so its images were applied again.", mediaItem.Title))
		default:
			// Show Info Changed, Movie Info Changed
			sentences = append(sentences, fmt.Sprintf("%s changed on your media server%s.", mediaItem.Title, changed))
		}
	}
	return sentences
}

// seasonsAdded is like "Season 3 was added to Game of Thrones." or "Specials and Season 2 were added to Game of Thrones."
func seasonsAdded(mediaItem models.MediaItem, images []models.ImageFile) string {
	names := []string{}
	for _, image := range images {
		name := "a season"
		if image.SeasonNumber != nil {
			name = fmt.Sprintf("Season %d", *image.SeasonNumber)
			if *image.SeasonNumber == 0 {
				name = "Specials"
			}
		}
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	verb := "was"
	if len(names) > 1 || names[0] == "Specials" {
		verb = "were"
	}
	return fmt.Sprintf("%s %s added to %s.", joinNames(names), verb, mediaItem.Title)
}

// episodesAdded is like "Season 1 Episode 3 was added to Game of Thrones."
func episodesAdded(mediaItem models.MediaItem, images []models.ImageFile) string {
	names := []string{}
	for _, image := range images {
		if name := episodeName(image); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	verb := "was"
	if len(names) > 1 {
		verb = "were"
	}
	return fmt.Sprintf("%s %s added to %s.", joinNames(names), verb, mediaItem.Title)
}

// episodeName is like "Season 1 Episode 3"
func episodeName(image models.ImageFile) string {
	if image.SeasonNumber == nil || image.EpisodeNumber == nil {
		return "An episode"
	}
	return fmt.Sprintf("Season %d Episode %d", *image.SeasonNumber, *image.EpisodeNumber)
}

// TemplateVars_SonarrSet is the variables of the images applied after Sonarr downloaded or upgraded episodes
func TemplateVars_SonarrSet(mediaItem models.MediaItem, setItem models.DBPosterSetDetail, o DownloadOutcome) map[string]string {
	images := slices.Concat(o.Applied, o.Failed)
	upgrade := sonarrUpgrade(setItem)
	words := downloadedWords
	if upgrade {
		words = appliedAgainWords
	}
	vars := imagesVars(mediaItem, setItem, o, sonarrWhy(images, upgrade), words)
	vars["ImageName"] = strings.Join(imageNames(mediaItem, images), ", ")
	types := []string{}
	for _, image := range images {
		if !slices.Contains(types, image.Type) {
			types = append(types, image.Type)
		}
	}
	vars["ImageType"] = strings.Join(types, ", ")
	vars["Result"] = "Success"
	if o.Result() == ResultError {
		vars["Result"] = "Error: " + strings.Join(o.Errors, "\n")
	}
	return vars
}

// appliedAgainWords are the words for images Sonarr's upgrade applied again
var appliedAgainWords = downloadWords{"Applied Again", "applied again", "apply again", "Apply Again"}

// sonarrUpgrade is whether Sonarr upgraded the episodes' files, otherwise it downloaded new episodes
func sonarrUpgrade(setItem models.DBPosterSetDetail) bool {
	return slices.ContainsFunc(setItem.OnlyImages, func(image models.QueuedImage) bool { return image.ReasonTitle == "Upgrade" })
}

// SonarrSourceLabel is the From line of a Sonarr download, which says whether it was a new download or an upgrade
func SonarrSourceLabel(setItem models.DBPosterSetDetail) string {
	switch {
	case sonarrUpgrade(setItem):
		return "Sonarr, Upgrade"
	case slices.ContainsFunc(setItem.OnlyImages, func(image models.QueuedImage) bool { return image.ReasonTitle == "New Download" }):
		return "Sonarr, New Download"
	}
	return models.SourceLabel(models.SourceSonarrWebhook)
}

// sonarrWhy is a line for the episodes Sonarr downloaded or upgraded, and one for each new season
func sonarrWhy(images []models.ImageFile, upgrade bool) []string {
	episodes := []models.ImageFile{}
	seasons := []models.ImageFile{}
	for _, image := range images {
		switch imageKind(image) {
		case "titlecard":
			episodes = append(episodes, image)
		case "season_poster", "special_season_poster":
			seasons = append(seasons, image)
		}
	}

	lines := []string{}
	if len(episodes) > 0 {
		names := episodeNames(episodes)
		its, titlecards := "its", "titlecard"
		if len(episodes) > 1 {
			its, titlecards = "their", "titlecards"
		}
		if upgrade {
			files := names + "'s file"
			if len(episodes) > 1 {
				files = "the files of " + names
			}
			lines = append(lines, fmt.Sprintf("Sonarr upgraded %s, so %s applied %s %s again.", files, config.AppName, its, titlecards))
		} else {
			lines = append(lines, fmt.Sprintf("Sonarr downloaded %s, so %s applied %s %s.", names, config.AppName, its, titlecards))
		}
	}
	too := ""
	if len(episodes) > 0 {
		too = " too"
	}
	for _, image := range seasons {
		if imageKind(image) == "special_season_poster" {
			lines = append(lines, fmt.Sprintf("Specials are new, so %s applied the Specials poster%s.", config.AppName, too))
		} else if image.SeasonNumber != nil {
			lines = append(lines, fmt.Sprintf("Season %d is new, so %s applied its season poster%s.", *image.SeasonNumber, config.AppName, too))
		}
	}
	return lines
}

// episodeNames is like "Season 1 Episode 3", "Season 1 Episodes 3 and 4" or "Season 1 Episode 9 and Season 2 Episode 1"
func episodeNames(episodes []models.ImageFile) string {
	bySeason := map[int][]int{}
	seasons := []int{}
	for _, image := range episodes {
		if image.SeasonNumber == nil || image.EpisodeNumber == nil {
			continue
		}
		season := *image.SeasonNumber
		if _, ok := bySeason[season]; !ok {
			seasons = append(seasons, season)
		}
		if !slices.Contains(bySeason[season], *image.EpisodeNumber) {
			bySeason[season] = append(bySeason[season], *image.EpisodeNumber)
		}
	}
	if len(seasons) == 0 {
		return "an episode"
	}
	names := []string{}
	for _, season := range seasons {
		numbers := []string{}
		for _, episode := range bySeason[season] {
			numbers = append(numbers, fmt.Sprintf("%d", episode))
		}
		word := "Episode"
		if len(numbers) > 1 {
			word = "Episodes"
		}
		names = append(names, fmt.Sprintf("Season %d %s %s", season, word, joinNames(numbers)))
	}
	return joinNames(names)
}
