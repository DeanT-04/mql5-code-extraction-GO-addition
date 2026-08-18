package main

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/vision"
)

// writeTestPNG writes a small valid PNG screenshot and returns its path.
func writeTestPNG(t *testing.T) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 24, 16))
	for x := 0; x < 24; x++ {
		for y := 0; y < 16; y++ {
			img.Set(x, y, color.RGBA{R: 90, G: 90, B: 90, A: 255})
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
	return path
}

// stubTranscriber returns a fixed transcription, substituting for the model.
type stubTranscriber struct {
	out string
	err error
}

func (s stubTranscriber) Transcribe(_ context.Context, _ []byte, _ string) (string, error) {
	return s.out, s.err
}

func newStubClient(s stubTranscriber) func(vision.Config) vision.Transcriber {
	return func(vision.Config) vision.Transcriber { return s }
}

func TestRunImageModeParsesTranscription(t *testing.T) {
	path := writeTestPNG(t)
	const transcription = "#property indicator_buffers 4\n#property indicator_color1 clrDodgerBlue\n#include <Trade/Trade.mqh>\n"
	stub := stubTranscriber{out: "```mql5\n" + transcription + "```"}

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newStubClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}

	got := out.String()
	for _, want := range []string{
		"property\tindicator_buffers\t4\n",
		"property\tindicator_color1\tclrDodgerBlue\n",
		"include\tsystem\tTrade/Trade.mqh\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q; got:\n%s", want, got)
		}
	}
}

func TestRunImageModeWritesRawOut(t *testing.T) {
	path := writeTestPNG(t)
	const raw = "Here is the code:\n```\n#property indicator_buffers 1\n```\nDone.\n"
	stub := stubTranscriber{out: raw}
	rawOut := filepath.Join(t.TempDir(), "raw.txt")

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path, "--raw-out", rawOut}, &out, &errOut, newStubClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}

	got, err := os.ReadFile(rawOut)
	if err != nil {
		t.Fatalf("read raw-out: %v", err)
	}
	if string(got) != raw {
		t.Errorf("raw-out = %q, want the unmodified response %q", got, raw)
	}
}

func TestRunImageModeWarnsOnUnclear(t *testing.T) {
	path := writeTestPNG(t)
	stub := stubTranscriber{out: "#property indicator_color1 [UNCLEAR]\n"}

	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newStubClient(stub))
	if code != 0 {
		t.Fatalf("runApp: exit %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "[UNCLEAR]") {
		t.Errorf("stderr does not mention [UNCLEAR]; got: %s", errOut.String())
	}
	// Extraction still proceeds with whatever could be read.
	if !strings.Contains(out.String(), "property\tindicator_color1\t[UNCLEAR]\n") {
		t.Errorf("output missing the partial property; got: %s", out.String())
	}
}

func TestRunImageMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.png")
	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newStubClient(stubTranscriber{}))
	if code != 1 {
		t.Errorf("runApp: exit = %d, want 1", code)
	}
	if errOut.Len() == 0 {
		t.Error("runApp: expected an error message on stderr")
	}
}

func TestRunImageInvalidImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(path, []byte("not an image"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", path}, &out, &errOut, newStubClient(stubTranscriber{}))
	if code != 1 {
		t.Errorf("runApp: exit = %d, want 1", code)
	}
}

func TestRunImageAndPositionalConflict(t *testing.T) {
	var out, errOut bytes.Buffer
	code := runApp([]string{"--image", "a.png", "b.mq5"}, &out, &errOut, newStubClient(stubTranscriber{}))
	if code != 2 {
		t.Errorf("runApp: exit = %d, want 2", code)
	}
}

func TestRunImageInvalidMaxMiB(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{"negative", []string{"--image", "a.png", "--max-image-mb", "-1"}},
		{"overflow", []string{"--image", "a.png", "--max-image-mb", "9223372036854775807"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := runApp(tc.args, &out, &errOut, newStubClient(stubTranscriber{})); code != 2 {
				t.Errorf("runApp: exit = %d, want 2", code)
			}
		})
	}
}

func TestRunImageMissingServerFailsClearly(t *testing.T) {
	// Reserve a port and close it so nothing is listening; a real client
	// against it must fail with a clear, non-panicking error.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	path := writeTestPNG(t)
	var out, errOut bytes.Buffer
	code := runApp([]string{
		"--image", path,
		"--base-url", "http://" + addr,
		"--timeout", "500ms",
	}, &out, &errOut, func(cfg vision.Config) vision.Transcriber {
		return vision.NewClient(cfg)
	})
	if code != 1 {
		t.Errorf("runApp: exit = %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "llama-server") {
		t.Errorf("stderr should name the llama-server dependency; got: %s", errOut.String())
	}
}
