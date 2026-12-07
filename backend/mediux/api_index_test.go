package mediux

import (
	"aura/logging"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// indexServer serves an index of chunks a, b and c, with the missing ones answering 404
func indexServer(t *testing.T, missing ...string) {
	t.Helper()
	useKeptResponses(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/users" {
			_, _ = w.Write([]byte(`{"data":[{"path":"/users/chunks/a","updatedAt":"1"},{"path":"/users/chunks/b","updatedAt":"1"},{"path":"/users/chunks/c","updatedAt":"1"}]}`))
			return
		}
		chunk := strings.TrimPrefix(r.URL.Path, "/users/chunks/")
		for _, name := range missing {
			if chunk == name {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`{"data":null,"error":{"code":"resource.notFound","message":"The requested resource was not found."}}`))
				return
			}
		}
		_, _ = w.Write([]byte(`{"data":["` + chunk + `"]}`))
	}))
	t.Cleanup(server.Close)
	previousURL := APIURL
	APIURL = server.URL
	t.Cleanup(func() { APIURL = previousURL })
	resetResponseCache()
	t.Cleanup(resetResponseCache)
}

func TestIndexSkipsChunksThatCantBeRead(t *testing.T) {
	indexServer(t, "b")
	action := &logging.LogAction{Level: logging.LevelDebug}
	ctx := logging.WithCurrentAction(context.Background(), action)

	var read []string
	if skipped, Err := readIndex(ctx, "/users", func(entries []string) { read = append(read, entries...) }); Err.Message != "" || skipped != 1 {
		t.Fatalf("error = %q, %d skipped, want the missing chunk skipped", Err.Message, skipped)
	}
	if strings.Join(read, ",") != "a,c" {
		t.Errorf("read = %v, want a and c", read)
	}
	index := action.SubActions[0]
	if index.Level != logging.LevelWarn || index.Warnings["skipped_chunks"] == nil {
		t.Errorf("index log = %s %+v, want a warning for the skipped chunk", index.Level, index.Warnings)
	}
}

func TestIndexFailsWhenNoChunkCanBeRead(t *testing.T) {
	indexServer(t, "a", "b", "c")
	if _, Err := readIndex(context.Background(), "/users", func([]string) {}); Err.Message == "" {
		t.Error("no error, want one when every chunk is missing")
	}
}
