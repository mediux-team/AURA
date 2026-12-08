package middleware

import (
	"aura/logging"
	"net/http"
	"runtime/debug"
)

// recoverPanics adds a handler's panic to the request's log and sends a 500
func recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rvr := recover()
			if rvr == nil {
				return
			}
			// The server stops the response on its own
			if rvr == http.ErrAbortHandler {
				panic(rvr)
			}
			if ld := logging.LogDataFromContext(r.Context()); ld != nil {
				ld.AddPanic(rvr, debug.Stack())
			} else {
				logging.WritePanic(r.Method+" "+r.URL.Path, rvr, debug.Stack())
			}
			if r.Header.Get("Connection") != "Upgrade" {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
