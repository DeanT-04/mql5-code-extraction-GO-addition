package preprocess

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg" // register the JPEG decoder
	"image/png"
	_ "image/png" // register the PNG decoder
)

// Decode reads an encoded PNG or JPEG into an image.Image. It is used to turn
// the original (validated) bytes into pixels for preprocessing.
func Decode(data []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("preprocess: decode image: %w", err)
	}
	return img, nil
}

// EncodePNG encodes img as a lossless PNG, which preserves the thin strokes
// ('#', ';', '/', '_', ...) that matter for this project better than a lossy
// format would.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("preprocess: encode png: %w", err)
	}
	return buf.Bytes(), nil
}

// Crop returns the sub-image of img covering region expanded by pad pixels on
// every side, clamped to the image bounds. When the region already covers the
// whole image the original is returned unchanged.
func Crop(img image.Image, r Region, pad int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if pad < 0 {
		pad = 0
	}

	x0 := r.MinX - pad
	if x0 < 0 {
		x0 = 0
	}
	y0 := r.MinY - pad
	if y0 < 0 {
		y0 = 0
	}
	x1 := r.MaxX + pad
	if x1 >= w {
		x1 = w - 1
	}
	y1 := r.MaxY + pad
	if y1 >= h {
		y1 = h - 1
	}
	if x1 < x0 || y1 < y0 {
		// Degenerate after clamping (region entirely outside bounds).
		return img
	}

	rect := image.Rect(0, 0, x1-x0+1, y1-y0+1)
	dst := image.NewRGBA(rect)
	draw.Draw(dst, rect, img, image.Pt(b.Min.X+x0, b.Min.Y+y0), draw.Src)
	return dst
}

// Scale upscales img by the integer factor using nearest-neighbour sampling,
// which keeps code strokes crisp (bilinear would blur the exact characters the
// model must read). A factor of 1 returns the image unchanged.
func Scale(img image.Image, factor int) image.Image {
	if factor <= 1 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return img
	}

	dst := image.NewRGBA(image.Rect(0, 0, w*factor, h*factor))
	for y := 0; y < h*factor; y++ {
		sy := y / factor
		for x := 0; x < w*factor; x++ {
			sx := x / factor
			dst.Set(x, y, img.At(b.Min.X+sx, b.Min.Y+sy))
		}
	}
	return dst
}

// Enhance applies the given pixel-enhancement mode to img and returns the
// result. ModeNone returns img unchanged. All modes convert to a new RGBA
// image and never mutate the input.
func Enhance(img image.Image, mode Mode) image.Image {
	switch mode {
	case ModeGrayscale:
		return toGray(img)
	case ModeContrast:
		return autoContrast(img)
	case ModeSharpen:
		return unsharp(img)
	case ModeThreshold:
		return binarize(img)
	default:
		return img
	}
}

// toGray converts img to an 8-bit grayscale RGBA image.
func toGray(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewGray(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

// autoContrast stretches each channel's [1st, 99th] percentile range to the
// full [0, 255] range, making faint text stand out without hard clipping.
func autoContrast(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	lo, hi := percentileRange(img, b, 0.01, 0.99)
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, stretch(img.At(b.Min.X+x, b.Min.Y+y), lo, hi))
		}
	}
	return dst
}

// percentileRange returns the low/high luma values at the given cumulative
// fractions, used as the stretch bounds for auto-contrast.
func percentileRange(img image.Image, b image.Rectangle, loFrac, hiFrac float64) (uint8, uint8) {
	var hist [256]int
	total := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			hist[luma(img.At(x, y))]++
			total++
		}
	}
	if total == 0 {
		return 0, 255
	}
	loT, hiT := int(loFrac*float64(total)), int(hiFrac*float64(total))
	var acc, lo, hi int
	hi = 255
	for i := 0; i < 256; i++ {
		acc += hist[i]
		if acc >= loT && lo == 0 && acc > 0 {
			lo = i
		}
		if acc >= hiT {
			hi = i
			break
		}
	}
	if hi <= lo {
		hi = lo + 1
	}
	return uint8(lo), uint8(hi)
}

// stretch maps a colour through the [lo, hi] luma range onto [0, 255].
func stretch(c color.Color, lo, hi uint8) color.RGBA {
	r, g, b, a := c.RGBA()
	scale := func(v uint32) uint8 {
		x := int(v >> 8)
		if x < int(lo) {
			x = int(lo)
		}
		if x > int(hi) {
			x = int(hi)
		}
		return clampU8((x - int(lo)) * 255 / int(hi-lo))
	}
	return color.RGBA{R: scale(r), G: scale(g), B: scale(b), A: clampU8(int(a >> 8))}
}

// unsharp applies a mild 3x3 unsharp mask (amount 0.6) to crisp text edges.
func unsharp(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 3 || h < 3 {
		return img
	}
	// 3x3 box blur of each channel, then orig + amount*(orig - blur).
	amount := 0.6
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			orig := img.At(b.Min.X+x, b.Min.Y+y)
			blur := boxBlur(img, b, x, y)
			dst.Set(x, y, mix(orig, blur, amount))
		}
	}
	return dst
}

// boxBlur returns the 3x3 neighbourhood average colour at (x, y).
func boxBlur(img image.Image, b image.Rectangle, x, y int) color.RGBA {
	var r, g, bb, a, n uint32
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			xx, yy := b.Min.X+x+dx, b.Min.Y+y+dy
			if xx < b.Min.X || xx >= b.Max.X || yy < b.Min.Y || yy >= b.Max.Y {
				continue
			}
			cr, cg, cb, ca := img.At(xx, yy).RGBA()
			r += cr
			g += cg
			bb += cb
			a += ca
			n++
		}
	}
	if n == 0 {
		return color.RGBA{}
	}
	return color.RGBA{
		R: clampU8(int(r / n >> 8)),
		G: clampU8(int(g / n >> 8)),
		B: clampU8(int(bb / n >> 8)),
		A: clampU8(int(a / n >> 8)),
	}
}

// mix returns orig + amount*(orig - blur), clamped per channel.
func mix(orig, blur color.Color, amount float64) color.RGBA {
	o := toRGBA(orig)
	bl := toRGBA(blur)
	combine := func(a, b uint8) uint8 {
		v := float64(a) + amount*(float64(a)-float64(b))
		if v < 0 {
			v = 0
		}
		if v > 255 {
			v = 255
		}
		return uint8(v)
	}
	return color.RGBA{R: combine(o.R, bl.R), G: combine(o.G, bl.G), B: combine(o.B, bl.B), A: o.A}
}

// toRGBA converts any colour to 8-bit RGBA.
func toRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{R: clampU8(int(r >> 8)), G: clampU8(int(g >> 8)), B: clampU8(int(b >> 8)), A: clampU8(int(a >> 8))}
}

// clampU8 bounds v to the 8-bit range, satisfying gosec's overflow check for
// int→uint8 conversions whose value is provably 0..255.
func clampU8(v int) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

// binarize thresholds img with Otsu into black text on a white background.
func binarize(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	g := make([]uint8, w*h)
	i := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			g[i] = luma(img.At(b.Min.X+x, b.Min.Y+y))
			i++
		}
	}
	t := otsu(g)
	ink := foreground(g, t)

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	i = 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if ink[i] {
				dst.Set(x, y, black)
			} else {
				dst.Set(x, y, white)
			}
			i++
		}
	}
	return dst
}
