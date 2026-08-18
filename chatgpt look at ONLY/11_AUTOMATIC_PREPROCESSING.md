# 11 — Automatic Source-Region Preprocessing

This phase adds an automatic image-preparation stage between image loading and
the existing vision request, so the model is sent the actual MQL5 editor region
instead of the whole 1920×1080 screenshot.

```
input screenshot
  → automatic region detection (scoring-based, cheap local CV)
  → candidate crop selection
  → crop with configurable padding
  → upscale (configurable 1–4×) + optional enhancement
  → existing vision client (vision.Transcribe)
  → existing deterministic parser (internal/extract)
```

No manual rectangle drawing is required, and nothing in the existing vision
client or the deterministic parser changed.

## 1. Architecture

A new, dependency-free package `internal/preprocess` (standard library only)
sits between `internal/vision.Read` (which still validates the input and keeps
the original bytes) and `vision.Transcribe`:

- `types.go` — `Config` (`Enabled`, `Padding`, `Scale`, `Enhance`), `Mode`
  (`none|gray|contrast|sharpen|threshold`), `Region`, `Meta`, defaults.
- `detect.go` — `Detect(img) []Region`: grayscale → Otsu threshold → thin-run
  text mask → gutter-divider left edge → solid-chrome-excluded vertical bands →
  scored candidate regions.
- `transform.go` — `Decode`, `EncodePNG`, `Crop`, `Scale` (nearest-neighbour),
  `Enhance` (grayscale / auto-contrast / unsharp / Otsu binarise).
- `process.go` — `Process(img, cfg)`: detect → crop → enhance → scale, returning
  a processed image and `Meta`; returns a fallback marker when detection fails.

`cmd/extract` wires it in with new flags (`--no-crop`, `--scale`, `--pad`,
`--preprocess`, `--debug-crop`) and a `prepare()` helper that falls back to the
original bytes on any decode/detect/encode problem.

## 2. Files changed

| File | Change |
| --- | --- |
| `internal/preprocess/types.go` | new — config, modes, region, metadata |
| `internal/preprocess/detect.go` | new — detection + scoring |
| `internal/preprocess/transform.go` | new — crop/scale/enhance/encode |
| `internal/preprocess/process.go` | new — pipeline + fallback |
| `internal/preprocess/preprocess_test.go` | new — unit tests (92.7% coverage) |
| `cmd/extract/main.go` | modified — flags, `prepare()`, fallback wiring |
| `cmd/extract/preprocess_test.go` | new — CLI tests for the new flags |
| `internal/vision/clean.go` | modified — strip leading editor line numbers |
| `internal/vision/clean_test.go` | modified — line-number stripping tests |
| `README.md` | modified — preprocessing section, flags, layout, caveat |

Untouched: `internal/extract`, the deterministic parser, and the vision client's
HTTP/model logic.

## 3. Detection / scoring strategy

The detector is scoring-based, not a single hard-coded rectangle:

1. **Foreground**: luminance is thresholded with Otsu; the *minority* class is
   the ink, so both dark-on-light and light-on-dark themes work.
2. **Text mask**: only ink in *thin horizontal runs* (≤ w/40 px) survives, which
   removes solid chrome (title bars, tab bars, the dark terminal pane).
3. **Left edge**: the editor's gutter divider is the leftmost column that is a
   *sharp, tall vertical rule* (≥ h/12 density and ≥ 3× the median of its
   neighbours). The code starts just right of it, which skips a file-tree
   sidebar. Without a divider (maximised editor) it falls back to the leftmost
   text column.
4. **Vertical bands**: rows to the right of that edge with text and without
   solid chrome form candidate bands; blank lines are bridged.
5. **Scoring**: each band scores
   `10·heightRatio + 0.5·lineCount + 4·regularity + 4·alignment` (regularity of
   line spacing, consistency of the left margin), with a small penalty for
   hugging the screen top/bottom. Candidates are returned best-first.

The strategy deliberately does **not** look for `#property`; it finds the code
*editor region*, which may show any part of the source file.

## 4. Crop / upscale strategy

- **Crop** tightly to the detected band, then expand by `--pad` (default 16 px)
  and clamp to the image bounds so characters are never clipped.
- **Upscale** with nearest-neighbour (crisp for thin strokes like `#`, `;`,
  `/`, `_`) at `--scale` (default 2×, capped at 4×). Crop happens **before**
  upscaling; the full screenshot is never enlarged by default.
- **Enhance** (`--preprocess`) is opt-in and defaults to `none`; no aggressive
  transform is applied without evidence.

## 5. Fallback behaviour

If the image is too small, has no detectable text, or any stage errors, the
tool logs `crop: <reason>; using original image` and sends the **original
bytes unchanged**. Preprocessing is an optimisation, never a new failure point.

## 6. Unit-test results

```
$ go test -cover ./internal/preprocess/
ok  	.../internal/preprocess	...	coverage: 92.7% of statements
```

Covered: normal detection, dark theme, deterministic selection, multiple
candidates, no-text/tiny images, crop bounds/padding clamping, scale factors,
enhance modes, encode/decode round-trip, process fallback + cropping-disabled,
and config normalisation. Plus `cmd/extract` CLI tests for auto-crop,
`--no-crop`, fallback, `--debug-crop`, and invalid flag values, and
`internal/vision` tests for line-number stripping. No test touches a running
model.

## 7. Real detection results (measured, no model)

`Detect` was run against the four repository screenshots (default config:
crop + 2× upscale, 16 px padding). The detector found the editor gutter at
x≈331 on every image and produced these crops:

| Image | Detected region (x, y) | Crop size | Output (2×) |
| --- | --- | --- | --- |
| image 1.png | 331..1204, 42..448 | 874×407 | 1812×878 |
| image 2.png | 331..734, 39..651 | 404×613 | 872×1290 |
| image 3.png | 331..735, 42..769 | 405×728 | 874×1520 |
| image 4.png | 331..831, 50..872 | 501×823 | 1066×1710 |

The file-tree sidebar (x<331) and the outer UI are excluded in all four, and
the code is not clipped (the vertical band covers the visible source lines with
padding). `image 1` keeps a wider horizontal extent because its toolbar text
shares the detected vertical band; images 2–4 are tight crops.

## 8. Model before/after (real MiniCPM-V 4.6 Q4_K_M, CPU, this machine)

The cropped images were run through the **real** local `llama-server`
(llama.cpp b10144, `--reasoning off`), same model as the original phase-08 test.
Full artifacts are under `end_to_end_crop/`. Because the model output is not
bit-reproducible (image 2 differed across runs even with temperature 0), each
image was run 2–4 times; the table records the observed outcome.

| Image | Original (phase 08) | Cropped + 2× (this phase) |
| --- | --- | --- |
| 1 | `rproperty` ×3, `Int Init()` — **0 records** | `#property copyright/link/version` all correct — **3 records** (reproducible) |
| 2 | 2/4 `#property` ok, `#include` → `"Trade\Trade.mh"` — **3 records** | `#property` ×5 correct in 3/5 runs, `#include` closer (`<Trade\Trade.mqh>`) — **5–6 records when the `#` survives**, 0 in the runs where it does not |
| 3 | enum mangled (`Lotsizingum`) — 0 records | enum still mangled but closer; no directives in this region — 0 records (expected) |
| 4 | `Gridopped`, `PatterValue`, `LastBuyP` — 0 records | `GridOpened`, `PatternValue`, `LastBuyAvgPrice` — closer; no directives — 0 records (expected) |

Key observations:

- **`#property` improved materially.** Image 1 is the cleanest proof: it went
  from `rproperty` (the `#` turned into `r`) on every line to all three
  `#property` directives transcribed with a correct `#`, reproducibly. Image 2
  reached all five `#property` lines with a correct `#` in the majority of
  runs, versus 2/4 on the original.
- **`#include` punctuation did not fully recover.** The angle brackets and path
  improved (`<Trade\Trade.mqh>` vs `"Trade\Trade.mh"`), but the `/` is still
  lost (`Trade\Trade.mqh`, `TradeTrade.mqh`, `Trade.trd.mqh`).
- **Identifiers improved** (`Gridopped`→`GridOpened`, `Int Init`→`int OnInit`),
  but are still not fully reliable.
- **A new artefact**: the bigger crop made the model read the line-number
  gutter (`6 #property …`, `12#include …`). This was fixed in `vision.Clean`
  (stripping leading line numbers), not in the parser.
- **Non-determinism**: image 2 produced the correct `#` in some runs and
  dropped it in others. The crop raises the ceiling but does not make the model
  deterministic.

## 9. Did `#property` / `#include` / punctuation improve?

**`#property` — yes, materially** (image 1: 0→3 correct, reproducible; image 2:
5/5 correct in most runs vs 2/4 on the original). **`#include` and path
punctuation — only marginally** (brackets improved, the `/` is still dropped).
**Identifiers — improved but imperfect.** The answer to the phase's core
question is therefore: *yes, isolating and enlarging the editor region
materially improves `#property` transcription for MiniCPM-V 4.6, but it does
not fix the model's residual OCR errors or its run-to-run non-determinism.*

## 10. Remaining problems

- The model is **non-deterministic** run-to-run even at temperature 0, so a
  single good crop run does not guarantee a good result next time.
- `#include` path punctuation (the `/` in `Trade/Trade.mqh`) still fails on
  every run; this is a character-level OCR limitation, not a resolution one.
- The detector assumes a left gutter divider to separate a sidebar; a maximised
  editor (no sidebar) degrades to the leftmost text column (still safe).
- A light-background toolbar/tab strip close to the code can be folded into the
  same vertical band (image 1), widening the horizontal extent.
- Line numbers are stripped textually in `vision.Clean`; a glued
  number+directive (`12#include`) is handled, but other glue shapes could still
  leak through.
- Detection parameters are heuristics tuned on the four screenshots.

## 11. Recommendation for the next phase

Crop + 2× upscale is worth keeping as the default (it materially improves
`#property` at zero dependency cost), but the remaining `#`/`/` errors are
character-level OCR failures. The next step is to re-test the cropped images at
**Q8_0 / F16** quantisation (or a larger vision model), because the crop has
now removed the resolution variable and left model capacity/quantisation as the
likely remaining bottleneck — exactly as 09 already suggested.
