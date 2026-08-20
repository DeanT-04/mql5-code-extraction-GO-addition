package dataset

import (
	"path/filepath"
	"testing"
)

func TestDir(t *testing.T) {
	if got, want := Dir("datasets/youtube", "h8lZCEpiFOI"), filepath.Join("datasets/youtube", "h8lZCEpiFOI"); got != want {
		t.Errorf("Dir = %q, want %q", got, want)
	}
}

func TestSourceDir(t *testing.T) {
	if got, want := SourceDir(filepath.Join("datasets/youtube", "h8lZCEpiFOI")), filepath.Join("datasets/youtube", "h8lZCEpiFOI", "source"); got != want {
		t.Errorf("SourceDir = %q, want %q", got, want)
	}
}

func TestMetadataPath(t *testing.T) {
	if got, want := MetadataPath(filepath.Join("datasets/youtube", "h8lZCEpiFOI")), filepath.Join("datasets/youtube", "h8lZCEpiFOI", "metadata.json"); got != want {
		t.Errorf("MetadataPath = %q, want %q", got, want)
	}
}

func TestIsVideoFile(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"video.mp4", true},
		{"video.webm", true},
		{"video.mkv", true},
		{"video.f137.mp4", false}, // yt-dlp merge intermediate
		{"video.mp4.part", false}, // partial download
		{"video.mp4.ytdl", false}, // partial download
		{"metadata.json", false},
		{"video", false},
	}
	for _, tt := range tests {
		if got := IsVideoFile(tt.name); got != tt.want {
			t.Errorf("IsVideoFile(%q) = %v, want %v", tt.name, got, tt.want)
		}
	}
}
