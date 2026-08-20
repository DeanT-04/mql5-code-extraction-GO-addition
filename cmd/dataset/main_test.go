package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/dataset"
)

// fakeAcquire records its inputs and returns a canned result; it performs no
// network or process work.
type fakeAcquire struct {
	called bool
	gotURL string
	gotDir string
	meta   *dataset.Metadata
	err    error
}

func (f *fakeAcquire) acquire(_ context.Context, rawURL, dir string, _ io.Writer) (*dataset.Metadata, error) {
	f.called = true
	f.gotURL = rawURL
	f.gotDir = dir
	return f.meta, f.err
}

func TestRunNoArgsUsageError(t *testing.T) {
	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut, f.acquire); code != 2 {
		t.Errorf("run: exit = %d, want 2", code)
	}
	if f.called {
		t.Error("acquire must not be called for a usage error")
	}
}

func TestRunTooManyArgsUsageError(t *testing.T) {
	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run([]string{"u1", "u2"}, &out, &errOut, f.acquire); code != 2 {
		t.Errorf("run: exit = %d, want 2", code)
	}
	if f.called {
		t.Error("acquire must not be called for a usage error")
	}
}

func TestRunUnsupportedURL(t *testing.T) {
	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run([]string{"https://example.com/not-youtube"}, &out, &errOut, f.acquire); code != 2 {
		t.Errorf("run: exit = %d, want 2", code)
	}
	if f.called {
		t.Error("acquire must not be called for an unsupported URL")
	}
	if errOut.Len() == 0 {
		t.Error("run: expected an error message on stderr")
	}
}

func TestRunAcquiresAndPrintsSummary(t *testing.T) {
	root := filepath.Join(t.TempDir(), "datasets", "youtube")
	f := &fakeAcquire{
		meta: &dataset.Metadata{
			VideoID:        "h8lZCEpiFOI",
			Title:          "Example",
			Duration:       12.5,
			Resolution:     "1280x720",
			SourceFilename: "video.mp4",
		},
	}
	var out, errOut bytes.Buffer
	code := run([]string{"-out", root, "https://youtu.be/h8lZCEpiFOI?si=abc"}, &out, &errOut, f.acquire)
	if code != 0 {
		t.Fatalf("run: exit = %d, stderr: %s", code, errOut.String())
	}
	if !f.called {
		t.Fatal("acquire was not called")
	}
	if f.gotURL != "https://youtu.be/h8lZCEpiFOI?si=abc" {
		t.Errorf("acquire URL = %q", f.gotURL)
	}
	if want := filepath.Join(root, "h8lZCEpiFOI"); f.gotDir != want {
		t.Errorf("acquire dir = %q, want %q", f.gotDir, want)
	}
	got := out.String()
	for _, want := range []string{
		"video_id\th8lZCEpiFOI\n",
		"title\tExample\n",
		"duration_seconds\t12.5\n",
		"resolution\t1280x720\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q; got:\n%s", want, got)
		}
	}
}

func TestRunAlreadyDownloaded(t *testing.T) {
	root := filepath.Join(t.TempDir(), "datasets", "youtube")
	dir := dataset.Dir(root, "h8lZCEpiFOI")
	if err := os.MkdirAll(dataset.SourceDir(dir), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dataset.SourceDir(dir), "video.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if err := dataset.WriteMetadata(dataset.MetadataPath(dir), dataset.Metadata{VideoID: "h8lZCEpiFOI"}); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}

	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run([]string{"-out", root, "https://youtu.be/h8lZCEpiFOI"}, &out, &errOut, f.acquire); code != 0 {
		t.Fatalf("run: exit = %d, stderr: %s", code, errOut.String())
	}
	if f.called {
		t.Error("acquire must not be called when the dataset already exists")
	}
	if !strings.Contains(out.String(), "already downloaded") {
		t.Errorf("output = %q, want 'already downloaded'", out.String())
	}
}

func TestRunIncompleteDatasetRefused(t *testing.T) {
	root := filepath.Join(t.TempDir(), "datasets", "youtube")
	dir := dataset.Dir(root, "h8lZCEpiFOI")
	// Directory exists but has no metadata and no video.
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run([]string{"-out", root, "https://youtu.be/h8lZCEpiFOI"}, &out, &errOut, f.acquire); code != 1 {
		t.Errorf("run: exit = %d, want 1", code)
	}
	if f.called {
		t.Error("acquire must not be called for an incomplete dataset")
	}
	if !strings.Contains(errOut.String(), "incomplete") {
		t.Errorf("stderr = %q, want 'incomplete'", errOut.String())
	}
}

func TestRunAcquireError(t *testing.T) {
	root := filepath.Join(t.TempDir(), "datasets", "youtube")
	f := &fakeAcquire{err: errors.New("yt-dlp not found in PATH")}
	var out, errOut bytes.Buffer
	if code := run([]string{"-out", root, "https://youtu.be/h8lZCEpiFOI"}, &out, &errOut, f.acquire); code != 1 {
		t.Errorf("run: exit = %d, want 1", code)
	}
	if !strings.Contains(errOut.String(), "yt-dlp not found in PATH") {
		t.Errorf("stderr = %q, want underlying error", errOut.String())
	}
}

func TestRunHelpExitsZero(t *testing.T) {
	f := &fakeAcquire{}
	var out, errOut bytes.Buffer
	if code := run([]string{"-h"}, &out, &errOut, f.acquire); code != 0 {
		t.Errorf("run -h: exit = %d, want 0", code)
	}
}
