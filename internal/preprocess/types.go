// Package preprocess automatically locates the MQL5 source-code region of a
// screenshot, crops it, optionally enhances it, and upscales it before it is
// handed to a vision model.
//
// The package is deliberately self-contained and uses only the Go standard
// library: it decodes an image into pixels, runs cheap, deterministic
// computer-vision heuristics over them, and produces a prepared image. It
// knows nothing about the vision model or the MQL5 parser — it is the
// "prepare the image" stage that sits between the two.
//
// Detection is scoring-based rather than a single hard-coded rule: several
// candidate source regions are generated and ranked, and the highest-scoring
// one is cropped. If nothing credible is found the caller is told to fall
// back to the original image, so preprocessing is an optimisation, never a
// new single point of failure.
package preprocess

import "image"

// Mode selects an optional pixel-enhancement applied after cropping. All modes
// are lossless to the eye and preserve thin strokes such as '#', ';', '/', '_',
// '<', '>' and '"'; they exist so a small number of variants can be compared
// during evaluation. ModeNone is the default.
type Mode string

const (
	// ModeNone applies no enhancement (the crop is used as-is).
	ModeNone Mode = "none"
	// ModeGrayscale discards colour, keeping only luminance.
	ModeGrayscale Mode = "gray"
	// ModeContrast stretches the luminance range (auto-contrast).
	ModeContrast Mode = "contrast"
	// ModeSharpen applies a mild unsharp mask to crisp text edges.
	ModeSharpen Mode = "sharpen"
	// ModeThreshold binarises to black text on white (Otsu).
	ModeThreshold Mode = "threshold"
)

// DefaultScale is the upscale factor applied by default. It is deliberately
// modest: enlarging the crop (not the whole screenshot) is what recovers the
// effective OCR resolution of small code text.
const DefaultScale = 2

// DefaultPadding is the number of pixels kept around the detected region so
// the first and last visible source lines are never clipped.
const DefaultPadding = 16

// MaxScale bounds the upscale factor so a single request cannot explode into a
// huge image (4x on a large crop is already very large).
const MaxScale = 4

// Config controls the preprocessing stage. The zero value is not useful; use
// DefaultConfig and override fields.
type Config struct {
	// Enabled runs automatic source-region detection and cropping. When false
	// the image is used whole (any Scale/Enhance still apply).
	Enabled bool
	// Padding is the number of pixels of margin kept around the detected
	// region, before scaling. It is clamped to image bounds when cropping.
	Padding int
	// Scale is the integer upscale factor (1 = none, up to MaxScale).
	Scale int
	// Enhance is the optional pixel-enhancement mode (ModeNone by default).
	Enhance Mode
}

// DefaultConfig returns the built-in defaults: detect + crop, 16px padding,
// 2x upscale, no enhancement.
func DefaultConfig() Config {
	return Config{Enabled: true, Padding: DefaultPadding, Scale: DefaultScale, Enhance: ModeNone}
}

// Noop reports whether the configuration changes nothing at all, in which case
// the caller can skip decoding and send the original bytes untouched.
func (c Config) Noop() bool {
	c = c.normalized()
	return !c.Enabled && c.Scale == 1 && c.Enhance == ModeNone
}

// normalized clamps Scale and Padding to sane bounds and resolves an empty or
// unknown Enhance mode to ModeNone, so malformed caller input degrades to the
// defaults instead of panicking or misbehaving.
func (c Config) normalized() Config {
	if c.Scale < 1 {
		c.Scale = 1
	}
	if c.Scale > MaxScale {
		c.Scale = MaxScale
	}
	if c.Padding < 0 {
		c.Padding = 0
	}
	switch c.Enhance {
	case ModeGrayscale, ModeContrast, ModeSharpen, ModeThreshold:
		// valid
	default:
		c.Enhance = ModeNone
	}
	return c
}

// Region is an inclusive, axis-aligned rectangle in original-image pixel
// coordinates. A candidate with Score is produced by Detect.
type Region struct {
	MinX, MinY, MaxX, MaxY int
	// Score is the detection score; higher is "more source-code-like".
	Score float64
}

// Width returns the region width in pixels (0 if invalid).
func (r Region) Width() int {
	if r.MaxX < r.MinX {
		return 0
	}
	return r.MaxX - r.MinX + 1
}

// Height returns the region height in pixels (0 if invalid).
func (r Region) Height() int {
	if r.MaxY < r.MinY {
		return 0
	}
	return r.MaxY - r.MinY + 1
}

// Valid reports whether the region is a non-degenerate rectangle.
func (r Region) Valid() bool {
	return r.MinX >= 0 && r.MinY >= 0 && r.MaxX >= r.MinX && r.MaxY >= r.MinY
}

// Meta describes what the preprocessing stage did, so callers can log the
// crop, and evaluators can record measurable observations.
type Meta struct {
	// Detected is true when a source region was found and cropped.
	Detected bool
	// Region is the chosen crop in original-image coordinates (zero if none).
	Region Region
	// Candidates is the number of candidate regions that were generated.
	Candidates int
	// Scale, Padding and Enhance echo the configuration actually applied.
	Scale   int
	Padding int
	Enhance Mode
	// Width and Height are the output image dimensions in pixels.
	Width, Height int
	// Fallback is true when detection failed and the caller should keep the
	// original image instead of a processed one.
	Fallback bool
	// Reason explains a fallback (empty otherwise).
	Reason string
}

// dims returns the pixel dimensions of img.
func dims(img image.Image) (int, int) {
	b := img.Bounds()
	return b.Dx(), b.Dy()
}
