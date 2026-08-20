// Package dataset provides pure, dependency-free helpers for building a local
// video dataset: validating YouTube URLs, deriving a deterministic dataset
// directory from the video ID, and reading/writing reproducibility metadata.
//
// It deliberately knows nothing about yt-dlp or ffmpeg: video acquisition is an
// external operation performed by the cmd/dataset command, which treats this
// package as plain data plumbing.
package dataset

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// ErrUnsupportedURL reports that an input is not a recognised public YouTube
// video URL.
var ErrUnsupportedURL = errors.New("unsupported YouTube URL")

// videoIDRe matches the canonical 11-character YouTube video ID alphabet.
var videoIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)

// VideoID extracts the 11-character video ID from a supported YouTube URL.
//
// Supported forms (host case-insensitive, http or https):
//
//	https://www.youtube.com/watch?v=<id>
//	https://youtube.com/watch?v=<id>
//	https://m.youtube.com/watch?v=<id>
//	https://youtu.be/<id>
//
// Extra query parameters and URL fragments are ignored.
func VideoID(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" {
		return "", ErrUnsupportedURL
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", ErrUnsupportedURL
	}
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be":
		return youtuBeID(u.Path)
	case "youtube.com", "www.youtube.com", "m.youtube.com":
		return youtubeWatchID(u)
	default:
		return "", ErrUnsupportedURL
	}
}

// CanonicalURL returns the stable, tracking-free URL for a video ID. It is used
// as the dataset identity so transient parameters (e.g. a shared-link `si=`
// token) never leak into metadata.
func CanonicalURL(id string) string {
	return "https://www.youtube.com/watch?v=" + id
}

func youtubeWatchID(u *url.URL) (string, error) {
	if u.Path != "/watch" && u.Path != "/watch/" {
		return "", ErrUnsupportedURL
	}
	v := u.Query().Get("v")
	if !videoIDRe.MatchString(v) {
		return "", ErrUnsupportedURL
	}
	return v, nil
}

func youtuBeID(p string) (string, error) {
	p = strings.Trim(p, "/")
	if p == "" || strings.Contains(p, "/") {
		return "", ErrUnsupportedURL
	}
	if !videoIDRe.MatchString(p) {
		return "", ErrUnsupportedURL
	}
	return p, nil
}
