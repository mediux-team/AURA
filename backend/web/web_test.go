package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestHandler(t *testing.T) {
	previous := dist
	t.Cleanup(func() { dist = previous })
	dist = fstest.MapFS{
		"index.html":           {Data: []byte("<html>aura</html>")},
		"assets/index-abc.js":  {Data: []byte("console.log(1)")},
		"favicon.ico":          {Data: []byte("icon")},
		"fonts/Gabarito/a.ttf": {Data: []byte("font")},
	}
	notFound := func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }
	handler := Handler(notFound)

	tests := []struct {
		path, method string
		wantStatus   int
		wantBody     string
		wantCache    string
	}{
		{path: "/dashboard", wantStatus: 200, wantBody: "<html>aura</html>", wantCache: "no-cache"},
		{path: "/creator/willtong93", wantStatus: 200, wantBody: "<html>aura</html>", wantCache: "no-cache"},
		{path: "/", wantStatus: 200, wantBody: "<html>aura</html>", wantCache: "no-cache"},
		{path: "/assets/index-abc.js", wantStatus: 200, wantBody: "console.log(1)", wantCache: "public, max-age=31536000, immutable"},
		{path: "/favicon.ico", wantStatus: 200, wantBody: "icon"},
		{path: "/assets/missing.js", wantStatus: 404},
		{path: "/api/nope", wantStatus: http.StatusTeapot},
		{path: "/swagger/nope", wantStatus: http.StatusTeapot},
		{path: "/dashboard", method: http.MethodPost, wantStatus: http.StatusTeapot},
	}
	for _, test := range tests {
		method := test.method
		if method == "" {
			method = http.MethodGet
		}
		t.Run(method+" "+test.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			handler(rec, httptest.NewRequest(method, test.path, nil))
			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, test.wantStatus)
			}
			if test.wantBody != "" && rec.Body.String() != test.wantBody {
				t.Fatalf("body = %q", rec.Body.String())
			}
			if got := rec.Header().Get("Cache-Control"); got != test.wantCache {
				t.Fatalf("cache = %q, want %q", got, test.wantCache)
			}
		})
	}
}

func TestHandlerWithoutBuild(t *testing.T) {
	previous := dist
	t.Cleanup(func() { dist = previous })
	dist = fstest.MapFS{".gitkeep": {}}

	rec := httptest.NewRecorder()
	Handler(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNotFound) })(rec, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}
