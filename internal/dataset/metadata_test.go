package dataset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMetadataRoundTrip(t *testing.T) {
	want := Metadata{
		VideoID:        "h8lZCEpiFOI",
		URL:            "https://www.youtube.com/watch?v=h8lZCEpiFOI",
		Title:          "Example video",
		Duration:       123.5,
		SourceFilename: "video.mp4",
		DownloadedAt:   "2026-08-18T10:00:00Z",
		Resolution:     "1920x1080",
		Container:      "mp4",
		Tool:           "yt-dlp 2026.07.04",
	}
	path := filepath.Join(t.TempDir(), "metadata.json")
	if err := WriteMetadata(path, want); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}
	got, err := LoadMetadata(path)
	if err != nil {
		t.Fatalf("LoadMetadata: %v", err)
	}
	if got != want {
		t.Errorf("round trip mismatch:\n got %#v\nwant %#v", got, want)
	}
}

func TestMetadataOmitsEmptyOptionalFields(t *testing.T) {
	m := Metadata{
		VideoID:        "h8lZCEpiFOI",
		URL:            "https://www.youtube.com/watch?v=h8lZCEpiFOI",
		Title:          "",
		SourceFilename: "video.mp4",
		DownloadedAt:   "2026-08-18T10:00:00Z",
	}
	path := filepath.Join(t.TempDir(), "metadata.json")
	if err := WriteMetadata(path, m); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}
	got, err := LoadMetadata(path)
	if err != nil {
		t.Fatalf("LoadMetadata: %v", err)
	}
	if got.Duration != 0 || got.Resolution != "" || got.Container != "" || got.Tool != "" {
		t.Errorf("optional fields not omitted/zeroed: %#v", got)
	}
}

func TestLoadMetadataMissingFile(t *testing.T) {
	if _, err := LoadMetadata(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatal("LoadMetadata: expected error for missing file")
	}
}

func TestLoadMetadataInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "metadata.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	if _, err := LoadMetadata(path); err == nil {
		t.Fatal("LoadMetadata: expected error for invalid JSON")
	}
}
