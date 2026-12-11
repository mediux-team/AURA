package main

import (
	"aura/cache"
	"aura/config"
	"aura/database"
	"aura/database/migration"
	autodownload "aura/download/auto"
	"aura/jobs"
	"aura/logging"
	"aura/mediaserver"
	"aura/mediux"
	"aura/models"
	"aura/sandbox"
	"aura/statistics"
	"aura/utils"
	"aura/utils/httpx"
	"context"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
)

// Whether the database was created on this startup
var databaseIsNew bool

func runBootstrap() (success bool) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Bootstrap")
	defer ld.Log()
	config.SetAppLoadingStep("Bootstrapping Application")

	logAction := ld.AddAction("Application Startup", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, logAction)
	defer logAction.Complete()

	success = false

	// Print App Info
	utils.PrintAppStartUpDetails(APP_VERSION, AUTHOR, LICENSE, APP_PORT, APP_NAME)
	config.AppVersion = APP_VERSION

	// Set Umask for file permissions (if needed)
	config.SetAppLoadingStep("Setting UMask for File Permissions")
	utils.SetUMask(ctx)

	// Database: Initialize
	// Done before loading the config, as the config is stored in the database
	config.SetAppLoadingStep("Initializing Database")
	newDB, dbInitErr := database.Init(ctx)
	if dbInitErr.Message != "" {
		logAction.SetError("Failed to initialize the database: "+dbInitErr.Message,
			"Make sure no other program (e.g. a SQLite viewer) has the database open. If you deleted AURA.db, also delete AURA.db-wal and AURA.db-shm next to it.",
			map[string]any{"path": config.DatabasePath()})
		return false
	}
	databaseIsNew = newDB
	config.SetStore(database.ConfigStore())
	logAction.AppendResult("database", config.DatabasePath())
	logAction.AppendResult("new_database", newDB)

	// SQLite can damage a database on a network share or FUSE, like Unraid's /mnt/user
	if filesystem := utils.SharedFilesystem(filepath.Dir(config.DatabasePath())); filesystem != "" {
		logAction.AppendWarning("database_storage", fmt.Sprintf("The database is on a %s filesystem, which can damage it. "+
			"Keep /config on a local disk. On Unraid use the pool path, like /mnt/cache/appdata/aura instead of /mnt/user/appdata/aura, or make appdata an exclusive share. "+
			"If /config has to be on a network share, set %s to a file on a local disk.", filesystem, config.DatabasePathEnv))
	}

	// Load the config from the database
	config.SetAppLoadingStep("Loading Configuration")
	config.Load(ctx)

	// Migrate now, so setup can use the new tables. Before v2 a migration needs the media server, so those wait for the warmup.
	if !newDB {
		if version, Err := database.GetCurrentVersion(ctx); Err.Message == "" && version >= 2 && version < database.LATEST_DB_VERSION {
			config.SetAppLoadingStep("Running Database Migrations")
			migrationsCompleted, _ := migration.RunMigrations()
			logAction.AppendResult("migrations", migrationsCompleted)
		}

		// Checked in the background, so startup doesn't wait for it
		go checkDatabase()
	}

	// Warn while AURA_DISABLE_AUTH is set, so it isn't left on by accident
	if config.AuthDisabledByEnv() {
		logAction.AppendWarning("authentication", fmt.Sprintf("Authentication is turned off by %s. Anyone who can reach aura can use it. Remove %s once you have access again.", config.DisableAuthEnv, config.DisableAuthEnv))
	}
	logAction.Done("aura " + APP_VERSION)

	// Print the config details (sanitized)
	config.Current.PrintDetails()

	// If the config is loaded, validate it.
	// A config that isn't set up yet goes straight to setup instead.
	if config.Loaded && !config.Current.IsSetUp() {
		config.Valid = false
		logging.Event(ctx, logging.LevelInfo, "aura is not set up yet, starting setup", nil)
	} else if config.Loaded {
		config.SetAppLoadingStep("Validating Configuration")
		config.Current.Validate(ctx)
	}

	if config.Loaded && config.Valid {
		success = true
	}

	return success
}

func runPreFlight() (success bool) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Preflight")
	defer ld.Log()
	config.SetAppLoadingStep("Performing Pre-Flight Checks")

	action := ld.AddAction("Checking Services", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	defer action.Complete()

	success = false
	config.AppFullyLoaded = false

	// Validate Media Server Connection
	// The media server may still be starting, for example when it starts with aura, so it's tried for a while
	config.SetAppLoadingStep("Validating Media Server Connection")
	var serverName, serverVersion string
	msErr := waitUntilReady(config.Current.MediaServer.Type, "Waiting for Media Server to Start", func() logging.LogErrorInfo {
		connectionOk, name, version, Err := mediaserver.TestConnection(ctx, &config.Current.MediaServer)
		if Err.Message == "" && (!connectionOk || name == "" || version == "") {
			Err = logging.LogErrorInfo{Message: fmt.Sprintf("%s didn't return its name and version", config.Current.MediaServer.Type)}
		}
		serverName, serverVersion = name, version
		return Err
	})
	if msErr.Message != "" {
		config.MediaServerValid = false
		return success
	}
	if config.Current.MediaServer.Type == "Jellyfin" || config.Current.MediaServer.Type == "Emby" || config.Current.MediaServer.Type == "Silo" {
		// Get Admin User for Emby/Jellyfin/Silo
		config.SetAppLoadingStep("Retrieving Media Server Admin User")
		ejUserID, initErr := mediaserver.GetAdminUser(ctx, &config.Current.MediaServer)
		if initErr.Message != "" {
			config.MediaServerValid = false
			return success
		} else if ejUserID == "" {
			config.MediaServerValid = false
			action.SetError(fmt.Sprintf("%s didn't return an admin user", config.Current.MediaServer.Type),
				fmt.Sprintf("Check that the %s API key belongs to an admin user", config.Current.MediaServer.Type), nil)
			return success
		}
		config.Current.MediaServer.UserID = ejUserID
	}
	config.MediaServerName = serverName
	action.AppendResult("media_server", fmt.Sprintf("%s %s (%s)", config.Current.MediaServer.Type, serverVersion, serverName))
	config.MediaServerValid = true

	// MediUX needs no sign in to read sets, aura starts without it
	config.SetAppLoadingStep("Checking MediUX")
	mediuxErr := waitUntilReady("MediUX", "Waiting for MediUX", func() logging.LogErrorInfo {
		return mediux.CheckAPI(ctx)
	})
	if mediuxErr.Message != "" {
		action.AppendWarning("mediux", "MediUX can't be reached, sets can't be loaded until it can: "+mediuxErr.Message)
	}

	if config.MediaServerValid || config.MediuxValid {
		success = true
	}

	return success
}

func runWarmup() (success bool) {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "Warmup")

	action := ld.AddAction("Initializing Application", logging.LevelInfo)
	ctx = logging.WithCurrentAction(ctx, action)
	config.SetAppLoadingStep("Warming Up Application")

	success = false

	// Cache: Add all MediUX Creators
	config.SetAppLoadingStep("Preloading MediUX Creators into Cache")
	mediux.PreloadMediuxCreators(ctx)

	// Cache: Get a list of all items in MediUX that has a set
	config.SetAppLoadingStep("Preloading MediUX Items with Sets into Cache")
	mediux.PreLoadMediuxItemsWithSets(ctx)

	// Database-Migration: for databases before v2, which need the media server, or a migration that failed in runBootstrap.
	// Nothing runs when the database is up to date.
	if !databaseIsNew {
		config.SetAppLoadingStep("Running Database Migrations")
		migrationsCompleted, _ := migration.RunMigrations()
		action.AppendResult("migrations", migrationsCompleted)
	}

	// New movies are added to the collections aura created for them,
	// and new items get a set from a favorite creator, if that is turned on
	mediaserver.OnNewItems = func(ctx context.Context, items []models.MediaItem) {
		mediaserver.AddNewMoviesToCreatedCollections(ctx, items)
		_, _ = autodownload.DownloadFromFavoriteCreators(ctx, items, models.SourceFavoriteCreatorsNewItem)
	}

	// A movie replaced by another edition gets its saved sets applied again
	mediaserver.OnEditionChanged = func(ctx context.Context, item models.MediaItem, oldEdition string) {
		_ = autodownload.ReapplyToNewEdition(ctx, item, oldEdition)
	}

	// The test sandbox, only in dev builds
	if sandbox.Enabled() {
		mediaserver.BeforeApplyImage = sandbox.BeforeApplyImage
		mediaserver.BeforeApplyImages = sandbox.BeforeApplyImages
		action.AppendResult("sandbox", "on, as this is a dev build")
	}

	// Sets saved for a Silo item in its other libraries use the item's file in each library
	database.GetMediaItemDetails = func(ctx context.Context, item *models.MediaItem) bool {
		found, Err := mediaserver.GetMediaItemDetails(ctx, item)
		return found && Err.Message == ""
	}

	// Cache: Load the library saved by the last load
	config.SetAppLoadingStep("Loading Media Server Data from the Database")
	loadedFromDatabase := mediaserver.LoadLibraryCacheFromDatabase(ctx)
	action.AppendResult("items_from_database", loadedFromDatabase)

	// Cache: Without a saved library, wait for the media server
	if loadedFromDatabase == 0 {
		config.SetAppLoadingStep("Preloading Media Server Data into Cache")
		_ = mediaserver.GetAllLibrarySectionsAndItems(ctx, false)
		logMediaServerCache(action)
	}

	// Database: Vacuum
	config.SetAppLoadingStep("Optimizing Database")
	vacuumErr := database.Vacuum(ctx)
	if vacuumErr.Message != "" {
		action.SetError("Database VACUUM failed: "+vacuumErr.Message, "Check that aura can write to its config folder and the disk isn't full", nil)
		action.Complete()
		ld.Log()
		return false
	}

	action.Donef("%d items ready", cache.LibraryStore.GetItemsCount())
	ld.Log()

	// Cache: With a saved library, load the media server in the background
	if loadedFromDatabase > 0 {
		go func() {
			defer logging.RecoverPanic("Loading Media Server Data in the Background")
			ctx, ld := logging.CreateLoggingContext(context.Background(), "Warmup")
			background := ld.AddAction("Loading Media Server Data in the Background", logging.LevelInfo)
			ctx = logging.WithCurrentAction(ctx, background)
			defer ld.Log()
			defer background.Complete()
			if mediaserver.GetAllLibrarySectionsAndItems(ctx, false) {
				statistics.RecordLibrarySnapshot(ctx)
			}
			logMediaServerCache(background)
		}()
	}

	config.SetAppLoadingStep("Starting Background Jobs")
	startJobs()

	// Initialize Media Server WebSocket Listener (if supported)
	autodownload.StartOrRestartPlexWebSocketClient()

	success = true
	return success
}

// startJobs schedules the background jobs and starts the Download Queue worker, in a run of its own
func startJobs() {
	_, ld := logging.CreateLoggingContext(context.Background(), "Starting Background Jobs")
	action := ld.AddAction("Starting Background Jobs", logging.LevelInfo)
	defer ld.Log()
	defer action.Complete()

	// Download Queue: Start the worker that processes download queue jobs from the database
	jobs.StartDownloadQueueWorker(context.Background())

	for name, start := range map[string]func() error{
		"AutoDownload":                        jobs.StartAutoDownloadJob,
		"Refresh Media Items and Collections": jobs.StartRefreshMediaItemsAndCollectionsJob,
		"Refresh MediUX Creators":             jobs.StartRefreshMediuxCreatorsJob,
		"Keep MediUX Signed In":               jobs.StartKeepMediuxSignedInJob,
		"Check for Media Item Changes":        jobs.StartCheckForMediaItemChangesJob,
		"Check for New Media Items":           jobs.StartCheckForNewMediaItemsJob,
		"Upgrade Saved Sets":                  jobs.StartUpgradeSavedSetsJob,
		"Check Items for New Sets":            jobs.StartHandleTempIgnoredItemsJob,
		"Backup Database":                     jobs.StartBackupDatabaseJob,
		"Check MediUX for Updated Sets":       jobs.StartCheckMediuxForUpdatedSetsJob,
	} {
		if err := start(); err != nil {
			action.AppendWarning(name, "Failed to schedule the job: "+err.Error())
		}
	}
	jobs.StartJobs()

	outcome, nextRuns := jobs.ScheduleSummary()
	action.SetOutcome(outcome)
	action.AppendResult("next_runs", nextRuns)
}

// The HTTP server, kept so it can be shut down
var apiServer = &http.Server{Handler: http.HandlerFunc(dispatch)}

func startAPI() {
	// Event streams stay open, so end them when shutting down
	apiServer.RegisterOnShutdown(httpx.CloseStreams)
	// Start HTTP Server
	logging.LOGGER.Info().Timestamp().Int("port", APP_PORT).
		Bool("full_routes", config.Loaded && config.Valid).
		Str("log_level", logging.LOGGER.GetLevel().String()).
		Msg("Starting HTTP Server")
	apiServer.Addr = fmt.Sprintf(":%d", APP_PORT)
	if err := apiServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logging.LOGGER.Fatal().Err(err).Msg("Failed to start server")
	}
}

// dispatch forwards to the currently active router.
func dispatch(w http.ResponseWriter, r *http.Request) {
	v := activeHandler.Load()
	h, ok := v.(http.Handler)
	if !ok || h == nil {
		// router not initialized yet (or stored value is wrong type)
		logging.LOGGER.Error().
			Timestamp().
			Str("path", r.URL.Path).
			Msg("activeHandler not initialized")
		http.Error(w, "Service starting up; router not initialized", http.StatusServiceUnavailable)
		return
	}

	h.ServeHTTP(w, r)
}

func logMediaServerCache(action *logging.LogAction) {
	action.SetOutcomef("%d libraries, %d items, %d collections", cache.LibraryStore.GetSectionsCount(),
		cache.LibraryStore.GetItemsCount(), len(cache.CollectionsStore.GetAllCollections()))
}
