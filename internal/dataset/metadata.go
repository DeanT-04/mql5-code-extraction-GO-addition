package dataset

import (
	"encoding/json"
	"fmt"
	"os"
)

// Metadata records everything needed to answer "where did this video come
// from, which video is it, when was it downloaded, and what did we receive".
type Metadata struct {
	VideoID        string  `json:"video_id"`
	URL            string  `json:"url"`
	Title          string  `json:"title"`
	Duration       float64 `json:"duration_seconds,omitempty"`
	SourceFilename string  `json:"source_filename"`
	DownloadedAt   string  `json:"downloaded_at"`
	Resolution     string  `json:"resolution,omitempty"`
	Container      string  `json:"container,omitempty"`
	Tool           string  `json:"tool,omitempty"`
}

// WriteMetadata writes m to path as indented JSON followed by a newline.
func WriteMetadata(path string, m Metadata) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("encode metadata: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write metadata: %w", err)
	}
	return nil
}

// LoadMetadata reads and decodes a metadata.json file.
func LoadMetadata(path string) (Metadata, error) {
	// #nosec G304 -- path is always a dataset metadata.json under a
	// user-chosen root, built from a validated video ID (no traversal).
	data, err := os.ReadFile(path)
	if err != nil {
		return Metadata{}, err
	}
	var m Metadata
	if err := json.Unmarshal(data, &m); err != nil {
		return Metadata{}, fmt.Errorf("parse metadata: %w", err)
	}
	return m, nil
}
