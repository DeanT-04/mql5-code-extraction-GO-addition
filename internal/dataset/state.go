package dataset

import (
	"fmt"
	"os"
	"regexp"
)

// State classifies a dataset directory on disk.
type State int

const (
	// StateAbsent means the dataset directory does not exist yet.
	StateAbsent State = iota
	// StateIncomplete means the directory exists but is missing either the
	// metadata file or the completed video (e.g. an interrupted download).
	StateIncomplete
	// StateComplete means both metadata.json and the recorded video file are
	// present.
	StateComplete
)

// videoFileRe matches the fixed "video.<ext>" output template. yt-dlp's
// intermediate/partial files (e.g. "video.f137.mp4", "video.mp4.part") never
// match, so only a completed download counts.
var videoFileRe = regexp.MustCompile(`^video\.[A-Za-z0-9]+$`)

// IsVideoFile reports whether name is the completed downloaded video file.
func IsVideoFile(name string) bool {
	return videoFileRe.MatchString(name)
}

// Status reports the on-disk state of a dataset directory.
func Status(dir string) (State, error) {
	if _, err := os.Stat(MetadataPath(dir)); err != nil {
		if os.IsNotExist(err) {
			if _, derr := os.Stat(dir); os.IsNotExist(derr) {
				return StateAbsent, nil
			}
			return StateIncomplete, nil
		}
		return StateAbsent, fmt.Errorf("stat metadata: %w", err)
	}
	has, err := hasVideo(SourceDir(dir))
	if err != nil {
		return StateAbsent, err
	}
	if !has {
		return StateIncomplete, nil
	}
	return StateComplete, nil
}

// hasVideo reports whether the source directory holds the completed video file.
func hasVideo(sourceDir string) (bool, error) {
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		if IsVideoFile(e.Name()) {
			return true, nil
		}
	}
	return false, nil
}
