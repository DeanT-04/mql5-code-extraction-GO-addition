package preprocess

import (
	"image"
	"image/color"
	"testing"
)

// newImage returns a w x h image filled with the given colour.
func newImage(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// textStroke draws a horizontal "character" (a short dark run) at (x, y).
func textStroke(img *image.RGBA, x, y int) {
	for dx := 0; dx < 3; dx++ {
		img.Set(x+dx, y, color.RGBA{})
	}
}

// drawLine draws a row of text-like strokes from x0 to x1 (exclusive), every
// gap pixels, centred vertically at y.
func drawLine(img *image.RGBA, y, x0, x1, gap int) {
	for x := x0; x < x1; x += gap {
		textStroke(img, x, y)
	}
}

// makeScreenshot builds a synthetic screenshot:
//
//   - light background
//   - a full-height vertical divider rule at divX
//   - sparse sidebar text to the left of divX
//   - a block of code text lines in [codeX0, codeX1] x [codeY0, codeY1]
func makeScreenshot(w, h, divX, codeX0, codeX1, codeY0, codeY1 int) *image.RGBA {
	img := newImage(w, h, color.RGBA{R: 235, G: 235, B: 235, A: 255})

	// Divider rule (1px wide, full height).
	for y := 0; y < h; y++ {
		img.Set(divX, y, color.RGBA{})
	}

	// Sparse sidebar text, kept low-density so no single column is a rule.
	for y := 20; y < h; y += 20 {
		for x := 10; x < divX-10; x += 20 {
			textStroke(img, x, y)
		}
	}

	// Code block: one text line every 16 rows.
	for y := codeY0; y <= codeY1; y += 16 {
		drawLine(img, y, codeX0, codeX1, 4)
	}
	return img
}

func TestDetectFindsCodeRegion(t *testing.T) {
	img := makeScreenshot(400, 300, 100, 110, 300, 50, 250)
	regions := Detect(img)
	if len(regions) == 0 {
		t.Fatal("Detect: no region found")
	}
	r := regions[0]
	if r.MinX < 100 {
		t.Errorf("MinX = %d, want >= 100 (sidebar must be excluded)", r.MinX)
	}
	if r.MinX > 120 {
		t.Errorf("MinX = %d, want <= 120 (near the code left edge)", r.MinX)
	}
	if r.MaxX < 290 {
		t.Errorf("MaxX = %d, want >= 290 (code right edge)", r.MaxX)
	}
	if r.MinY > 55 || r.MaxY < 240 {
		t.Errorf("vertical extent %d..%d does not cover code lines %d..%d", r.MinY, r.MaxY, 50, 242)
	}
	if r.Score <= 0 {
		t.Errorf("Score = %v, want > 0", r.Score)
	}
}

func TestDetectDeterministic(t *testing.T) {
	img := makeScreenshot(400, 300, 100, 110, 300, 50, 250)
	a := Detect(img)
	b := Detect(img)
	if len(a) != len(b) {
		t.Fatalf("Detect non-deterministic: %d vs %d regions", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("Detect non-deterministic at %d: %+v vs %+v", i, a[i], b[i])
		}
	}
}

func TestDetectMultipleCandidates(t *testing.T) {
	// Two code blocks far apart vertically -> two candidate bands.
	img := newImage(400, 400, color.RGBA{R: 235, G: 235, B: 235, A: 255})
	for y := 0; y < 400; y++ {
		img.Set(100, y, color.RGBA{})
	}
	// Tall block (more lines) should win over the short one. The blocks are
	// separated by more than mergeGap so they form two candidates.
	for y := 40; y <= 240; y += 16 {
		drawLine(img, y, 110, 300, 4)
	}
	for y := 340; y <= 420; y += 16 {
		drawLine(img, y, 110, 300, 4)
	}

	regions := Detect(img)
	if len(regions) < 2 {
		t.Fatalf("Detect: got %d candidates, want >= 2", len(regions))
	}
	if regions[0].Score < regions[1].Score {
		t.Errorf("candidates not sorted: %v then %v", regions[0].Score, regions[1].Score)
	}
	// The taller (top) block must be selected as best.
	if regions[0].MinY > 60 || regions[0].MaxY < 230 {
		t.Errorf("best region %d..%d should be the taller top block", regions[0].MinY, regions[0].MaxY)
	}
}

func TestDetectNoText(t *testing.T) {
	img := newImage(200, 200, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	if got := Detect(img); got != nil {
		t.Errorf("Detect on uniform image = %v, want nil", got)
	}
}

func TestDetectTooSmall(t *testing.T) {
	img := newImage(10, 10, color.RGBA{R: 200, G: 200, B: 200, A: 255})
	if got := Detect(img); got != nil {
		t.Errorf("Detect on tiny image = %v, want nil", got)
	}
}

func TestDetectDarkTheme(t *testing.T) {
	// Dark background with light text: the minority class is the light text,
	// so foreground() must still mark it as ink.
	img := newImage(400, 300, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	light := color.RGBA{R: 220, G: 220, B: 220, A: 255}
	for y := 0; y < 300; y++ {
		img.Set(100, y, light) // divider
	}
	for y := 50; y <= 250; y += 16 {
		for x := 110; x < 300; x += 6 {
			for dx := 0; dx < 3; dx++ {
				img.Set(x+dx, y, light)
			}
		}
	}
	regions := Detect(img)
	if len(regions) == 0 {
		t.Fatal("Detect on dark theme: no region found")
	}
	if regions[0].MinX < 100 {
		t.Errorf("MinX = %d, want >= 100 (divider excluded)", regions[0].MinX)
	}
}

func TestCropClampsPadding(t *testing.T) {
	img := newImage(100, 100, color.RGBA{R: 200, G: 200, B: 200, A: 255})
	r := Region{MinX: 40, MinY: 40, MaxX: 60, MaxY: 60}
	cropped := Crop(img, r, 1000) // padding far exceeds bounds
	b := cropped.Bounds()
	if b.Dx() != 100 || b.Dy() != 100 {
		t.Errorf("Crop with huge padding = %dx%d, want clamped to 100x100", b.Dx(), b.Dy())
	}
}

func TestCropRegionOutsideBounds(t *testing.T) {
	img := newImage(100, 100, color.RGBA{R: 200, G: 200, B: 200, A: 255})
	r := Region{MinX: 200, MinY: 200, MaxX: 300, MaxY: 300}
	cropped := Crop(img, r, 0)
	if cropped == nil {
		t.Fatal("Crop outside bounds returned nil")
	}
	// Degenerate after clamping: the whole image is returned.
	if b := cropped.Bounds(); b.Dx() != 100 {
		t.Errorf("Crop outside bounds = %dx%d, want original 100x100", b.Dx(), b.Dy())
	}
}

func TestScaleFactors(t *testing.T) {
	img := newImage(4, 3, color.RGBA{R: 9, G: 9, B: 9, A: 255})
	for _, tc := range []struct {
		factor, w, h int
	}{
		{1, 4, 3},
		{2, 8, 6},
		{3, 12, 9},
		{4, 16, 12},
	} {
		got := Scale(img, tc.factor)
		if b := got.Bounds(); b.Dx() != tc.w || b.Dy() != tc.h {
			t.Errorf("Scale(%d) = %dx%d, want %dx%d", tc.factor, b.Dx(), b.Dy(), tc.w, tc.h)
		}
	}
}

func TestScaleZeroAndNegativeAreNoop(t *testing.T) {
	img := newImage(4, 3, color.RGBA{R: 9, G: 9, B: 9, A: 255})
	if got := Scale(img, 0); got != img {
		t.Error("Scale(0) should return the input unchanged")
	}
	if got := Scale(img, -1); got != img {
		t.Error("Scale(-1) should return the input unchanged")
	}
}

func TestEnhanceModesProduceValidImages(t *testing.T) {
	img := newImage(40, 30, color.RGBA{R: 180, G: 180, B: 180, A: 255})
	img.Set(10, 10, color.RGBA{})
	for _, mode := range []Mode{ModeGrayscale, ModeContrast, ModeSharpen, ModeThreshold, ModeNone} {
		got := Enhance(img, mode)
		if got == nil {
			t.Fatalf("Enhance(%s) returned nil", mode)
		}
		if b := got.Bounds(); b.Dx() != 40 || b.Dy() != 30 {
			t.Errorf("Enhance(%s) = %dx%d, want 40x30", mode, b.Dx(), b.Dy())
		}
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	img := newImage(16, 12, color.RGBA{R: 50, G: 60, B: 70, A: 255})
	img.Set(4, 4, color.RGBA{})
	data, err := EncodePNG(img)
	if err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	got, err := Decode(data)
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if b := got.Bounds(); b.Dx() != 16 || b.Dy() != 12 {
		t.Errorf("round trip = %dx%d, want 16x12", b.Dx(), b.Dy())
	}
}

func TestDecodeInvalid(t *testing.T) {
	if _, err := Decode([]byte("not an image")); err == nil {
		t.Error("Decode of garbage should fail")
	}
}

func TestProcessDetectsAndPrepares(t *testing.T) {
	img := makeScreenshot(400, 300, 100, 110, 300, 50, 250)
	out, meta, err := Process(img, DefaultConfig())
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if meta.Fallback {
		t.Fatalf("Process fell back unexpectedly: %s", meta.Reason)
	}
	if !meta.Detected {
		t.Fatal("Process: expected Detected=true")
	}
	if out == nil {
		t.Fatal("Process returned nil image")
	}
	if meta.Scale != DefaultScale {
		t.Errorf("meta.Scale = %d, want %d", meta.Scale, DefaultScale)
	}
	if b := out.Bounds(); b.Dx() == 0 || b.Dy() == 0 {
		t.Errorf("Process output has zero dimension: %+v", out.Bounds())
	}
}

func TestProcessFallbackOnNoRegion(t *testing.T) {
	img := newImage(200, 200, color.RGBA{R: 128, G: 128, B: 128, A: 255})
	out, meta, err := Process(img, DefaultConfig())
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if out != nil {
		t.Error("Process should return nil image on fallback")
	}
	if !meta.Fallback {
		t.Error("Process should set Fallback on a uniform image")
	}
	if meta.Reason == "" {
		t.Error("Process fallback should carry a reason")
	}
}

func TestProcessCroppingDisabled(t *testing.T) {
	img := newImage(40, 30, color.RGBA{R: 200, G: 200, B: 200, A: 255})
	cfg := DefaultConfig()
	cfg.Enabled = false
	out, meta, err := Process(img, cfg)
	if err != nil {
		t.Fatalf("Process: %v", err)
	}
	if meta.Fallback || meta.Detected {
		t.Errorf("disabled crop should not detect or fall back: %+v", meta)
	}
	if out == nil {
		t.Fatal("Process returned nil image when cropping disabled")
	}
}

func TestConfigNormalization(t *testing.T) {
	tests := []struct {
		in                 Config
		wantScale, wantPad int
		wantEnh            Mode
	}{
		{Config{Enabled: true, Scale: 99, Padding: -5, Enhance: "bogus"}, 4, 0, ModeNone},
		{Config{Enabled: true, Scale: 0, Padding: 10, Enhance: ModeThreshold}, 1, 10, ModeThreshold},
		{Config{Enabled: true, Scale: 2, Padding: 16}, 2, 16, ModeNone},
	}
	for _, tc := range tests {
		got := tc.in.normalized()
		if got.Scale != tc.wantScale || got.Padding != tc.wantPad || got.Enhance != tc.wantEnh {
			t.Errorf("normalized(%+v) = scale=%d pad=%d enhance=%s, want %d/%d/%s",
				tc.in, got.Scale, got.Padding, got.Enhance, tc.wantScale, tc.wantPad, tc.wantEnh)
		}
	}
}

func TestConfigNoop(t *testing.T) {
	if !(Config{Enabled: false, Scale: 1, Enhance: ModeNone}).Noop() {
		t.Error("disabled + no scale + no enhance should be a no-op")
	}
	if (Config{Enabled: false, Scale: 2, Enhance: ModeNone}).Noop() {
		t.Error("disabled but scaled should not be a no-op")
	}
	if (DefaultConfig()).Noop() {
		t.Error("DefaultConfig should not be a no-op")
	}
}

func TestRegionMethods(t *testing.T) {
	r := Region{MinX: 10, MinY: 20, MaxX: 29, MaxY: 24}
	if r.Width() != 20 || r.Height() != 5 {
		t.Errorf("Region dims = %dx%d, want 20x5", r.Width(), r.Height())
	}
	if !r.Valid() {
		t.Error("valid region reported invalid")
	}
	if (Region{MinX: 5, MinY: 5, MaxX: 4, MaxY: 10}).Valid() {
		t.Error("degenerate region reported valid")
	}
	if (Region{MinX: -1, MinY: 0, MaxX: 5, MaxY: 5}).Valid() {
		t.Error("negative region reported valid")
	}
}
