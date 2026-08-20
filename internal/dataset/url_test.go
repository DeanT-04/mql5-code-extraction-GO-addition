package dataset

import (
	"errors"
	"testing"
)

func TestVideoID(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{"www watch", "https://www.youtube.com/watch?v=h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"bare watch", "https://youtube.com/watch?v=h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"mobile watch", "https://m.youtube.com/watch?v=h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"youtu.be", "https://youtu.be/h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"youtu.be with tracking param", "https://youtu.be/h8lZCEpiFOI?si=X_NiJF9xItGhGteX", "h8lZCEpiFOI"},
		{"watch with extra query", "https://www.youtube.com/watch?v=h8lZCEpiFOI&t=42s", "h8lZCEpiFOI"},
		{"watch with fragment", "https://www.youtube.com/watch?v=h8lZCEpiFOI#frag", "h8lZCEpiFOI"},
		{"http scheme", "http://youtu.be/h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"uppercase host", "HTTPS://WWW.YOUTUBE.COM/watch?v=h8lZCEpiFOI", "h8lZCEpiFOI"},
		{"surrounding whitespace", "  https://youtu.be/h8lZCEpiFOI  ", "h8lZCEpiFOI"},
		{"dash and underscore id", "https://youtu.be/dQw4w9WgXcQ", "dQw4w9WgXcQ"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := VideoID(tt.url)
			if err != nil {
				t.Fatalf("VideoID(%q): %v", tt.url, err)
			}
			if got != tt.want {
				t.Errorf("VideoID(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestVideoIDUnsupported(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{"empty", ""},
		{"not a url", "not a url"},
		{"no scheme", "www.youtube.com/watch?v=h8lZCEpiFOI"},
		{"wrong host", "https://example.com/watch?v=h8lZCEpiFOI"},
		{"ftp scheme", "ftp://youtu.be/h8lZCEpiFOI"},
		{"too short", "https://www.youtube.com/watch?v=short"},
		{"too long", "https://www.youtube.com/watch?v=this_is_too_long_123"},
		{"invalid chars", "https://www.youtube.com/watch?v=h8lZCEpiFO!"},
		{"missing v", "https://www.youtube.com/watch"},
		{"playlist path", "https://www.youtube.com/playlist?list=PL1234567890abcdefghijkl"},
		{"embed path unsupported", "https://www.youtube.com/embed/h8lZCEpiFOI"},
		{"youtu.be empty id", "https://youtu.be/"},
		{"youtu.be extra segment", "https://youtu.be/h8lZCEpiFOI/extra"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := VideoID(tt.url); !errors.Is(err, ErrUnsupportedURL) {
				t.Errorf("VideoID(%q) error = %v, want ErrUnsupportedURL", tt.url, err)
			}
		})
	}
}

func TestCanonicalURL(t *testing.T) {
	if got := CanonicalURL("h8lZCEpiFOI"); got != "https://www.youtube.com/watch?v=h8lZCEpiFOI" {
		t.Errorf("CanonicalURL = %q", got)
	}
}
