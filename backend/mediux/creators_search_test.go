package mediux

import (
	"aura/cache"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// useCreators swaps in a creators cache with these creators, and these followed and hidden ones
func useCreators(t *testing.T, creators []models.MediuxCreatorInfo, followHide []models.MediuxCreatorInfo) {
	t.Helper()
	previous, previousFetch := cache.MediuxCreators, fetchFollowingHide
	t.Cleanup(func() {
		cache.MediuxCreators, fetchFollowingHide = previous, previousFetch
		clearFollowedAndHidden()
	})
	cache.MediuxCreators = cache.Cache_NewMediuxCreatorCache()
	cache.MediuxCreators.StoreMediuxCreators(creators)
	fetchFollowingHide = func(context.Context) ([]models.MediuxCreatorInfo, logging.LogErrorInfo) {
		return followHide, logging.LogErrorInfo{}
	}
	clearFollowedAndHidden()
}

func usernames(creators []models.MediuxCreatorInfo) []string {
	names := []string{}
	for _, creator := range creators {
		names = append(names, creator.Username)
	}
	return names
}

func TestSearchPicksTheTopCreatorsAfterSorting(t *testing.T) {
	creators := []models.MediuxCreatorInfo{{Username: "Unrelated", TotalSets: 1000}}
	for i := 1; i <= 20; i++ {
		creators = append(creators, models.MediuxCreatorInfo{Username: fmt.Sprintf("Fan%02d", i), TotalSets: i * 10})
	}
	creators = append(creators,
		models.MediuxCreatorInfo{Username: "FanFollowed", TotalSets: 1},
		models.MediuxCreatorInfo{Username: "FanHidden", TotalSets: 900},
	)
	useCreators(t, creators, []models.MediuxCreatorInfo{{Username: "fanfollowed", Follow: true}, {Username: "FanHidden", Hide: true}})

	// Every time, as the creators are kept in a map
	for range 5 {
		found, Err := SearchCreatorsByUsername(testContext(), "FAN")
		if Err.Message != "" {
			t.Fatal(Err.Message)
		}
		// The followed creator first, then the most sets, and the hidden one is left out of the 10
		want := []string{"FanFollowed", "Fan20", "Fan19", "Fan18", "Fan17", "Fan16", "Fan15", "Fan14", "Fan13", "Fan12"}
		if !slices.Equal(usernames(found), want) {
			t.Fatalf("found = %v, want %v", usernames(found), want)
		}
		if !found[0].Follow {
			t.Error("the followed creator should be marked followed")
		}
	}

	// A hidden creator still shows last when there's room
	found, _ := SearchCreatorsByUsername(testContext(), "hidden")
	if len(found) != 1 || !found[0].Hide {
		t.Errorf("found = %+v, want the hidden creator marked hidden", found)
	}
}

// creatorIndexServer serves MediUX's /users index from chunks, each a list of usernames. A chunk named in missing answers 404.
func creatorIndexServer(t *testing.T) (chunks map[string][]string, missing map[string]bool, mu *sync.Mutex) {
	t.Helper()
	useKeptResponses(t)
	useStoredCreators(t, nil, map[string]string{})
	useIndexNames(t, nil)
	chunks, missing, mu = map[string][]string{}, map[string]bool{}, &sync.Mutex{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Path == "/users" {
			manifest := []string{}
			for name, list := range chunks {
				manifest = append(manifest, fmt.Sprintf(`{"path":"/users/chunks/%s","updatedAt":"%s","itemCount":%d}`, name, strings.Join(list, "+"), len(list)))
			}
			_, _ = w.Write([]byte(`{"data":[` + strings.Join(manifest, ",") + `]}`))
			return
		}
		name := strings.TrimPrefix(r.URL.Path, "/users/chunks/")
		if missing[name] {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		entries := []string{}
		for _, username := range chunks[name] {
			entries = append(entries, fmt.Sprintf(`{"id":"%s","username":"%s","contentCounts":{"sets":3}}`, username, username))
		}
		_, _ = w.Write([]byte(`{"data":[` + strings.Join(entries, ",") + `]}`))
	}))
	t.Cleanup(server.Close)
	previousURL, previousCreators := APIURL, cache.MediuxCreators
	APIURL, cache.MediuxCreators = server.URL, cache.Cache_NewMediuxCreatorCache()
	t.Cleanup(func() { APIURL, cache.MediuxCreators = previousURL, previousCreators })
	resetResponseCache()
	t.Cleanup(resetResponseCache)
	t.Cleanup(forgetMisses)
	return chunks, missing, mu
}

func keptCreators() []string {
	names := usernames(cache.MediuxCreators.GetMediuxCreators())
	slices.Sort(names)
	return names
}

func TestAllCreatorsDropsCreatorsMediuxNoLongerLists(t *testing.T) {
	chunks, missing, mu := creatorIndexServer(t)
	chunks["a"], chunks["b"] = []string{"look.shinji", "Kept"}, []string{"Other"}
	if _, Err := GetAllCreators(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}

	// look.shinji was renamed on MediUX
	mu.Lock()
	chunks["a"] = []string{"look_shinji", "Kept"}
	mu.Unlock()
	if _, Err := GetAllCreators(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if got := keptCreators(); !slices.Equal(got, []string{"Kept", "Other", "look_shinji"}) {
		t.Errorf("creators = %v, want the old username dropped", got)
	}

	// A skipped chunk keeps its creators, as they may still be on MediUX
	mu.Lock()
	chunks["b"], missing["b"] = []string{"Other", "New"}, true
	mu.Unlock()
	if _, Err := GetAllCreators(testContext()); Err.Message != "" {
		t.Fatal(Err.Message)
	}
	if got := keptCreators(); !slices.Equal(got, []string{"Kept", "Other", "look_shinji"}) {
		t.Errorf("creators = %v, want the skipped chunk's creators kept", got)
	}
}
