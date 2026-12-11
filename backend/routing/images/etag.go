package routes_images

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// ETag lets the browser keep an image and ask whether it changed, so an unchanged image isn't sent again.
// The browser still asks every time, so a new poster or backdrop shows straight after a download.
func ETag(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			next.ServeHTTP(w, r)
			return
		}

		buf := &bufferedWriter{header: w.Header()}
		next.ServeHTTP(buf, r)

		data := buf.body.Bytes()
		if buf.status != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/") {
			if buf.status != 0 {
				w.WriteHeader(buf.status)
			}
			w.Write(data)
			return
		}

		sum := sha256.Sum256(data)
		w.Header().Set("ETag", `"`+hex.EncodeToString(sum[:16])+`"`)
		// Images that say how long to keep them, like MediUX avatars, keep that
		if w.Header().Get("Cache-Control") == "" {
			w.Header().Set("Cache-Control", "private, no-cache")
		}
		// Sends 304 Not Modified when the browser already has this image
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(data))
	})
}
