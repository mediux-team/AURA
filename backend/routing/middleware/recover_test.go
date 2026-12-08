package middleware

import (
	"aura/logging"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPanicIsAddedToTheRequestLog(t *testing.T) {
	ld := logging.NewLogData("/api/home")
	defer ld.Discard()
	panics := recoverPanics(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("nil map") }))

	request := httptest.NewRequest(http.MethodGet, "/api/home", nil)
	request = request.WithContext(logging.WithLogData(request.Context(), ld))
	response := httptest.NewRecorder()
	panics.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Errorf("status = %d", response.Code)
	}
	if len(ld.Actions) != 1 || ld.Actions[0].Name != "Panic" || ld.Actions[0].Error.Message != "nil map" {
		t.Errorf("actions = %+v", ld.Actions)
	}
}
