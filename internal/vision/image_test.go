package vision

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

// writePNG writes a solid-color w x h PNG to a temp file and returns its path.
func writePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 30, B: 30, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return writeTemp(t, "shot.png", buf.Bytes())
}

func writeTemp(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
	return path
}

func TestReadValidPNG(t *testing.T) {
	path := writePNG(t, 320, 200)
	img, err := Read(path, 0)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if img.Format != "png" {
		t.Errorf("Format = %q, want png", img.Format)
	}
	if img.MIMEType != "image/png" {
		t.Errorf("MIMEType = %q, want image/png", img.MIMEType)
	}
	if img.Width != 320 || img.Height != 200 {
		t.Errorf("dimensions = %dx%d, want 320x200", img.Width, img.Height)
	}
	if len(img.Data) == 0 {
		t.Error("Data is empty, want the original bytes")
	}
}

func TestReadValidJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	path := writeTemp(t, "shot.jpg", buf.Bytes())

	got, err := Read(path, 0)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if got.Format != "jpeg" {
		t.Errorf("Format = %q, want jpeg", got.Format)
	}
	if got.MIMEType != "image/jpeg" {
		t.Errorf("MIMEType = %q, want image/jpeg", got.MIMEType)
	}
	if got.Width != 64 || got.Height != 48 {
		t.Errorf("dimensions = %dx%d, want 64x48", got.Width, got.Height)
	}
}

func TestReadMissingFile(t *testing.T) {
	if _, err := Read(filepath.Join(t.TempDir(), "nope.png"), 0); err == nil {
		t.Fatal("Read: expected error for missing file")
	}
}

func TestReadInvalidImage(t *testing.T) {
	path := writeTemp(t, "notimage.png", []byte("this is definitely not an image"))
	if _, err := Read(path, 0); err == nil {
		t.Fatal("Read: expected error for non-image bytes")
	} else if !errors.Is(err, ErrUnsupportedImage) {
		t.Errorf("Read: error = %v, want ErrUnsupportedImage", err)
	}
}

func TestReadEmptyImage(t *testing.T) {
	path := writeTemp(t, "empty.png", nil)
	if _, err := Read(path, 0); err == nil {
		t.Fatal("Read: expected error for empty file")
	} else if !errors.Is(err, ErrUnsupportedImage) {
		t.Errorf("Read: error = %v, want ErrUnsupportedImage", err)
	}
}

func TestReadOversizedImage(t *testing.T) {
	path := writePNG(t, 320, 200)
	if _, err := Read(path, 8); err == nil {
		t.Fatal("Read: expected error for an image over the size cap")
	}
}
