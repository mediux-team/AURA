package mediux

import "net/url"

// SetPageURL is a set's or boxset's page on MediUX
func SetPageURL(setType, setID string) string {
	if setID == "" {
		return ""
	}
	if setType == "boxset" {
		return SiteURL + "/boxsets/" + url.PathEscape(setID)
	}
	return SiteURL + "/sets/" + url.PathEscape(setID)
}

// CreatorPageURL is a creator's page on MediUX
func CreatorPageURL(username string) string {
	if username == "" {
		return ""
	}
	return SiteURL + "/users/" + url.PathEscape(creatorKey(username))
}

// TitlePageURL is a show's, movie's or collection's page on MediUX
func TitlePageURL(itemType, tmdbID string) string {
	if itemType == "" || tmdbID == "" {
		return ""
	}
	return SiteURL + "/" + url.PathEscape(itemType) + "s/" + url.PathEscape(tmdbID)
}
