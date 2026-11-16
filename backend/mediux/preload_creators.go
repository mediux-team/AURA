package mediux

import (
	"aura/logging"
	"context"
)

func PreloadMediuxCreators(ctx context.Context) {
	ctx, logAction := logging.AddSubActionToContext(ctx, "Preloading MediUX Creators", logging.LevelTrace)
	defer logAction.Complete()

	creators, Err := GetAllCreators(ctx)
	if Err.Message != "" {
		return
	}

	logAction.AppendResult("creators_count", len(creators))
}
