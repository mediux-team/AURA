package mediaserver

import (
	"aura/logging"
	"context"
	"net/http"
	"testing"
)

func TestMayBeDeletedIsNotAnError(t *testing.T) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "/test")
	action := ld.AddAction("Create Collection", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)

	// The media server says the collection isn't there
	Err := mayBeDeleted(ctx, "Ant-Man Collection", func(ctx context.Context) logging.LogErrorInfo {
		_, step := logging.AddSubActionToContext(ctx, "Silo: Fetching Collection Children", logging.LevelDebug)
		step.SetError("Silo Server returned a 404 status code (Not found)", "", map[string]any{"status_code": http.StatusNotFound})
		return *step.Error
	})
	action.Complete()
	if !isNotFound(Err) {
		t.Fatalf("Err = %+v, want the 404", Err)
	}
	if action.Status == logging.StatusError {
		t.Errorf("a deleted collection made the action fail: %+v", action.Error)
	}
}
