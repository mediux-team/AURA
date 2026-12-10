package routes_base

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUnknownRoutes(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.HandlerFunc
		method     string
		wantStatus int
	}{
		{name: "unknown route", handler: NotFound, method: http.MethodGet, wantStatus: http.StatusNotFound},
		{name: "wrong method", handler: MethodNotAllowed, method: http.MethodPut, wantStatus: http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			test.handler(rec, httptest.NewRequest(test.method, "/api/nope", nil))

			if rec.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, test.wantStatus)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("content type = %q", got)
			}
			var body struct {
				Status string `json:"status"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil || body.Status != "error" {
				t.Fatalf("body status = %q, err = %v", body.Status, err)
			}
		})
	}
}
