package mediux

import (
	"aura/config"
	"aura/logging"
	"aura/models"
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

// ImageURL is where an image is on MediUX, in a quality. Original is the JPG when the Download Quality is optimized.
func ImageURL(ctx context.Context, image models.ImageFile, imageQuality ImageQuality) (imageURL string, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("MediUX: Constructing Image URL for Asset ID '%s'", image.ID), logging.LevelTrace)
	defer logAction.Complete()

	if image.ID == "" {
		logAction.SetError("Asset ID is required to construct MediUX URL", "Please provide a valid Asset ID.", nil)
		return "", *logAction.Error
	}
	if imageQuality != ImageQualityOriginal && imageQuality != ImageQualityThumb && imageQuality != ImageQualityOptimized {
		logAction.SetError("Invalid quality parameter", "Quality must be either 'original', 'thumb', or 'optimized'.",
			map[string]any{"imageQuality": imageQuality})
		return "", *logAction.Error
	}

	// With the Download Quality set to optimized, Original is the JPG too
	if imageQuality != ImageQualityThumb && config.Current.Mediux.DownloadQuality == "optimized" {
		imageQuality = ImageQualityOptimized
	}

	templates := imageTemplatesFor()
	switch imageQuality {
	case ImageQualityThumb:
		imageURL = fillImageTemplate(templates.Size, "assets", "w300", image.ID, "")
	case ImageQualityOptimized:
		imageURL = fillImageTemplate(templates.JPG, "assets", "", image.ID, "")
	case ImageQualityOriginal:
		extension, Err := assetExtension(ctx, image)
		if Err.Message != "" {
			logAction.SetErrorFromInfo(Err)
			return "", *logAction.Error
		}
		imageURL = fillImageTemplate(templates.Original, "assets", "", image.ID, extension)
	}

	logAction.AppendResult("url", imageURL)
	logAction.AppendResult("imageQuality", imageQuality)
	return imageURL, logging.LogErrorInfo{}
}

// NotificationImageURL is an image's JPG, which every notification provider can show
func NotificationImageURL(ctx context.Context, image models.ImageFile) string {
	if image.ID == "" {
		return ""
	}
	return fillImageTemplate(imageTemplatesFor().JPG, "assets", "", image.ID, "")
}

// originalImageURL is the full quality image on MediUX, whatever the Download Quality. Empty without the file type.
func originalImageURL(id, extension string) string {
	if id == "" || extension == "" {
		return ""
	}
	return fillImageTemplate(imageTemplatesFor().Original, "assets", "", id, strings.TrimPrefix(extension, "."))
}

func fillImageTemplate(template, area, size, id, extension string) string {
	return strings.NewReplacer("{area}", area, "{size}", size, "{id}", id, "{extension}", extension).Replace(template)
}

// Each asset's file extension, so an asset is only looked up once
var assetExtensions = struct {
	sync.Mutex
	byID map[string]string
}{byID: map[string]string{}}

// assetExtension is an image's file extension, from MediUX when it wasn't saved with the image
func assetExtension(ctx context.Context, image models.ImageFile) (string, logging.LogErrorInfo) {
	if image.Extension != "" {
		return image.Extension, logging.LogErrorInfo{}
	}

	assetExtensions.Lock()
	extension, found := assetExtensions.byID[image.ID]
	assetExtensions.Unlock()
	if found {
		return extension, logging.LogErrorInfo{}
	}

	var asset struct {
		Extension string `json:"extension"`
	}
	if _, Err := getAPI(ctx, "/assets/"+url.PathEscape(image.ID), &asset, nil); Err.Message != "" {
		return "", Err
	}
	if asset.Extension == "" {
		return "", logging.LogErrorInfo{Message: "MediUX didn't say the image's file type", Detail: map[string]any{"asset_id": image.ID}}
	}

	assetExtensions.Lock()
	assetExtensions.byID[image.ID] = asset.Extension
	assetExtensions.Unlock()
	return asset.Extension, logging.LogErrorInfo{}
}
