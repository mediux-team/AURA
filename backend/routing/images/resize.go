package routes_images

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	_ "image/gif"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

// Widths the web UI asks for with ?w=, the same as Next's image sizes
var resizeWidths = []int{64, 96, 128, 256, 384, 640, 750, 828, 1080, 1200, 1920, 2048, 3840}

// Resized images kept in memory, so a grid shown again isn't resized again
const resizeCacheBytes = 64 << 20

// One resize per CPU at a time
var resizeSlots = make(chan struct{}, runtime.NumCPU())

// Resize sends a smaller copy of the image when the request has ?w=, for the web UI's image grids.
// Images already that small, and anything that isn't an image, are sent as they are.
func Resize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		width, _ := strconv.Atoi(r.URL.Query().Get("w"))
		if r.Method != http.MethodGet || !slices.Contains(resizeWidths, width) {
			next.ServeHTTP(w, r)
			return
		}

		// The handler writes the full image here, its headers go straight to w
		buf := &bufferedWriter{header: w.Header()}
		next.ServeHTTP(buf, r)

		data := buf.body.Bytes()
		if buf.status == http.StatusOK && strings.HasPrefix(w.Header().Get("Content-Type"), "image/") {
			if small, contentType, ok := resizeImage(data, width); ok {
				data = small
				w.Header().Set("Content-Type", contentType)
			}
		}
		w.Header().Del("Content-Length")
		if buf.status != 0 {
			w.WriteHeader(buf.status)
		}
		w.Write(data)
	})
}

type bufferedWriter struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedWriter) Header() http.Header { return b.header }

func (b *bufferedWriter) WriteHeader(status int) {
	if b.status == 0 {
		b.status = status
	}
}

func (b *bufferedWriter) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

// resizeImage scales the image down to width. ok is false when the original should be sent.
func resizeImage(data []byte, width int) (resized []byte, contentType string, ok bool) {
	key := fmt.Sprintf("%x-%d", sha256.Sum256(data), width)
	if entry, found := resizeCache.get(key); found {
		return entry.data, entry.contentType, entry.data != nil
	}

	// Already small enough
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= width {
		return nil, "", false
	}

	resizeSlots <- struct{}{}
	defer func() { <-resizeSlots }()

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", false
	}
	bounds := src.Bounds()
	height := max(1, bounds.Dy()*width/bounds.Dx())
	dst := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Src, nil)

	// Logos keep their see-through parts as PNG, everything else is JPEG
	var out bytes.Buffer
	contentType = "image/jpeg"
	if opaque, isOpaque := src.(interface{ Opaque() bool }); isOpaque && !opaque.Opaque() {
		contentType = "image/png"
		err = png.Encode(&out, dst)
	} else {
		err = jpeg.Encode(&out, dst, &jpeg.Options{Quality: 80})
	}

	// Keep the original when it's smaller anyway
	if err != nil || out.Len() >= len(data) {
		resizeCache.add(key, nil, "")
		return nil, "", false
	}
	resizeCache.add(key, out.Bytes(), contentType)
	return out.Bytes(), contentType, true
}

type resizeEntry struct {
	key         string
	data        []byte
	contentType string
}

type lruCache struct {
	mu    sync.Mutex
	items map[string]*list.Element
	order *list.List
	bytes int
	limit int
}

var resizeCache = &lruCache{items: map[string]*list.Element{}, order: list.New(), limit: resizeCacheBytes}

func (c *lruCache) get(key string) (resizeEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	element, found := c.items[key]
	if !found {
		return resizeEntry{}, false
	}
	c.order.MoveToFront(element)
	return element.Value.(resizeEntry), true
}

func (c *lruCache) add(key string, data []byte, contentType string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, found := c.items[key]; found {
		return
	}
	c.items[key] = c.order.PushFront(resizeEntry{key: key, data: data, contentType: contentType})
	c.bytes += len(data)
	for c.bytes > c.limit && c.order.Len() > 0 {
		oldest := c.order.Back()
		entry := c.order.Remove(oldest).(resizeEntry)
		delete(c.items, entry.key)
		c.bytes -= len(entry.data)
	}
}
