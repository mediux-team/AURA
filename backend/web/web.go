// Package web serves the Vite build of the web UI, from frontend/ with `npm run build:vite`.
// The build is embedded in the binary. Without one, dist only has .gitkeep and no UI is served.
package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
)

//go:embed all:dist
var embedded embed.FS

var dist, _ = fs.Sub(embedded, "dist")

// Built reports whether the web UI was built into dist
func Built() bool {
	_, err := fs.Stat(dist, "index.html")
	return err == nil
}

// Text files are gzipped, like Next does
var compress = middleware.Compress(5, "text/html", "text/css", "text/javascript", "application/javascript",
	"application/json", "application/manifest+json", "image/svg+xml", "text/markdown")

// Handler serves the web UI for every route the API doesn't have.
// API and Swagger routes, and everything when there's no build, go to notFound.
func Handler(notFound http.HandlerFunc) http.HandlerFunc {
	built := Built()
	ui := compress(http.HandlerFunc(serveUI))
	return func(w http.ResponseWriter, r *http.Request) {
		if !built || isAPIPath(r.URL.Path) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			notFound(w, r)
			return
		}
		ui.ServeHTTP(w, r)
	}
}

func serveUI(w http.ResponseWriter, r *http.Request) {
	// A file of the build, like /assets/index-Cz_NF17C.js or /favicon.ico
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(dist, name); err == nil && !info.IsDir() {
		if strings.HasPrefix(name, "assets/") {
			// Vite names these by their content, so a new build has new names
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFileFS(w, r, dist, name)
		return
	}

	// A missing file
	if path.Ext(name) != "" {
		http.NotFound(w, r)
		return
	}

	// A page, React Router shows it. no-cache so a new version shows straight away.
	w.Header().Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, dist, "index.html")
}

func isAPIPath(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/") || p == "/swagger" || strings.HasPrefix(p, "/swagger/")
}
