package preprocess

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// Tuning constants. They are heuristic defaults chosen against real 1920x1080
// MetaTrader screenshots, but each width/height-sensitive value is derived from
// the image dimensions so the detector degrades gracefully on other sizes.

const (
	// minDetectDim is the smallest side length the detector will analyse.
	// Below this there is not enough structure to trust, and the caller should
	// fall back to the original image.
	minDetectDim = 32

	// smoothRow is the moving-average window over the per-row text profile.
	smoothRow = 3

	// mergeGap is the largest vertical gap (in rows) between two text bands
	// that is still treated as one region, so blank lines inside a block of
	// code do not split it into fragments. It is generous because short source
	// files (a directive block then a few functions) can contain many blank
	// lines; solid-chrome exclusion already separates the code from toolbars.
	mergeGap = 80

	// smoothCol is the moving-average window over the per-column text profile.
	smoothCol = 15

	// emptyGap is the horizontal run of near-empty columns that marks the end
	// of the code region (the whitespace before an unrelated right-hand pane).
	emptyGap = 200

	// ruleContrast is how much denser than its neighbours a column must be to
	// be recognised as the editor's left gutter divider (a sharp vertical rule).
	ruleContrast = 3

	// alignNorm normalises the left-alignment score (in pixels of stddev).
	alignNorm = 50.0
)

// Detect finds candidate source-code regions in img and returns them sorted by
// score, best first. It returns nil when no candidate can be trusted.
//
// Strategy:
//
//  1. Separate dark text strokes (thin horizontal runs) from solid UI chrome.
//  2. The editor gutter (a tall, dense vertical rule just left of the code) is
//     located as the densest text column in the left half of the image; the
//     code starts just to its right, which skips a file-tree sidebar.
//  3. The per-row text profile to the right of that edge yields candidate
//     vertical bands (the code block is the tallest and most line-rich).
//  4. Each band is turned into a region and scored on code-like features
//     (height, line count, regular spacing, left alignment).
func Detect(img image.Image) []Region {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < minDetectDim || h < minDetectDim {
		return nil
	}

	g := grayscale(img)
	threshold := otsu(g)
	ink := foreground(g, threshold)
	thin := thinRunMask(ink, w, h)

	// Locate the code editor's left edge from the full-height gutter divider.
	col := colProjection(thin, w, h)
	left := leftEdge(col, w, h)
	if left < 0 {
		return nil
	}

	// Vertical extent: text density to the right of the left edge, with rows
	// dominated by solid UI chrome (tab bars, title bars) discarded.
	maxRun := thinRunMax(w)
	row := rowProjectionRange(thin, w, h, left, w-1)
	rowSolid := solidProjectionRange(ink, w, h, left, w-1, maxRun)
	bands := codeBands(row, rowSolid, w, h)
	if len(bands) == 0 {
		return nil
	}

	regions := make([]Region, 0, len(bands))
	for _, bd := range bands {
		// Horizontal extent within this band (so unrelated text above/below
		// the code cannot pollute the column profile).
		colBand := colProjectionBand(thin, w, h, bd[0], bd[1], left)
		smCol := smooth(colBand, smoothCol)
		right := rightEdge(smCol, left, w)
		if right < left {
			continue
		}
		r := Region{MinX: left, MinY: bd[0], MaxX: right, MaxY: bd[1]}
		r.Score = scoreRegion(thin, w, h, r)
		if r.Score > 0 {
			regions = append(regions, r)
		}
	}

	sort.Slice(regions, func(i, j int) bool {
		if regions[i].Score == regions[j].Score {
			// Deterministic tie-break: prefer the taller region.
			return regions[i].Height() > regions[j].Height()
		}
		return regions[i].Score > regions[j].Score
	})
	return regions
}

// grayscale converts img to a packed luma buffer in row-major order.
func grayscale(img image.Image) []uint8 {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	out := make([]uint8, w*h)
	i := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			out[i] = luma(img.At(b.Min.X+x, b.Min.Y+y))
			i++
		}
	}
	return out
}

// luma returns the perceptual luminance of a colour as an 8-bit value.
func luma(c color.Color) uint8 {
	r, g, b, _ := c.RGBA()
	// 299/587/114 are the standard Rec.601 weights, scaled to 8-bit channels;
	// the weighted sum of three 8-bit values divided by 1000 is 0..255.
	return clampU8((299*int(r>>8) + 587*int(g>>8) + 114*int(b>>8)) / 1000)
}

// otsu computes the threshold that best separates the two dominant luminance
// classes of g, maximising between-class variance.
func otsu(g []uint8) uint8 {
	var hist [256]int
	for _, v := range g {
		hist[v]++
	}
	total := len(g)

	var sum int64
	for i := 0; i < 256; i++ {
		sum += int64(i) * int64(hist[i])
	}

	var wB, sumB int64
	var maxVar float64
	threshold := 0
	for t := 0; t < 256; t++ {
		wB += int64(hist[t])
		if wB == 0 {
			continue
		}
		wF := int64(total) - wB
		if wF == 0 {
			break
		}
		sumB += int64(t) * int64(hist[t])
		mB := float64(sumB) / float64(wB)
		mF := float64(sum-sumB) / float64(wF)
		between := float64(wB) * float64(wF) * (mB - mF) * (mB - mF)
		if between > maxVar {
			maxVar = between
			threshold = t
		}
	}
	return uint8(threshold)
}

// foreground returns a mask of the "ink" pixels: the minority of the two Otsu
// classes. This handles both dark text on a light background and light text on
// a dark background without knowing the theme in advance.
func foreground(g []uint8, threshold uint8) []bool {
	below := 0
	for _, v := range g {
		if v <= threshold {
			below++
		}
	}
	darkIsInk := below*2 <= len(g)
	ink := make([]bool, len(g))
	for i, v := range g {
		if darkIsInk {
			ink[i] = v <= threshold
		} else {
			ink[i] = v > threshold
		}
	}
	return ink
}

// thinRunMax returns the maximum horizontal run length (in pixels) still
// considered a text stroke rather than a solid panel/bar.
func thinRunMax(w int) int {
	m := w / 40
	if m < 3 {
		m = 3
	}
	return m
}

// thinRunMask marks ink pixels that belong to a thin (text-like) horizontal
// run. Long solid runs — title bars, status bars, scrollbars — are excluded,
// leaving mostly glyph strokes.
func thinRunMask(ink []bool, w, h int) []bool {
	maxRun := thinRunMax(w)
	thin := make([]bool, w*h)
	for y := 0; y < h; y++ {
		row := ink[y*w : (y+1)*w]
		for x := 0; x < w; {
			if !row[x] {
				x++
				continue
			}
			s := x
			for x < w && row[x] {
				x++
			}
			if x-s <= maxRun {
				for i := s; i < x; i++ {
					thin[y*w+i] = true
				}
			}
		}
	}
	return thin
}

// colProjection counts text pixels per column over the whole image.
func colProjection(text []bool, w, h int) []int {
	col := make([]int, w)
	for x := 0; x < w; x++ {
		c := 0
		for y := 0; y < h; y++ {
			if text[y*w+x] {
				c++
			}
		}
		col[x] = c
	}
	return col
}

// rowProjectionRange counts text pixels per row, restricted to columns
// [x0, x1] inclusive.
func rowProjectionRange(text []bool, w, h, x0, x1 int) []int {
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= w {
		x1 = w - 1
	}
	row := make([]int, h)
	for y := 0; y < h; y++ {
		c := 0
		base := y * w
		for x := x0; x <= x1; x++ {
			if text[base+x] {
				c++
			}
		}
		row[y] = c
	}
	return row
}

// leftEdge returns the leftmost column of the code editor's text area.
//
// The editor gutter divider is a tall, thin vertical rule just left of the
// code. It is found as the leftmost column that is both dense enough to be a
// rule (present across a sizeable fraction of the image height) and a sharp
// local peak (much denser than its immediate neighbours). A file-tree sidebar
// is a wide plateau of moderate columns — never a sharp peak — and
// column-aligned code (e.g. aligned `;`) is also a plateau, so neither is
// mistaken for the divider. The code then starts a few pixels to its right.
//
// Without a divider (a maximised editor with no sidebar), it falls back to the
// leftmost text column.
func leftEdge(col []int, w, h int) int {
	ruleMin := h / 12
	if ruleMin < 20 {
		ruleMin = 20
	}

	xEnd := w * 60 / 100
	for x := w * 2 / 100; x < xEnd; x++ {
		if col[x] < ruleMin {
			continue
		}
		// Sharp local peak: denser than ruleContrast times the median of the
		// surrounding columns (a window wide enough to see past the rule's own
		// ~3px width, so the rule's neighbours don't mask it).
		if col[x] >= ruleContrast*neighborMedian(col, x, 12) {
			// Skip the divider rule itself (typically ~3px wide).
			return x + 3
		}
	}

	// No divider: fall back to the leftmost text column.
	for x := 0; x < w; x++ {
		if col[x] > 0 {
			return x
		}
	}
	return -1
}

// solidProjectionRange counts, per row, the ink pixels in long (solid)
// horizontal runs, restricted to columns [x0, x1]. Solid runs are UI chrome
// (tab bars, title bars, scrollbars) as opposed to text strokes.
func solidProjectionRange(ink []bool, w, h, x0, x1, maxRun int) []int {
	if x0 < 0 {
		x0 = 0
	}
	if x1 >= w {
		x1 = w - 1
	}
	row := make([]int, h)
	for y := 0; y < h; y++ {
		r := ink[y*w+x0 : y*w+x1+1]
		c := 0
		for x := 0; x < len(r); {
			if !r[x] {
				x++
				continue
			}
			s := x
			for x < len(r) && r[x] {
				x++
			}
			if x-s > maxRun {
				c += x - s
			}
		}
		row[y] = c
	}
	return row
}

// colProjectionBand counts text pixels per column, restricted to rows [y0, y1]
// and columns >= x0.
func colProjectionBand(text []bool, w, h, y0, y1, x0 int) []int {
	if x0 < 0 {
		x0 = 0
	}
	col := make([]int, w)
	for x := x0; x < w; x++ {
		c := 0
		for y := y0; y <= y1; y++ {
			if text[y*w+x] {
				c++
			}
		}
		col[x] = c
	}
	return col
}

// codeBands returns contiguous vertical ranges of rows that contain code text
// but are not dominated by solid UI chrome. Gaps smaller than mergeGap are
// bridged so blank lines inside the code block do not split it.
func codeBands(rowText, rowSolid []int, w, h int) [][2]int {
	sm := smooth(rowText, smoothRow)
	floor := maxInt(sm) / 25
	if floor < 1 {
		floor = 1
	}

	// A row is UI chrome when a sizeable fraction of its width is solid ink
	// (a bar), rather than sparse text on a light background.
	solidMax := w * 10 / 100
	if solidMax < 1 {
		solidMax = 1
	}

	var bands [][2]int
	start := -1
	last := -1
	for y := 0; y < h; y++ {
		active := sm[y] >= floor && rowSolid[y] <= solidMax
		if active {
			if start == -1 {
				start = y
			}
			last = y
			continue
		}
		if start != -1 && y-last > mergeGap {
			bands = append(bands, [2]int{start, last})
			start = -1
		}
	}
	if start != -1 {
		bands = append(bands, [2]int{start, last})
	}
	return bands
}

// rightEdge finds the rightmost text column starting from left, stopping at
// the first wide run of near-empty columns (the whitespace before an
// unrelated right-hand pane). col is the smoothed column profile.
func rightEdge(sm []int, left, w int) int {
	// A meaningful fraction of the band's densest column, so sparse toolbar
	// text does not count as "content" and the code's true right edge is found.
	floor := maxInt(sm) / 5
	if floor < 2 {
		floor = 2
	}
	last := left
	gap := 0
	for x := left; x < w; x++ {
		if sm[x] > floor {
			last = x
			gap = 0
			continue
		}
		gap++
		if gap >= emptyGap {
			break
		}
	}
	return last
}

// scoreRegion scores a region on how much it resembles a block of source code:
// tall, many text lines, regular line spacing, and left-aligned starts.
func scoreRegion(text []bool, w, h int, r Region) float64 {
	lines := textLines(text, w, r.MinX, r.MaxX, r.MinY, r.MaxY)
	if len(lines) == 0 {
		return 0
	}

	gaps := make([]float64, 0, len(lines)-1)
	lefts := make([]float64, 0, len(lines))
	for i, ln := range lines {
		lefts = append(lefts, float64(ln.left))
		if i > 0 {
			gaps = append(gaps, float64(ln.top-lines[i-1].bottom))
		}
	}

	regularity := 1.0
	if len(gaps) > 0 {
		regularity = 1.0 / (1.0 + stddev(gaps))
	}
	alignment := 1.0 / (1.0 + stddev(lefts)/alignNorm)

	heightRatio := float64(r.Height()) / float64(h)
	score := 10*heightRatio +
		0.5*float64(len(lines)) +
		4*regularity +
		4*alignment

	// Mild penalty for hugging the top/bottom edge (title / status bars).
	if r.MinY <= int(0.03*float64(h)) {
		score -= 3
	}
	if r.MaxY >= int(0.97*float64(h)) {
		score -= 3
	}
	return score
}

// line is one detected text line within a region.
type line struct {
	top, bottom int
	left, right int
}

// textLines extracts the individual text lines (contiguous vertical runs of
// rows containing at least one text pixel in the horizontal range) together
// with each line's full horizontal extent.
func textLines(text []bool, w, x0, x1, y0, y1 int) []line {
	if x1 >= w {
		x1 = w - 1
	}
	if y1 < y0 || x1 < x0 {
		return nil
	}
	var lines []line
	start := -1
	minLeft, maxRight := 0, 0
	closeLine := func(bottom int) {
		if start != -1 {
			lines = append(lines, line{top: start, bottom: bottom, left: minLeft, right: maxRight})
			start = -1
		}
	}
	for y := y0; y <= y1; y++ {
		has, l, r := rowExtent(text, w, x0, x1, y)
		if has {
			if start == -1 {
				start = y
				minLeft, maxRight = l, r
			} else {
				if l < minLeft {
					minLeft = l
				}
				if r > maxRight {
					maxRight = r
				}
			}
			continue
		}
		closeLine(y - 1)
	}
	closeLine(y1)
	return lines
}

// rowExtent reports whether row y has any text pixel in [x0, x1] and returns
// the leftmost/rightmost such columns.
func rowExtent(text []bool, w, x0, x1, y int) (bool, int, int) {
	row := text[y*w : (y+1)*w]
	left, right := -1, -1
	for x := x0; x <= x1 && x < w; x++ {
		if row[x] {
			if left == -1 {
				left = x
			}
			right = x
		}
	}
	if left == -1 {
		return false, 0, 0
	}
	return true, left, right
}

// smooth applies a moving-average filter of the given window (odd, symmetric,
// clamped at the ends). Profiles are short, so it recomputes each window
// directly for clarity.
func smooth(v []int, window int) []int {
	if window < 1 {
		window = 1
	}
	half := window / 2
	out := make([]int, len(v))
	for i := range v {
		lo := i - half
		if lo < 0 {
			lo = 0
		}
		hi := i + half
		if hi >= len(v) {
			hi = len(v) - 1
		}
		s := 0
		for j := lo; j <= hi; j++ {
			s += v[j]
		}
		out[i] = s / (hi - lo + 1)
	}
	return out
}

// neighborMedian returns the median value of col[x-radius .. x+radius],
// excluding x itself and clamped to the slice bounds. It is the background
// density against which a candidate vertical rule is compared.
func neighborMedian(col []int, x, radius int) int {
	var buf []int
	for dx := -radius; dx <= radius; dx++ {
		if dx == 0 {
			continue
		}
		xx := x + dx
		if xx < 0 || xx >= len(col) {
			continue
		}
		buf = append(buf, col[xx])
	}
	if len(buf) == 0 {
		return 0
	}
	sort.Ints(buf)
	return buf[len(buf)/2]
}

// maxInt returns the maximum value in v (0 for an empty slice).
func maxInt(v []int) int {
	m := 0
	for _, x := range v {
		if x > m {
			m = x
		}
	}
	return m
}

// stddev returns the population standard deviation of v.
func stddev(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	var sum float64
	for _, x := range v {
		sum += x
	}
	mean := sum / float64(len(v))
	var ss float64
	for _, x := range v {
		d := x - mean
		ss += d * d
	}
	return math.Sqrt(ss / float64(len(v)))
}
