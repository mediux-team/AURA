package mediux

import (
	"aura/logging"
	"context"
	"fmt"
	"strconv"
	"strings"
)

// How many index chunks are read at once
const chunkReadsAtOnce = 8

// apiManifestEntry is one chunk of an index
type apiManifestEntry struct {
	Path      string `json:"path"`
	UpdatedAt string `json:"updatedAt"` // A chunk with the same updatedAt and itemCount hasn't changed
	ItemCount int    `json:"itemCount"`
}

// Chunks kept before MediUX fixed an index are read again once, as the fix didn't change every chunk's updatedAt
var indexFixedOn = map[string]string{"/users": "2026-12-08"}

// readIndex reads every chunk of an index, like /shows or /users, a few at a time.
// read decodes one chunk, and is called one chunk at a time.
// A chunk that can't be read is skipped with a warning, unless none of them can be. It returns how many were skipped.
func readIndex[T any](ctx context.Context, indexPath string, read func(entries []T)) (skipped int, Err logging.LogErrorInfo) {
	ctx, logAction := logging.AddSubActionToContext(ctx, fmt.Sprintf("Reading the MediUX %s Index", indexPath), logging.LevelDebug)
	defer logAction.Complete()

	var manifest []apiManifestEntry
	if _, Err := getAPI(ctx, indexPath, &manifest, nil); Err.Message != "" {
		logAction.SetErrorFromInfo(Err)
		return 0, *logAction.Error
	}

	// Each chunk logs on its own, so a skipped one isn't an error
	chunks := make([][]T, len(manifest))
	errs := make([]logging.LogErrorInfo, len(manifest))
	chunkLogs := make([]*logging.LogAction, len(manifest))
	forEachLimited(len(manifest), chunkReadsAtOnce, func(i int) {
		chunkLogs[i] = &logging.LogAction{Level: logging.LevelDebug}
		chunkCtx := logging.WithCurrentAction(ctx, chunkLogs[i])
		version := manifest[i].UpdatedAt + "|" + strconv.Itoa(manifest[i].ItemCount)
		if fixedOn := indexFixedOn[indexPath]; fixedOn != "" {
			version += "|" + fixedOn
		}
		_, errs[i] = getAPIVersion(chunkCtx, manifest[i].Path, version, &chunks[i], nil)
	})

	// The chunks are counted by how they were read, rather than a step each
	readCount, kept, notModified, fetched := 0, 0, 0, 0
	for i, Err := range errs {
		if Err.Message != "" {
			skipped++
			logAction.AppendWarning("skipped_chunks", map[string]any{manifest[i].Path: Err.Message})
			continue
		}
		if steps := chunkLogs[i].SubActions; len(steps) > 0 {
			switch outcome := steps[0].Outcome; {
			case outcome == sourceNotModified:
				notModified++
			case strings.HasPrefix(outcome, sourceFetched):
				fetched++
			default:
				kept++
			}
		}
		read(chunks[i])
		readCount++
	}
	logAction.AppendResult("chunks", len(manifest))
	if skipped > 0 {
		logAction.AppendResult("skipped", skipped)
	}
	logAction.SetOutcomef("%d chunks: %d kept, %d not modified, %d fetched", len(manifest), kept, notModified, fetched)
	if readCount == 0 && skipped > 0 {
		logAction.SetErrorFromInfo(errs[0])
		return skipped, *logAction.Error
	}
	return skipped, logging.LogErrorInfo{}
}
