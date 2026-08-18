// Package vision provides a small, stdlib-only bridge between an image
// (typically a screenshot of MQL5 source code) and a local vision-language
// model served over HTTP (llama-server + a multimodal model such as
// MiniCPM-V 4.6).
//
// The model is treated purely as a transcription engine: it turns an image
// into MQL5 source text. All metadata extraction is left to the deterministic
// parser in internal/extract, which this package deliberately does not import.
package vision

import (
	"context"
	"errors"
	"os"
	"strconv"
	"time"
)

// Defaults for Config when no environment or flag overrides are present.
const (
	DefaultBaseURL      = "http://127.0.0.1:8080"
	DefaultModel        = "MiniCPM-V-4.6"
	DefaultTimeout      = 5 * time.Minute
	defaultMaxImageByte = 20 << 20 // 20 MiB
)

// Config holds every runtime setting for the vision client. Deployment
// settings come from the environment (or CLI flags), not from source-code
// constants, so the model server stays externally replaceable.
type Config struct {
	// BaseURL is the llama-server base URL (no trailing path). The client
	// appends the OpenAI-compatible /v1/chat/completions endpoint.
	BaseURL string
	// Model is the model name sent in the API request. llama-server serves a
	// single loaded model and ignores this field (it is informational, and is
	// echoed back in the response), so it need not match the GGUF filename.
	Model string
	// Timeout bounds the whole HTTP round trip. A zero value disables the
	// client-side deadline (the caller's context still applies).
	Timeout time.Duration
	// MaxImageBytes rejects images larger than this before sending them.
	// A zero value falls back to the default cap.
	MaxImageBytes int64
}

// DefaultConfig returns the built-in defaults.
func DefaultConfig() Config {
	return Config{
		BaseURL:       DefaultBaseURL,
		Model:         DefaultModel,
		Timeout:       DefaultTimeout,
		MaxImageBytes: defaultMaxImageByte,
	}
}

// ConfigFromEnv returns DefaultConfig overlaid with any VISION_* environment
// variables that are set. Unknown or malformed values are ignored in favour of
// the defaults, so a single misconfigured variable does not break the tool.
//
// Supported variables:
//
//	VISION_BASE_URL        llama-server base URL
//	VISION_MODEL           model name to request
//	VISION_TIMEOUT         request timeout (Go duration, e.g. "5m", "30s")
//	VISION_MAX_IMAGE_BYTES maximum image size in bytes
func ConfigFromEnv() Config {
	cfg := DefaultConfig()
	if v, ok := os.LookupEnv("VISION_BASE_URL"); ok && v != "" {
		cfg.BaseURL = v
	}
	if v, ok := os.LookupEnv("VISION_MODEL"); ok && v != "" {
		cfg.Model = v
	}
	if v, ok := os.LookupEnv("VISION_TIMEOUT"); ok && v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			cfg.Timeout = d
		}
	}
	if v, ok := os.LookupEnv("VISION_MAX_IMAGE_BYTES"); ok && v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil && n > 0 {
			cfg.MaxImageBytes = n
		}
	}
	return cfg
}

// Transcriber is the seam between the application and the model server. It is
// the only thing the CLI needs in order to transcribe an image, which makes
// the real HTTP client replaceable by a mock in tests — no running model is
// ever required to unit-test the CLI.
type Transcriber interface {
	// Transcribe sends image (of the given mimeType, e.g. "image/png") to the
	// model server and returns the raw transcription text.
	Transcribe(ctx context.Context, image []byte, mimeType string) (string, error)
}

// Result is the full outcome of a transcription, preserved so that nothing is
// discarded for the sake of a clean-looking parse.
type Result struct {
	// Raw is the complete, unmodified model response. It is kept for
	// debugging and audit even after Text has been derived from it.
	Raw string
	// Text is the cleaned transcription — the MQL5 source text ready to hand
	// to internal/extract.
	Text string
	// Unclear reports whether any [UNCLEAR] marker remains in Text, meaning
	// the model could not read part of the image.
	Unclear bool
	// Warnings are non-fatal notes (for example, that wrapper text was
	// stripped from the response).
	Warnings []string
}

// Sentinel errors let callers and tests distinguish failure classes with
// errors.Is without depending on message text.
var (
	// ErrEmptyResponse indicates the model returned no usable text.
	ErrEmptyResponse = errors.New("vision: empty model response")
	// ErrMalformedResponse indicates the server replied with JSON that did not
	// have the expected shape.
	ErrMalformedResponse = errors.New("vision: malformed server response")
	// ErrUnsupportedImage indicates the input is not a supported image type.
	ErrUnsupportedImage = errors.New("vision: unsupported image type")
)
