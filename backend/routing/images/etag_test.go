package routes_images

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestETag(t *testing.T) {
	image := []byte("first poster")
	handler := ETag(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write(image)
	}))
	get := func(etag string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/api/images/media/item?rating_key=1&image_type=poster", nil)
		if etag != "" {
			req.Header.Set("If-None-Match", etag)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	first := get("")
	etag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || first.Body.String() != "first poster" || etag == "" {
		t.Fatalf("first request: %d %q etag %q", first.Code, first.Body.String(), etag)
	}
	if got := first.Header().Get("Cache-Control"); got != "private, no-cache" {
		t.Errorf("Cache-Control = %q", got)
	}

	if same := get(etag); same.Code != http.StatusNotModified || same.Body.Len() != 0 {
		t.Errorf("unchanged image: %d with %d bytes, want 304 with none", same.Code, same.Body.Len())
	}

	// A new poster after a download is sent again
	image = []byte("downloaded poster")
	changed := get(etag)
	if changed.Code != http.StatusOK || changed.Body.String() != "downloaded poster" || changed.Header().Get("ETag") == etag {
		t.Errorf("changed image: %d %q etag %q", changed.Code, changed.Body.String(), changed.Header().Get("ETag"))
	}
}

func TestETagKeepsErrorsAndCacheControl(t *testing.T) {
	failing := ETag(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"status":"error"}`))
	}))
	rec := httptest.NewRecorder()
	failing.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusInternalServerError || rec.Header().Get("ETag") != "" || rec.Body.String() != `{"status":"error"}` {
		t.Errorf("error response: %d etag %q body %q", rec.Code, rec.Header().Get("ETag"), rec.Body.String())
	}

	avatar := ETag(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "private, max-age=3600")
		w.Write([]byte("avatar"))
	}))
	rec = httptest.NewRecorder()
	avatar.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if got := rec.Header().Get("Cache-Control"); got != "private, max-age=3600" {
		t.Errorf("avatar Cache-Control = %q", got)
	}
}
