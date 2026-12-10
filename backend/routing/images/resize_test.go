package routes_images

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func testImage(t *testing.T, width, height int, transparent bool) ([]byte, string) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			alpha := uint8(255)
			if transparent && x < width/2 {
				alpha = 0
			}
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: uint8(x + y), A: alpha})
		}
	}
	var out bytes.Buffer
	if transparent {
		if err := png.Encode(&out, img); err != nil {
			t.Fatal(err)
		}
		return out.Bytes(), "image/png"
	}
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes(), "image/jpeg"
}

func serveResized(t *testing.T, data []byte, contentType, query string) *httptest.ResponseRecorder {
	t.Helper()
	handler := Resize(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		w.Write(data)
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/images/media/item?rating_key=1"+query, nil))
	return rec
}

func TestResizeScalesDown(t *testing.T) {
	data, contentType := testImage(t, 1000, 1500, false)
	rec := serveResized(t, data, contentType, "&w=384")

	if got := rec.Header().Get("Content-Type"); got != "image/jpeg" {
		t.Fatalf("content type = %q", got)
	}
	config, _, err := image.DecodeConfig(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if config.Width != 384 || config.Height != 576 {
		t.Fatalf("size = %dx%d, want 384x576", config.Width, config.Height)
	}
}

func TestResizeKeepsTransparentAsPNG(t *testing.T) {
	data, contentType := testImage(t, 800, 300, true)
	rec := serveResized(t, data, contentType, "&w=256")

	if got := rec.Header().Get("Content-Type"); got != "image/png" {
		t.Fatalf("content type = %q", got)
	}
	img, err := png.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 256 {
		t.Fatalf("width = %d", img.Bounds().Dx())
	}
	if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
		t.Fatalf("left side should stay see-through, alpha = %d", alpha)
	}
}

func TestResizeSendsOriginal(t *testing.T) {
	small, contentType := testImage(t, 200, 300, false)
	large, _ := testImage(t, 1000, 1500, false)

	tests := map[string]struct {
		data  []byte
		query string
	}{
		"already smaller":   {small, "&w=384"},
		"no width":          {large, ""},
		"width not allowed": {large, "&w=385"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			rec := serveResized(t, test.data, contentType, test.query)
			if !bytes.Equal(rec.Body.Bytes(), test.data) {
				t.Fatal("the original image should be sent")
			}
		})
	}
}

func TestResizeLeavesErrors(t *testing.T) {
	handler := Resize(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"status":"error"}`))
	}))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/images/mediux/avatar?username=x&w=64", nil))

	if rec.Code != http.StatusNotFound || rec.Body.String() != `{"status":"error"}` {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}
