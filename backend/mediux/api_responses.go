package mediux

import (
	"aura/database"
	"aura/logging"
	"bytes"
	"compress/gzip"
	"container/list"
	"context"
	"io"
	"sync"
	"time"
)

// The most bytes of responses kept in memory, the least recently used go first. Set in tests.
var maxMemoryResponseBytes = 64 << 20

// The most gzipped bytes of responses kept in the database, so MediUX can answer 304 after a restart
const maxKeptResponseBytes = 64 << 20

// How long new and used responses wait before they're written to the database together
const keepDelay = 5 * time.Second

// How often the database's responses are trimmed to the limit
const trimInterval = time.Hour

// cachedResponse is a response with its ETag, and an index chunk's updatedAt
type cachedResponse struct {
	etag    string
	body    []byte
	version string
}

type memoryEntry struct {
	path string
	cachedResponse
}

// responseCache is the responses in memory, the most recently used at the front of order
var responseCache = struct {
	sync.Mutex
	entries map[string]*list.Element
	order   *list.List
	bytes   int
}{entries: map[string]*list.Element{}, order: list.New()}

// Set in tests
var (
	getKeptResponse   = database.GetMediuxResponse
	saveKeptResponses = database.SaveMediuxResponses
	trimKeptResponses = database.TrimMediuxResponses
)

// keepQueue is the responses waiting to be written to the database, by URL
var keepQueue = struct {
	sync.Mutex
	saves    map[string]cachedResponse
	used     map[string]bool
	timer    *time.Timer
	lastTrim time.Time
}{saves: map[string]cachedResponse{}, used: map[string]bool{}}

// resetResponseCache forgets the responses in memory
func resetResponseCache() {
	responseCache.Lock()
	defer responseCache.Unlock()
	responseCache.entries = map[string]*list.Element{}
	responseCache.order = list.New()
	responseCache.bytes = 0
}

// cachedFor is the kept response for a path, from memory or else the database
func cachedFor(ctx context.Context, apiPath string) (cachedResponse, bool) {
	responseCache.Lock()
	if element, ok := responseCache.entries[apiPath]; ok {
		responseCache.order.MoveToFront(element)
		cached := element.Value.(*memoryEntry).cachedResponse
		responseCache.Unlock()
		return cached, true
	}
	responseCache.Unlock()

	kept, found, Err := getKeptResponse(ctx, APIURL+apiPath)
	if Err.Message != "" || !found {
		return cachedResponse{}, false
	}
	body, err := gunzip(kept.Body)
	if err != nil {
		return cachedResponse{}, false
	}
	cached := cachedResponse{etag: kept.ETag, body: body, version: kept.Version}
	remember(apiPath, cached)
	return cached, true
}

// remember keeps a response in memory, dropping the least recently used ones over the limit
func remember(apiPath string, cached cachedResponse) {
	responseCache.Lock()
	defer responseCache.Unlock()
	if element, ok := responseCache.entries[apiPath]; ok {
		responseCache.bytes -= len(element.Value.(*memoryEntry).body)
		responseCache.order.Remove(element)
	}
	responseCache.entries[apiPath] = responseCache.order.PushFront(&memoryEntry{path: apiPath, cachedResponse: cached})
	responseCache.bytes += len(cached.body)
	for responseCache.bytes > maxMemoryResponseBytes && responseCache.order.Len() > 1 {
		oldest := responseCache.order.Back()
		entry := oldest.Value.(*memoryEntry)
		responseCache.bytes -= len(entry.body)
		responseCache.order.Remove(oldest)
		delete(responseCache.entries, entry.path)
	}
}

// cacheResponse keeps a new response in memory and, shortly after, in the database
func cacheResponse(apiPath string, cached cachedResponse) {
	remember(apiPath, cached)
	keepQueue.Lock()
	keepQueue.saves[APIURL+apiPath] = cached
	scheduleKeep()
	keepQueue.Unlock()
}

// markUsed notes that a kept response was used, so it's kept longer than ones that aren't
func markUsed(apiPath string) {
	keepQueue.Lock()
	keepQueue.used[APIURL+apiPath] = true
	scheduleKeep()
	keepQueue.Unlock()
}

// scheduleKeep writes the waiting responses after keepDelay, keepQueue must be locked
func scheduleKeep() {
	if keepQueue.timer == nil {
		keepQueue.timer = time.AfterFunc(keepDelay, func() { flushKeptResponses(context.Background()) })
	}
}

// flushKeptResponses writes the waiting responses to the database, and trims it now and then
func flushKeptResponses(ctx context.Context) {
	defer logging.RecoverPanic("Keep MediUX Responses")
	keepQueue.Lock()
	saves, used := keepQueue.saves, keepQueue.used
	keepQueue.saves, keepQueue.used = map[string]cachedResponse{}, map[string]bool{}
	keepQueue.timer = nil
	trim := time.Since(keepQueue.lastTrim) >= trimInterval
	if trim {
		keepQueue.lastTrim = time.Now()
	}
	keepQueue.Unlock()

	responses := []database.MediuxResponse{}
	for url, cached := range saves {
		body, err := gzipBytes(cached.body)
		if err != nil {
			continue
		}
		responses = append(responses, database.MediuxResponse{URL: url, ETag: cached.etag, Body: body, Version: cached.version})
	}
	usedURLs := []string{}
	for url := range used {
		if _, saved := saves[url]; !saved {
			usedURLs = append(usedURLs, url)
		}
	}
	if len(responses) > 0 || len(usedURLs) > 0 {
		if Err := saveKeptResponses(ctx, responses, usedURLs); Err.Message != "" && database.Client != nil {
			logging.Event(ctx, logging.LevelWarn, "Failed to keep the MediUX responses", map[string]any{"error": Err.Message})
		}
	}
	if trim {
		if _, Err := trimKeptResponses(ctx, maxKeptResponseBytes); Err.Message != "" && database.Client != nil {
			logging.Event(ctx, logging.LevelWarn, "Failed to trim the kept MediUX responses", map[string]any{"error": Err.Message})
		}
	}
}

func gzipBytes(body []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer := gzip.NewWriter(&buf)
	if _, err := writer.Write(body); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func gunzip(body []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}
