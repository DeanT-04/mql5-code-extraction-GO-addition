package dataset

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatusAbsent(t *testing.T) {
	st, err := Status(filepath.Join(t.TempDir(), "nope"))
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st != StateAbsent {
		t.Errorf("Status = %v, want StateAbsent", st)
	}
}

func TestStatusIncompleteNoMetadata(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "video.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	st, err := Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st != StateIncomplete {
		t.Errorf("Status = %v, want StateIncomplete", st)
	}
}

func TestStatusIncompleteNoVideo(t *testing.T) {
	dir := t.TempDir()
	if err := WriteMetadata(MetadataPath(dir), Metadata{VideoID: "h8lZCEpiFOI"}); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}
	st, err := Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st != StateIncomplete {
		t.Errorf("Status = %v, want StateIncomplete", st)
	}
}

func TestStatusIncompleteOnlyTempVideo(t *testing.T) {
	dir := t.TempDir()
	if err := WriteMetadata(MetadataPath(dir), Metadata{VideoID: "h8lZCEpiFOI"}); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}
	src := SourceDir(dir)
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// A leftover partial/intermediate file must not count as "complete".
	if err := os.WriteFile(filepath.Join(src, "video.mp4.part"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	st, err := Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st != StateIncomplete {
		t.Errorf("Status = %v, want StateIncomplete", st)
	}
}

func TestStatusComplete(t *testing.T) {
	dir := t.TempDir()
	src := SourceDir(dir)
	if err := os.MkdirAll(src, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := WriteMetadata(MetadataPath(dir), Metadata{VideoID: "h8lZCEpiFOI", SourceFilename: "video.mp4"}); err != nil {
		t.Fatalf("WriteMetadata: %v", err)
	}
	if err := os.WriteFile(filepath.Join(src, "video.mp4"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	st, err := Status(dir)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st != StateComplete {
		t.Errorf("Status = %v, want StateComplete", st)
	}
}
