package models

import (
	"slices"
	"testing"
)

func TestFavoriteOrder(t *testing.T) {
	order := FavoriteOrder{Main: []string{"first", "second"}, ByType: map[string][]string{"poster": {"Second", "third"}}}
	if got := order.For("titlecard"); !slices.Equal(got, order.Main) {
		t.Errorf("titlecard = %v, want the main list", got)
	}
	// Collection posters use the poster list
	if got := order.For("collection_poster"); !slices.Equal(got, []string{"Second", "third"}) {
		t.Errorf("collection poster = %v", got)
	}
	if order.Rank("poster", "second") != 0 || order.Rank("poster", "first") != 2 || order.Rank("backdrop", "second") != 1 {
		t.Errorf("ranks = %d %d %d", order.Rank("poster", "second"), order.Rank("poster", "first"), order.Rank("backdrop", "second"))
	}
	if got := order.All(); !slices.Equal(got, []string{"first", "second", "third"}) {
		t.Errorf("all = %v", got)
	}
	if !order.Has("THIRD") || order.Has("fourth") {
		t.Error("Has should match any list, ignoring case")
	}
}
