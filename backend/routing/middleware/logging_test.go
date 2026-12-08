package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChangesFinishWhenThePageCloses(t *testing.T) {
	for method, wantStopped := range map[string]bool{http.MethodGet: true, http.MethodPost: false} {
		ctx, closePage := context.WithCancel(context.Background())
		stopped := false
		handler := LoggingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			closePage()
			stopped = r.Context().Err() != nil
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/api/test", nil).WithContext(ctx))
		if stopped != wantStopped {
			t.Errorf("%s: stopped = %v, want %v", method, stopped, wantStopped)
		}
	}
}
