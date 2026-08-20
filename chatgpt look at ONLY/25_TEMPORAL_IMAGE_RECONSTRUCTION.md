# 25 — Temporal Image Reconstruction (Experiment 12)

**Branch:** `experiment/12-temporal-image-reconstruction` (from `main`, isolated — not merged)
**Status:** complete (real + synthetic, model available)
**One-line answer:** temporal fusion **improves the image but not the OCR**. On the
real 360p video the code region is already **bit-identical across consecutive
frames** (0 px alignment shift), so there is nothing to fuse; in the controlled
synthetic test, fusion removed noise (+8.5 dB PSNR) yet left OCR character
accuracy **unchanged**, because at ~5.4 px em the OCR is limited by *character
size*, not noise. **Final decision: NO MEANINGFUL BENEFIT.**

---

## 1. Executive Summary

Experiment 10 established the real 360p video's code is ~5.4 px em (median),
below the ~15 px viable region. Experiment 12 asks a different question from the
consensus work: **can the image itself be improved before OCR** by aligning and
combining several consecutive frames of the same static code region?

Findings:

1. **The frames are already aligned and near-identical.** Phase-correlation
   alignment measured **0 px shift** on every window (a fixed screen-capture
   camera cannot shift). Worse for the method, the code region's per-frame
   median-absolute-difference is **~0** for 21 of 29 sampled code windows —
   H.264 encodes the static editor as identical frames. There is no pixel noise
   in the code region to average away.

2. **Where fusion does change the image, it changes the wrong thing.** The
   burst variation (per-pixel std 0.09–0.58 gray levels) lives in the *cursor
   and UI chrome*, not the glyphs. Fusion removes the cursor; it cannot add
   information that was never present in any single frame.

3. **Controlled synthetic test confirms the ceiling.** With injected i.i.d.
   Gaussian noise, median fusion raised PSNR by **+8.5 dB** (σ=8/16), yet OCR
   character accuracy was **statistically unchanged** (baseline CER ~0.51 vs
   fusion ~0.51). Even the *clean* (noise-free) render transcribes at only
   ~0.48 CER — the binding constraint is the 5.4 px character height, exactly
   as Experiments 09/10 predicted.

4. **Model non-determinism swamps any signal.** The production client intends
   `temperature=0` but omits it (Go `omitempty` drops the zero value), so the
   server runs at its default (~0.7). Re-running the *same* real frame gives
   transcriptions that differ by CER 0.1–1.0, larger than any fusion effect.

**Final decision: NO MEANINGFUL BENEFIT** (§12).

---

## 2. Experiment Design

- **Windows:** 5–10 stable code windows from the real 360p video, selected from
  Experiment 10's CODE-classified timestamps.
- **Baseline (METHOD A):** the single *best* frame, chosen deterministically as
  the burst **medoid** (the frame minimising total mean-absolute-difference to
  all others).
- **Reconstruction methods:**
  - METHOD B — aligned temporal **mean**
  - METHOD C — aligned temporal **median**
  - METHOD D — aligned temporal **trimmed mean** (drop the 2 lowest + 2 highest
    of 11 per pixel; a simple robust aggregator)
- **Alignment:** phase correlation (OpenCV `phaseCorrelate`) on the grayscale
  code region, integer shift.
- **Two data halves:** (a) **real** video windows — no ground truth (the
  presenter's code is unknown), so comparison is *relative*; (b) **synthetic**
  windows — the Experiment 08 known MQL5 source rendered at 5.38 px em with
  injected noise, giving known ground truth for CER/identifier/line metrics.
- **No prompt/model/preprocessing changes.** Production pipeline + MiniCPM-V 4.6
  Q4_K_M throughout.

---

## 3. Sample Windows

Burst = 11 consecutive frames (25 fps, ~0.44 s) around each candidate timestamp.
Stability = mean-absolute-difference of the code region (from Experiment 10's
production-detector bbox) vs the burst medoid, normalised to [0,1].

Selected 8 (stratified across the stability range):

| t(s) | em (px) | code medoid MAD | class |
| ---: | ---: | ---: | --- |
| 222 | 5.38 | 0.00000 | bit-identical |
| 516 | 4.62 | 0.00000 | bit-identical |
| 1634 | 5.38 | 0.00000 | bit-identical |
| 1869 | 5.00 | 0.00000 | bit-identical |
| 810 | 5.38 | 0.00175 | near-static |
| 1222 | 7.69 | 0.00138 | near-static |
| 2105 | 5.38 | 0.00229 | near-static |
| 1045 | 5.38 | 0.00314 | near-static |

Rejected for motion (documented, not forced): **t=633** (code medoid MAD 0.024 —
scrolling). 21 of 29 candidates had code medoid MAD ≤ 0.0001, i.e. the code
glyphs are pixel-for-pixel identical across the burst.

---

## 4. Alignment Method

Phase correlation (`cv2.phaseCorrelate`) on the grayscale **code region**, each
frame vs the medoid, rounded to an integer (x, y) shift. Assumptions and result:

- Assumption: the screen capture has a fixed camera, so inter-frame translation
  is small; phase correlation is the simplest reliable estimator of a global
  translation and is robust to the moving cursor (a minority of pixels).
- **Result: 0 px shift on all 8 windows** (`max_abs_shift_px = 0`). The frames
  are already spatially aligned; alignment is a non-issue for this source.
- Failure case: a genuine scroll/typing would produce a large shift and was
  instead handled by *rejecting* the window (t=633), never by blindly fusing.

---

## 5. Reconstruction Results (image level)

Synthetic controlled windows (known clean render), 11-frame bursts, Gaussian
noise σ ∈ {0.3, 8, 16} gray levels. PSNR/MAE of each fusion vs the clean render:

| σ | baseline PSNR | mean | median | trimmed | clean PSNR |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 0.3 | 60.64 | 66.39 | **69.27** | 68.78 | ∞ |
| 8.0 | 32.42 | 37.81 | **40.95** | 40.37 | ∞ |
| 16.0 | 26.46 | 31.75 | **35.01** | 34.36 | ∞ |

Median is the best aggregator (+8.5 dB at σ=8/16). **The fusion method is sound
and does reduce noise** — the question is only whether that helps OCR (§7).

Real windows: measured per-pixel std across the aligned burst was 0.09–0.58
gray levels (the code region contributes ~0; the cursor/UI the rest).

---

## 6. Baseline Results

Synthetic clean render (5.38 px em) through the production pipeline:
**CER 0.484, character accuracy 0.516, line-exact 0.270, identifier 0.381**.
This is the *ceiling* — even a perfect, noise-free image at 5.4 px transcribes
at ~50% character accuracy, consistent with Experiment 09 (5 px ≈ 43.5%,
7.5 px ≈ 72.1%).

---

## 7. Accuracy Metrics (OCR)

Synthetic (cleaned transcription vs known ground truth). Timed-out requests
(§10) are marked `—` (excluded; the production client's 5-minute timeout was
hit, producing no transcription):

| σ | method | CER | char acc | line-exact | ident |
| ---: | --- | ---: | ---: | ---: | ---: |
| 0.3 | baseline | 0.507 | 0.493 | 0.252 | 0.356 |
| 0.3 | mean | 0.531 | 0.469 | 0.117 | 0.381 |
| 0.3 | **median** | **0.495** | **0.505** | 0.171 | 0.331 |
| 0.3 | trimmed | 0.514 | 0.486 | 0.207 | 0.390 |
| 8.0 | baseline | — | — | — | — |
| 8.0 | mean | 0.522 | 0.478 | 0.207 | 0.415 |
| 8.0 | median | 0.535 | 0.465 | 0.153 | 0.381 |
| 8.0 | trimmed | 0.511 | 0.488 | 0.180 | 0.364 |
| 16.0 | baseline | 0.546 | 0.454 | 0.261 | 0.347 |
| 16.0 | mean | 0.512 | 0.487 | 0.198 | 0.339 |
| 16.0 | median | — | — | — | — |
| 16.0 | trimmed | 0.545 | 0.455 | 0.081 | 0.322 |

Fusion moves CER by at most ~±0.03 — within the model's own run-to-run noise —
and **never approaches the clean ceiling (~0.48), let alone beats it**. The
image-level PSNR gain (+8.5 dB) does not translate into OCR accuracy because
the error at 5.4 px is dominated by unreadable glyph shapes, not noise.

Real windows (no ground truth): the code region is bit-identical, so baseline
and fusions differ only in cursor/UI pixels. OCR differences are therefore
**model non-determinism** (the same image transcribes differently per run), not
reconstruction. This is the practical answer on the real source: temporal
fusion changes nothing the OCR can use.

---

## 8. Visual Observations

- Real windows: fusing 11 near-identical frames produces an image that is
  visually indistinguishable from the medoid single frame (the only visible
  change is removal of the blinking cursor in the median/trimmed fusions).
- Synthetic σ=8/16: fusion visibly smooths the salt-and-pepper noise, but the
  glyphs remain ~5 px tall and equally unreadable after fusion.

---

## 9. Failure Cases

1. **Scrolling window rejected** — t=633 (code MAD 0.024) excluded per the
   motion-handling rule, not fused.
2. **Intermittent model stalls** — 4 of 45 OCR requests (9%) exceeded the
   production 5-minute client timeout and produced no output (jobs: t=222
   baseline, t=1869 method_b, σ=8 baseline, σ=16 median). These are excluded
   from metrics and attributed to the local server, not the technique.
3. **Non-determinism** — the production client's `temperature=0` is dropped by
   Go `omitempty`, so the server runs at default (~0.7); re-transcribing the
   same image varies by CER 0.1–1.0, masking any small fusion effect.

---

## 10. Runtime

| Step | Cost |
| --- | --- |
| Frame extraction (11 × 8 windows) | seconds |
| Alignment + fusion (per window) | milliseconds |
| Synthetic render + fusion | seconds |
| OCR, real frame | 7–55 s/image |
| OCR, synthetic render | 50–115 s/image |
| Model load (llama-server) | ~32 s |
| Full OCR sweep (45 requests) | ~45 min (incl. 4 × 5-min timeouts) |

Memory: model working set ~1.9 GB (see `10_MEMORY_TEST.md`). No hardware
redesign; no cloud.

---

## 11. Why It Fails (mechanism)

Temporal reconstruction reduces *uncorrelated noise*. The real 360p source has
almost none in its code region (identical H.264 frames), and the OCR error at
5.4 px em is dominated by *insufficient glyph resolution*, which averaging
cannot recover — averaging N copies of an unreadable glyph still yields an
unreadable glyph. The gap is 5.4 px → ~15 px (~3×), a spatial-resolution
problem, not a noise problem.

---

## 12. Final Decision

**NO MEANINGFUL BENEFIT.**

Temporal reconstruction correctly reduces noise (image PSNR +8.5 dB) but does
not improve OCR fidelity on the real 360p video, because (a) the code region is
already bit-identical across consecutive frames, and (b) the binding constraint
is character height (~5.4 px), which averaging cannot increase.

---

## 13. Next Experiment

**Recommendation (one only): proceed to super-resolution (Experiment 13).**

Temporal reconstruction reuses *existing* information; the measured deficit is
spatial resolution (~5.4 px vs the ~15 px target), which only *inference/
enhancement* can address. Experiment 13 tests whether a local super-resolution
method can lift OCR fidelity where fusion could not — with the same warning the
spec already imposes: measure accuracy, not image prettiness, and watch for
visually convincing but wrong characters.

---

## Appendix — reproducibility

Local (gitignored) tooling under `experiments/12-temporal-image-reconstruction/`:

- `select_windows.py` — burst extraction + stability scoring → `windows.json`.
- `reconstruct.py` — phase-correlation alignment + mean/median/trimmed fusion.
- `synthetic.py` — controlled 5.38 px renders with known ground truth + noise.
- `run_ocr.py` — unchanged production pipeline over every image (resumable).
- `compare.py` — CER/char/identifier/line metrics (real: relative).
- Model: `datasets/models/MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf`,
  served by `llama-server --reasoning off`.

No Go source, no prompt, and no production pipeline were modified.
