package mediux

import (
	"aura/logging"
	"context"
	"strings"
	"sync"
	"time"
)

// How often the MediUX config is read again
const apiConfigRefresh = 6 * time.Hour

type apiConfig struct {
	Languages []struct {
		Code string `json:"code"`
		Name string `json:"name"`
	} `json:"languages"`
	Editions []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"editions"`
	Images struct {
		Templates imageTemplates `json:"templates"`
	} `json:"images"`
}

type imageTemplates struct {
	Host     string `json:"host"`
	Original string `json:"original"`
	Size     string `json:"size"`
	JPG      string `json:"jpg"`
}

// Used until the config is read, the same as MediUX's. No host is ImagesURL.
var defaultImageTemplates = imageTemplates{
	Host:     "",
	Original: "{host}/{area}/original/{id}.{extension}",
	Size:     "{host}/{area}/{size}/{id}.avif",
	JPG:      "{host}/assets/jpg/{id}.jpg",
}

var loadedConfig = struct {
	sync.Mutex
	languages map[string]string
	editions  map[string]string
	templates imageTemplates
	readAt    time.Time
}{templates: defaultImageTemplates}

// loadAPIConfig reads the MediUX config when it hasn't been read lately
func loadAPIConfig(ctx context.Context) {
	loadedConfig.Lock()
	fresh := time.Since(loadedConfig.readAt) < apiConfigRefresh
	loadedConfig.Unlock()
	if fresh {
		return
	}

	var cfg apiConfig
	if _, Err := getAPI(ctx, "/config", &cfg, nil); Err.Message != "" {
		logging.Event(ctx, logging.LevelWarn, "Failed to read the MediUX config, using the defaults", map[string]any{"error": Err.Message})
		// Try again in a few minutes
		loadedConfig.Lock()
		loadedConfig.readAt = time.Now().Add(5*time.Minute - apiConfigRefresh)
		loadedConfig.Unlock()
		return
	}

	languages := map[string]string{}
	for _, language := range cfg.Languages {
		languages[language.Code] = language.Name
	}
	editions := map[string]string{}
	for _, edition := range cfg.Editions {
		editions[edition.ID] = edition.Name
	}
	templates := cfg.Images.Templates
	if templates.Host == "" || templates.Original == "" || templates.Size == "" || templates.JPG == "" {
		templates = defaultImageTemplates
	}

	loadedConfig.Lock()
	loadedConfig.languages = languages
	loadedConfig.editions = editions
	loadedConfig.templates = templates
	loadedConfig.readAt = time.Now()
	loadedConfig.Unlock()
}

// languageName is a language's name from its ISO 639-1 code, English when there isn't one
func languageName(ctx context.Context, code string) string {
	if code == "" {
		return "English"
	}
	loadAPIConfig(ctx)
	loadedConfig.Lock()
	defer loadedConfig.Unlock()
	if name, found := loadedConfig.languages[code]; found {
		return name
	}
	return code
}

// imageTemplatesFor returns the image URL templates, with the host filled in. It doesn't read the config, reading Sets does.
func imageTemplatesFor() imageTemplates {
	loadedConfig.Lock()
	t := loadedConfig.templates
	loadedConfig.Unlock()
	host := t.Host
	if host == "" {
		host = ImagesURL
	}
	return imageTemplates{
		Host:     host,
		Original: strings.ReplaceAll(t.Original, "{host}", host),
		Size:     strings.ReplaceAll(t.Size, "{host}", host),
		JPG:      strings.ReplaceAll(t.JPG, "{host}", host),
	}
}

// CheckAPI checks that MediUX can be reached
func CheckAPI(ctx context.Context) logging.LogErrorInfo {
	_, Err := getAPI(ctx, "/config", nil, nil)
	return Err
}
