# 14 — Crop Inspection

A controlled investigation of the existing automatic crop (`internal/preprocess`)
using the real `--debug-crop` artifacts — the exact bytes sent to the model —
to decide whether any **small, targeted** crop-boundary change is justified.

No crop change was made (see §6). This branch starts from `main`; the baseline
prompt, detector, scale (2×), padding (16 px) and enhancement (`none`) are all
unchanged.

---

## 1. Hypothesis

The automatic crop has already demonstrated value, but may still contain
unnecessary visual material (toolbar/UI chrome, gutter, excessive whitespace)
that competes with the source code for the model's attention.

## 2. Method

For each of the four established screenshots, the exact prepared image was
written with `--debug-crop` (via `extract --image … --scale 2 --debug-crop
out.png`) and analysed pixel-by-pixel with PIL to answer the nine inspection
questions. The crop coordinates are logged identically to the frozen baseline.

## 3. Crop dimensions

| Image | Detected region (x, y) | Region size | +16px ×2 output |
| --- | --- | --- | --- |
| 1 | 331..1204, 42..448 | 874×407 | 1812×878 |
| 2 | 331..734, 39..651 | 404×613 | 872×1290 |
| 3 | 331..735, 42..769 | 405×728 | 874×1520 |
| 4 | 331..831, 50..872 | 501×823 | 1066×1710 |

(Identical to the frozen baseline in report 12 — the detector is deterministic.)

## 4. Inspection results (the nine questions)

1. **Is the code clipped?** No. First and last source lines are preserved in
   every crop (confirmed by the model transcriptions, e.g. image 2 keeps its
   first code line `//|` and its final `FixedLots = 0`).
2. **Is the gutter included?** Yes — the left line-number gutter is inside the
   crop; the model transcribes the numbers and the cleanup stage strips them
   (`stripped line numbers from the response`).
3. **Is unnecessary toolbar/UI included?** Partly. Every crop carries a solid
   **dark title-bar band at the top** (see §5), and image 1 additionally shows
   more non-code bands.
4. **Excessive whitespace?** No — apart from the 16 px safety padding, the code
   fills the crop; there is no large dead margin.
5. **Horizontally wider than necessary?** Marginally — the left gutter and the
   right 16 px padding are the only non-code columns; no full-width dead space.
6. **Vertically larger than necessary?** No — the region is tight to the code
   (the top 16 px is the title bar captured by padding, §5).
7. **First/last source lines safely preserved?** Yes.
8. **Consistently identify the source editor?** Yes — the same region is
   detected on every run (deterministic).
9. **Title/tab/terminal content included?** A **title/tab bar** (dark band with
   the window/file title) is included at the top; no terminal or log text is
   included.

## 5. Key observation — title bar captured by the top padding

Pixel analysis of every debug crop shows a **solid dark band** at the top:

| Image | Solid-dark band (crop rows) | Light title text inside band |
| --- | --- | --- |
| 1 | 0–31 | yes |
| 2 | 0–31 | yes |
| 3 | 0–31 | yes |
| 4 | 0–15 | no (solid strip) |

In original-pixel terms this band sits **entirely inside the 16 px top
padding** (above the detected region top), not inside the detected region
itself: the detector correctly places its top edge just below the title bar
(e.g. image 2 region top `y=39`, title bar `y≈23–38`), and the symmetric 16 px
padding re-includes it. This is why the model transcribes
`WakaWaka by MrCapFree.mq5` / `Mr CapFree` / the URL (image 1) and the tab
label `WakaWaka by MrCapFree.mq5 *` (image 2).

## 6. Was a code change justified? — No

The candidate fix would be to shrink the **top** padding to exclude the title
bar. This is **not** justified, for three reasons:

1. **No measured harm to the deliverable.** The title-bar text is noise in the
   raw transcription; the deterministic parser ignores it, so `#property` /
   `#include` extraction is unaffected (verified across reports 11–13).
2. **The fix trades safety for cosmetics.** The 16 px padding is a symmetric
   safety margin that guarantees the first source line is never clipped. Making
   it asymmetric (or shrinking it) to drop a 16 px title bar would risk
   clipping the first code line on other images for no demonstrable gain.
3. **The residual OCR errors are model-level, not crop-level.** The `/`→`\`
   include-path error, long-identifier/URL truncation and character
   substitution all persisted across scale (report 12) and prompt (report 13)
   changes; they are not caused by the title bar and would not be fixed by
   excluding it.

Per the experiment rules ("if the existing crop is already sufficiently tight
and safe, do not change the code; do not manufacture a change"), no change was
made.

## 7. Before/after

Not applicable — no change was made. The debug crops are preserved in
`end_to_end_crop_inspection/` (PNG + the `crop:` stderr line each) as the
experiment's artifacts.

## 8. Conclusion

**CURRENT CROP IS ALREADY GOOD — no justified crop modification identified.**

The crop is tight and safe: it never clips source lines, it isolates the code
region deterministically, and the only "unnecessary material" (the title bar
captured by the top padding, and the left gutter) is benign — it does not
affect directive extraction and is already handled where it matters (gutter
numbers are stripped by the cleanup stage). Excluding the title bar would
require shrinking a shared safety margin for no measured benefit, which the
experiment rules explicitly discourage.

## 9. Recommendation

Leave the detector and padding untouched. Proceed to Experiment 3 (existing
preprocessing modes).
