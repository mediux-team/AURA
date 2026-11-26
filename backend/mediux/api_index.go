package mediux

import (
	"aura/logging"
	"context"
)

// How many index chunks are read at once
const chunkReadsAtOnce = 8

// apiManifestEntry is one chunk of an index
type apiManifestEntry struct {
	Path      string `json:"path"`
	UpdatedAt string `json:"updatedAt"` // A chunk with the same updatedAt hasn't changed
}

// readIndex reads every chunk of an index, like /shows or /users, a few at a time.
// read decodes one chunk, and is called one chunk at a time.
func readIndex[T any](ctx context.Context, indexPath string, read func(entries []T)) logging.LogErrorInfo {
	var manifest []apiManifestEntry
	if _, Err := getAPI(ctx, indexPath, &manifest, nil); Err.Message != "" {
		return Err
	}

	chunks := make([][]T, len(manifest))
	errs := make([]logging.LogErrorInfo, len(manifest))
	forEachLimited(len(manifest), chunkReadsAtOnce, func(i int) {
		_, errs[i] = getAPIVersion(ctx, manifest[i].Path, manifest[i].UpdatedAt, &chunks[i], nil)
	})
	for i, Err := range errs {
		if Err.Message != "" {
			return Err
		}
		read(chunks[i])
	}
	return logging.LogErrorInfo{}
}
