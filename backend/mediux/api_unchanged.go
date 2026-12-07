package mediux

import (
	"aura/cache"
	"context"
	"encoding/json"
	"regexp"
	"strconv"
)

// reuseKey is the context key that lets requests reuse unchanged titles
type reuseKey struct{}

// ReuseUnchanged lets requests under ctx use the kept copy of a title, its sets and their details without asking MediUX,
// while the title index says the title hasn't changed since. For background jobs, as download counts can be old.
func ReuseUnchanged(ctx context.Context) context.Context {
	return context.WithValue(ctx, reuseKey{}, true)
}

// reusesUnchanged is whether ctx reuses unchanged titles, and the title index is new enough to trust
func reusesUnchanged(ctx context.Context) bool {
	reuse, _ := ctx.Value(reuseKey{}).(bool)
	return reuse && titleIndexIsTrusted()
}

// A title's details, or its list of sets
var titlePath = regexp.MustCompile(`^/(movies|shows|collections)/(\d+)(/sets)?$`)

// A set's details
var setPath = regexp.MustCompile(`^/(movie|show|collection)-set/(\d+)$`)

// titleVersion is when a title response last changed in the title index, empty when the index doesn't say.
// A set's details follow its show, movie or collection, read from the body.
func titleVersion(apiPath string, body []byte) string {
	if m := titlePath.FindStringSubmatch(apiPath); m != nil {
		title, found := cache.MediuxItems.Title(familyItemTypes[m[1]], m[2])
		switch {
		case !found:
			return ""
		case m[3] != "" && title.ArtworkUpdatedAt != "":
			return "artwork " + title.ArtworkUpdatedAt
		case m[3] == "" && title.UpdatedAt != "":
			return "details " + title.UpdatedAt
		}
		return ""
	}
	m := setPath.FindStringSubmatch(apiPath)
	if m == nil || len(body) == 0 {
		return ""
	}
	var envelope struct {
		Data struct {
			Movie      *struct{ ID int } `json:"movie"`
			Show       *struct{ ID int } `json:"show"`
			Collection *struct{ ID int } `json:"collection"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return ""
	}
	owner := map[string]*struct{ ID int }{"movie": envelope.Data.Movie, "show": envelope.Data.Show, "collection": envelope.Data.Collection}[m[1]]
	if owner == nil {
		return ""
	}
	if title, found := cache.MediuxItems.Title(m[1], strconv.Itoa(owner.ID)); found && title.ArtworkUpdatedAt != "" {
		return "artwork " + title.ArtworkUpdatedAt
	}
	return ""
}
