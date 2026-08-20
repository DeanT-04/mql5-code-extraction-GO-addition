# 26 — Super-Resolution (Experiment 13)

**Branch:** `experiment/13-super-resolution` (from `main`, isolated — not merged)
**Status:** complete (real + synthetic, model available)
**One-line answer:** at the real 360p character size (5.38 px em), **3× upscaling
substantially improves OCR** (CER 0.494 → 0.292, char accuracy 50.6% → 70.8%),
but the gain is **mostly from the scale (crossing the ~15 px threshold), not from
the learned super-resolution network** — plain bicubic 3× already reaches 0.313
and ESPCN adds only ~2 points. **Final decision: PROMISING, with the caveat that
the lever is scale, not SR.**

---

## 1. Executive Summary

Experiment 12 showed temporal reconstruction cannot help because the 360p code
is limited by *character size* (~5.4 px), not noise. Experiment 13 tests the
other axis: can super-resolution *infer/enhance* the missing resolution?

Findings:

1. **3× upscaling crosses the viability threshold and this is the main effect.**
   The current pipeline upscales 2× (5.4 px → ~10.8 px em, below the ~12.5 px
   danger line). Upscaling 3× (→ ~16 px em, above the ~15 px target) cuts CER
   from **0.494 → 0.292** (character accuracy **50.6% → 70.8%**).

2. **Learned SR adds only a small bonus over plain interpolation.** At 3×:
   nearest 0.318, bicubic 0.313, **ESPCN 0.292**. The expensive learned network
   buys ~2 accuracy points over bicubic. EDSR at 2× (0.455) barely beats
   nearest 2× (0.494) — a *better* model at the *wrong scale* does not help.

3. **SR does not introduce new hallucinations; it reduces existing ones.**
   Confusable-character mismatches fall monotonically with scale (61 → 39 → 23
   across 2×/3×/4× ESPCN). The confusions are the same class as the baseline
   (`0`→`8`, `;`→`.`, `#`→`//`, `_`→space), just fewer.

4. **At 7.5 px em, SR is neutral** (baseline 0.260 vs ESPCN 3× 0.260): once the
   2× baseline already reaches ~15 px, extra SR buys nothing.

**Final decision: PROMISING** (§12) — but the actionable lever is **3×
upscaling**, not a learned SR model.

---

## 2. Method / Model / Settings

- **Method:** OpenCV `dnn_superres` (local, freely available, CPU-only).
- **Models:** ESPCN (simplest, ~100 KB) at 2×/3×/4×; EDSR (~38 MB) at 2× as a
  "stronger model" reference. Interpolation controls: nearest (the current
  production upscaler) and bicubic at 2×/3×.
- **Settings:** default pipeline crop (production detector bbox + 16 px pad,
  clamped) → single upscaler → model, sent unchanged (`--no-crop`). No prompt,
  no model, no consensus, no temporal changes.

## 3. Source Frames

- **Synthetic (known ground truth):** Experiment 08's MQL5 source rendered at
  **5.38 px em** (the real video median) and **7.5 px em** (Experiment 09's
  "steep" point).
- **Real (no ground truth):** three representative Experiment 10 code frames —
  t=222 (5.38 px), t=1222 (7.69 px, largest), t=1045 (5.38 px).

## 4. Baseline

Original crop → current **2× nearest-neighbour** upscale → OCR. At 5.38 px em:
**CER 0.494, char accuracy 0.506, line-exact 0.144, identifier 0.254.**

## 5. SR Output

ESPCN/EDSR upsampling of the identical crop succeeded for all sources
(e.g. 185×799 → 555×2397 at 3×). Outputs are deterministic; no failures.

## 6. OCR Results & Accuracy Metrics (synthetic, cleaned vs ground truth)

| em | method | CER | char acc | line-exact | ident |
| ---: | --- | ---: | ---: | ---: | ---: |
| 5.38 | nearest_2x (baseline) | 0.494 | 0.506 | 0.144 | 0.254 |
| 5.38 | bicubic_2x | — (timeout) | — | — | — |
| 5.38 | espcn_2x | 0.435 | 0.565 | 0.198 | 0.390 |
| 5.38 | edsr_2x | 0.455 | 0.545 | 0.198 | 0.373 |
| 5.38 | **nearest_3x** | 0.318 | 0.682 | 0.117 | 0.466 |
| 5.38 | **bicubic_3x** | 0.313 | 0.687 | 0.234 | 0.610 |
| 5.38 | **espcn_3x** | **0.292** | **0.708** | 0.234 | 0.568 |
| 5.38 | espcn_4x | 0.326 | 0.674 | 0.171 | 0.475 |
| 7.5 | nearest_2x (baseline) | 0.260 | 0.740 | 0.243 | 0.669 |
| 7.5 | bicubic_2x | 0.278 | 0.722 | 0.171 | 0.661 |
| 7.5 | espcn_2x | 0.316 | 0.684 | 0.117 | 0.593 |
| 7.5 | espcn_3x | 0.260 | 0.740 | 0.351 | 0.585 |
| 7.5 | espcn_4x | 0.274 | 0.726 | 0.315 | 0.636 |
| 7.5 | edsr_2x | 0.261 | 0.739 | 0.225 | 0.729 |

Reading: the large jump is **2× → 3×** (0.494 → ~0.31), and within 3× the
learned model adds a further small step (bicubic 0.313 → ESPCN 0.292).

## 7. Identifier Results

At 5.38 px, identifier accuracy moves **0.254 → 0.568** at ESPCN 3× (bicubic 3×
is 0.610). At 7.5 px identifiers are already ~0.67 and SR is neutral.

## 8. Hallucination Test

Confusable-character mismatch counts (synthetic 5.38 px):

| method | mismatches |
| --- | ---: |
| nearest_2x | 61 |
| espcn_2x | 59 |
| espcn_3x | 39 |
| espcn_4x | 23 |

Representative confusions (same class as baseline, not new): `0`→`8`, `;`→`.`,
`#`→`//`, `_`→space, `:`→`1`, `::`→`it`, `mql5`→`u1`. SR at higher scale
**reduces** these; it does not introduce visually-convincing-but-wrong glyphs
beyond what the baseline already produces.

## 9. Real-Video Frames

No ground truth, so only relative comparison is possible; the real-frame
transcriptions are short and heavily hallucinated at 5.4 px (raw 56–836 chars),
and the production client's non-determinism (see Experiment 12 §9) makes the
relative CER (0.3–5.4 vs baseline) uninformative. Real-video validation of SR
is therefore **inconclusive**; the PROMISING call rests on the controlled
synthetic result.

## 10. Runtime

| Step | Cost |
| --- | --- |
| ESPCN upscale (per image) | ~1 s |
| EDSR upscale (per image) | ~2–3 min (CPU) |
| nearest/bicubic upscale | milliseconds |
| OCR, synthetic render | 80–115 s/image |
| OCR, real frame | 20–36 s/image |
| Full SR sweep (30 OCR requests) | ~35 min (incl. 2 × 5-min timeouts) |

## 11. Memory Requirements

ESPCN model ~100 KB; EDSR ~38 MB; vision model working set ~1.9 GB (unchanged).
ESPCN adds negligible memory/runtime and is the practical choice; EDSR's CPU
cost is not justified by its ~2-point accuracy edge.

## 12. Final Decision

**PROMISING.**

Super-resolution (specifically 3× ESPCN) meaningfully improves OCR fidelity at
the real 360p character size — CER 0.494 → 0.292, character accuracy 50.6% →
70.8% — without introducing new hallucinations. The critical caveat is
**mechanism**: most of the gain comes from the *scale* (3× upscaling pushes the
5.4 px glyphs past the ~15 px viability threshold), with the learned network
contributing only ~2 accuracy points over plain bicubic 3×.

## 13. Next Experiment

**Recommendation (one only): evaluate a 3× upscale in the production
preprocessing step.**

The current pipeline upscales 2× (nearest), which leaves 5.4 px → ~10.8 px em,
still below the ~12.5 px warning line. A controlled A/B of the existing 2×
nearest vs 3× (bicubic, and ESPCN as a cheap optional refinement) on the
production pipeline — measured with the same CER/identifier metrics against the
known ground-truth source — would convert this synthetic finding into a
production decision at negligible cost. This is a preprocessing scale change,
not a new model, and does not depend on the blocked YouTube acquisition.

---

## Appendix — reproducibility

Local (gitignored) tooling under `experiments/13-super-resolution/`:

- `sr.py` — renders synthetic sources + crops real frames (production bbox) +
  generates nearest/bicubic/ESPCN/EDSR variants → `variants/sr_manifest.json`.
- `run_ocr.py` — unchanged pipeline (`--no-crop`) over each variant.
- `compare.py` — CER/char/identifier/line + hallucination analysis.
- SR models: `datasets/models/sr/*.pb` (OpenCV dnn_superres).

No Go source, no prompt, and no production pipeline were modified.
