package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
	"testing"
	"time"
)

func testContext() context.Context {
	ctx, ld := logging.CreateLoggingContext(context.Background(), "test")
	return logging.WithCurrentAction(ctx, ld.AddAction("test", logging.LevelInfo))
}

// skipAPIConfig uses the default image templates, without asking MediUX
func skipAPIConfig(t *testing.T) {
	loadedConfig.Lock()
	previous := loadedConfig.readAt
	loadedConfig.readAt = time.Now()
	loadedConfig.templates = defaultImageTemplates
	loadedConfig.Unlock()
	t.Cleanup(func() {
		loadedConfig.Lock()
		loadedConfig.readAt = previous
		loadedConfig.Unlock()
	})
}

func TestImageURL(t *testing.T) {
	previous := config.Current
	t.Cleanup(func() { config.Current = previous })
	skipAPIConfig(t)
	config.Current.Mediux.DownloadQuality = "original"
	image := models.ImageFile{ID: "asset", Extension: "png", Modified: time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)}

	if url, Err := ImageURL(testContext(), image, ImageQualityOriginal); Err.Message != "" || url != ImagesURL+"/assets/original/asset.png" {
		t.Errorf("original = %q, %s", url, Err.Message)
	}
	if url, _ := ImageURL(testContext(), image, ImageQualityThumb); url != ImagesURL+"/assets/w300/asset.avif" {
		t.Errorf("thumb = %q", url)
	}
	if url, _ := ImageURL(testContext(), image, ImageQualityOptimized); url != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("optimized = %q", url)
	}
	// Optimized downloads are set in the config
	config.Current.Mediux.DownloadQuality = "optimized"
	if url, _ := ImageURL(testContext(), image, ImageQualityOriginal); url != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("original when optimized = %q", url)
	}
	if _, Err := ImageURL(testContext(), models.ImageFile{}, ImageQualityOriginal); Err.Message == "" {
		t.Error("an empty asset ID should fail")
	}
	if _, Err := ImageURL(testContext(), image, "huge"); Err.Message == "" {
		t.Error("an unknown quality should fail")
	}

	if got := NotificationImageURL(testContext(), image); got != ImagesURL+"/assets/jpg/asset.jpg" {
		t.Errorf("NotificationImageURL = %q", got)
	}
	if NotificationImageURL(testContext(), models.ImageFile{}) != "" {
		t.Error("an image without an ID should have no URL")
	}
}
