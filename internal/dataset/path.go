package dataset

import "path/filepath"

// Dir returns the deterministic dataset directory for a video ID. The ID is
// validated by VideoID before use, so it is a single safe path component (no
// separators, no traversal).
func Dir(root, id string) string {
	return filepath.Join(root, id)
}

// SourceDir returns the subdirectory that holds the downloaded video file.
func SourceDir(dir string) string {
	return filepath.Join(dir, "source")
}

// MetadataPath returns the metadata.json path within a dataset directory.
func MetadataPath(dir string) string {
	return filepath.Join(dir, "metadata.json")
}
