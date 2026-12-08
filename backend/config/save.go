package config

import (
	"aura/logging"
	"context"
	"sync"
)

// UpdateLock makes sure only one config update runs at a time, so updates can't overwrite each other
var UpdateLock sync.Mutex

func (config *Config) Save(ctx context.Context) (Err logging.LogErrorInfo) {
	// Saving the values is its own step, this one is only for a failure before it
	fail := func(message, help string) logging.LogErrorInfo {
		_, logAction := logging.AddSubActionToContext(ctx, "Saving Config to Database", logging.LevelDebug)
		logAction.SetError(message, help, nil)
		return *logAction.Error
	}

	if store == nil {
		return fail("Config store not initialized", "The database must be initialized before saving the config")
	}

	// Copy the main media server into MediaServers
	config.SyncMediaServers()

	// The User ID is not saved, as it is retrieved from the media server on startup
	values, err := config.ToValues()
	if err != nil {
		return fail("Failed to convert config to values", err.Error())
	}

	// Only the changed values are written
	return store.SaveConfigValues(ctx, values, false)
}
