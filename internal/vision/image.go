package vision

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // register the JPEG decoder for image.DecodeConfig
	_ "image/png"  // register the PNG decoder for image.DecodeConfig
	"io"
	"os"
)

// Image is a validated, in-memory screenshot ready to send to the model.
// The original bytes are preserved verbatim: no resizing, re-encoding, or
// quality reduction is performed.
type Image struct {
	// Data is the original file content, untouched.
	Data []byte
	// Format is the short format name ("png" or "jpeg").
	Format string
	// MIMEType is the value sent to the API ("image/png" or "image/jpeg").
	MIMEType string
	// Width and Height are the original pixel dimensions, parsed from the
	// header only (the full image is never decoded into memory).
	Width  int
	Height int
}

// Read loads path, validates that it is a supported image, and returns the
// bytes together with their format and dimensions. It rejects files larger
// than maxBytes (0 falls back to the default cap) and any format other than
// PNG or JPEG, so an unusable input fails before a request is ever made.
func Read(path string, maxBytes int64) (Image, error) {
	if maxBytes <= 0 {
		maxBytes = defaultMaxImageByte
	}

	// The path is supplied by the user on the command line: reading exactly
	// that file is the intended behaviour, not an injection.
	f, err := os.Open(path) // #nosec G304 -- user-specified image path by design
	if err != nil {
		return Image{}, fmt.Errorf("vision: open image: %w", err)
	}
	defer func() { _ = f.Close() }()

	// Read at most maxBytes+1 so an oversized file is detected without ever
	// reading the whole thing into memory.
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return Image{}, fmt.Errorf("vision: read image: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return Image{}, fmt.Errorf("vision: image is %d bytes, over the %d byte limit", len(data), maxBytes)
	}
	if len(data) == 0 {
		return Image{}, fmt.Errorf("vision: image is empty: %w", ErrUnsupportedImage)
	}

	// DecodeConfig reads only the header: it yields dimensions and the format
	// while confirming the bytes are a decodable image.
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return Image{}, fmt.Errorf("vision: unreadable image (%w): %w", err, ErrUnsupportedImage)
	}

	mime, ok := mimeByFormat[format]
	if !ok {
		return Image{}, fmt.Errorf("vision: unsupported image format %q (want PNG or JPEG): %w", format, ErrUnsupportedImage)
	}

	return Image{
		Data:     data,
		Format:   format,
		MIMEType: mime,
		Width:    cfg.Width,
		Height:   cfg.Height,
	}, nil
}

// mimeByFormat maps image.DecodeConfig format names to API MIME types. Only
// the formats that vision servers reliably accept are listed; anything else is
// rejected by Read.
var mimeByFormat = map[string]string{
	"png":  "image/png",
	"jpeg": "image/jpeg",
}
