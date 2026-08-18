package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/vision"
)

// writeDetectablePNG writes a synthetic screenshot large enough for the
// detector: a light background, a vertical divider rule, sparse sidebar text,
// and a block of code lines. It returns the path and the original PNG bytes.
func writeDetectablePNG(t *testing.T) (string, []byte) {
	t.Helper()
	const w, h = 200, 160
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 235, G: 235, B: 235, A: 255})
		}
	}
	for y := 0; y < h; y++ {
		img.Set(50, y, color.RGBA{}) // divider
	}
	for y := 20; y < h; y += 20 {
		for x := 6; x < 44; x += 20 {
			for dx := 0; dx < 3; dx++ {
				img.Set(x+dx, y, color.RGBA{})
			}
		}
	}
	for y := 40; y <= 120; y += 16 {
		for x := 60; x < 180; x += 4 {
			for dx := 0; dx < 3; dx++ {
				img.Set(x+dx, y, color.RGBA{})
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	path := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write png: %v", err)
	}
	return path, buf.Bytes()
}

// recordingStub records the image it received instead of contacting a model.
type recordingStub struct {
	out  string
	got  []byte
	mime string
}

func (s *recordingStub) Transcribe(_ context.Context, image []byte, mime string) (string, error) {
	s.got = image
	s.mime = mime
	return s.out, nil
}

func newRecordingClient(s *recordingStub) func(vision.Config) vision.Transcriber {
	return func(vision.Config) vision.Transcriber { return s }
}

func TestRunImageAutoCropsByDefault(t *testing.T) {
	path, original := writeDetectablePNG(t)
	stub := &recordingStub{out: "#property indicator_buffers 1\n"}

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newRecordingClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "crop: x=") {
		t.Errorf("stderr should report the crop; got: %s", errOut.String())
	}
	if stub.mime != "image/png" {
		t.Errorf("mime = %q, want image/png", stub.mime)
	}
	if bytes.Equal(stub.got, original) {
		t.Error("expected the model to receive a re-encoded crop, not the original bytes")
	}
}

func TestRunImageNoCropSendsOriginal(t *testing.T) {
	path, original := writeDetectablePNG(t)
	stub := &recordingStub{out: "#property indicator_buffers 1\n"}

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path, "--no-crop"}, &out, &errOut, newRecordingClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if strings.Contains(errOut.String(), "crop: x=") {
		t.Errorf("--no-crop should not report a crop; got: %s", errOut.String())
	}
	if !bytes.Equal(stub.got, original) {
		t.Error("--no-crop should send the original bytes unchanged")
	}
}

func TestRunImageFallbackUsesOriginal(t *testing.T) {
	// A uniform image has no detectable region, so preprocessing must fall
	// back to the original bytes rather than fail.
	img := image.NewRGBA(image.Rect(0, 0, 200, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode: %v", err)
	}
	path := filepath.Join(t.TempDir(), "blank.png")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}

	stub := &recordingStub{out: "#property indicator_buffers 1\n"}
	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newRecordingClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "using original image") {
		t.Errorf("stderr should report the fallback; got: %s", errOut.String())
	}
	if !bytes.Equal(stub.got, buf.Bytes()) {
		t.Error("fallback should send the original bytes unchanged")
	}
}

func TestRunImageDebugCropWritesFile(t *testing.T) {
	path, _ := writeDetectablePNG(t)
	stub := &recordingStub{out: "#property indicator_buffers 1\n"}
	debugPath := filepath.Join(t.TempDir(), "crop.png")

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path, "--debug-crop", debugPath}, &out, &errOut, newRecordingClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if _, err := os.Stat(debugPath); err != nil {
		t.Errorf("--debug-crop did not write the file: %v", err)
	}
}

func TestRunImageInvalidScale(t *testing.T) {
	for _, args := range [][]string{
		{"--image", "a.png", "--scale", "-1"},
		{"--image", "a.png", "--scale", "99"},
	} {
		var out, errOut bytes.Buffer
		if code := runApp(args, &out, &errOut, newRecordingClient(&recordingStub{})); code != 2 {
			t.Errorf("runApp(%v): exit = %d, want 2", args, code)
		}
	}
}

func TestRunImageInvalidPreprocessMode(t *testing.T) {
	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", "a.png", "--preprocess", "bogus"}, &out, &errOut, newRecordingClient(&recordingStub{}))
	if code != 2 {
		t.Errorf("runApp: exit = %d, want 2", code)
	}
}

func TestRunImageScaleOneNoUpscale(t *testing.T) {
	path, original := writeDetectablePNG(t)
	stub := &recordingStub{out: "#property indicator_buffers 1\n"}

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path, "--scale", "1"}, &out, &errOut, newRecordingClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "crop: x=") {
		t.Errorf("stderr should report the crop; got: %s", errOut.String())
	}
	if bytes.Equal(stub.got, original) {
		t.Error("expected a re-encoded crop even with --scale 1")
	}
}
