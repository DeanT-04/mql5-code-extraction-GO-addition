# 27 — Production 3× Upscale Validation (Experiment 14)

**Branch:** `experiment/14-production-3x-upscale-validation` (from `main`, isolated — not merged)
**Status:** complete (controlled benchmark + real-video qualitative check, model available)
**One-line answer:** on the full seven-character-height production-path benchmark, **3× upscaling
does NOT deliver the ≥5-point character-accuracy improvement that Experiment 13's synthetic
single-point test suggested** (best 3× config gains ≈ 1 point on the full benchmark); 3× bicubic
does improve identifier accuracy by **+7.3 points**, and 3× shows real per-height gains at 5 /
12.5 / 15 px, but the results are noisy under the model's run-to-run non-determinism.
**Final decision: 3× IS PROMISING BUT REQUIRES ANOTHER CONTROLLED TEST.**

---

## 1. Executive Summary

Experiment 13 (synthetic, 5.38 px em only) suggested 3× upscaling moves 360p code across the
~15 px viability threshold, cutting CER roughly 0.49 → 0.29. Experiment 14 re-tests that claim
through the **actual production path** (auto-crop → tested upscale → unchanged MiniCPM-V 4.6
Q4_K_M pipeline → cleanup → parser) on the **full controlled benchmark** used by Experiment 09
(seven character heights: 20 / 15 / 12.5 / 10 / 7.5 / 5 / 2.5 px), plus a 10-frame real-video
qualitative check.

**The headline result is negative for the primary hypothesis.** Over the whole benchmark, the
best 3× configuration (bicubic) improves character accuracy by only **+0.95 points** (62.50 % →
63.45 %) and ESPCN **does not improve it at all** (−0.05). Neither meets the pre-registered
≥5-point primary bar. Identifier accuracy does improve meaningfully for 3× bicubic
(**+7.26 points**, 54.48 % → 61.74 %), which meets the secondary bar, and per-height character
accuracy improves at 5 px (+12.0), 12.5 px (+14.1) and 15 px (nearest/ESPCN +11.8 to +13.5) —
but those gains are diluted across the full benchmark and, in places, contradicted by single-run
outliers (e.g. bicubic regresses to 0.49 at 10 px), consistent with the model's documented
run-to-run non-determinism.

**Why the contradiction with Experiment 13?** (a) Exp 13 tested only the 5.38 px and 7.5 px
conditions; the full benchmark includes conditions where 2× already works, diluting the aggregate.
(b) Exp 13 did not run through the production crop; Exp 14 does, which clips the right edge of
every line (~46 visible chars), a constant offset across configurations. (c) A single run of a
non-deterministic model carries large noise — the identical 2× configuration at 15 px scored
0.852 in Exp 09 but 0.723 here (≈13-point swing on the *same* configuration), so single-run
deltas below ~5 points are not trustworthy either way.

**Bottom line:** 3× is promising — the identifier result is consistent, and several per-height
character gains are large — but the controlled full-benchmark character-accuracy criterion fails,
and the noise floor is too high to justify changing the production baseline on this single run.

---

## 2. Experiment Objective

Exactly one question:

> **Does a 3× upscale provide a repeatable and meaningful improvement over the current 2× upscale
> when run through the actual production OCR pipeline?**

Controlled comparison of exactly four configurations on the same images, same crops, same prompt,
same model, same inference parameters, same cleanup, same parser — the **only** variable is the
upscale method / scale.

---

## 3. Branch / Commit

| Item | Value |
| --- | --- |
| Branch | `experiment/14-production-3x-upscale-validation` |
| Starting commit | `5dbb282830a86784e6610402b9d1923b255bf610` (`main` HEAD at branch creation; `main` == `origin/main`, clean tree) |
| Final commit | *(recorded at push)* |
| Parent | `main` only — not branched from experiment/11, /12 or /13 |
| Merge | **None** — branch is isolated and left unmerged for the project owner |

`main` was verified untouched at the end (`git status`: only the experiment branch exists, no
changes to `main`). The only tracked change on this branch is a `.gitignore` addition
(`datasets/`, `experiments/`), the same pattern every previous experiment branch used.

---

## 4. Baseline Configuration

Everything below is the unmodified production pipeline; the experiment invokes the same components
and only swaps the upscale stage.

| Stage | Value (unchanged) |
| --- | --- |
| Crop | `internal/preprocess` auto-detect + crop, enabled, default 16 px padding (production `preprocess.Process`) |
| Upscale (A) | **2× nearest-neighbour** — the exact production upscaler (`preprocess.Scale`, `DefaultScale = 2`) |
| Enhancement | none (default) |
| Prompt | `internal/vision/prompt.go` `transcriptionPrompt` — **982 chars, SHA-256 `de9c7c982e398c4ab573d1fd81584f93096862b4d3963de63a278d1d4040776e`** (unchanged, locked) |
| Model | MiniCPM-V 4.6 **Q4_K_M** (`datasets/models/MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf`), served by `llama-server` on `127.0.0.1:8080` (already running; `--reasoning off` per Exp 12/13) |
| Model context | n_ctx 262144 (server default) |
| Inference params | `temperature: 0`, `stream: false` — **NOTE:** the Go client marshals `temperature` with `omitempty`, so `0` is omitted from the request body and the server applies its own default. This is the current production behaviour and was **documented, not fixed**, per the experiment brief. No `top_p` / `top_k` / repetition / seed / max-tokens are set by production. |
| Cleanup | deterministic `internal/vision.Clean` (fence/wrapper/gutter stripping) |
| Parser | deterministic `internal/extract` (Properties / Includes) |
| Comparison | established Experiments 08/09/13 methodology (character-level Levenshtein with sub/del/ins backtrace, exact-line matching, identifier exact-match), reimplemented for speed with numpy but verified byte-identical against the reference DP |

---

## 5. Dataset

**Benchmark (primary, controlled):** the exact Experiment 09 dataset was reused — no new synthetic
source, no ground-truth changes.

| Item | Value |
| --- | --- |
| Source images | `experiments/09-minimum-viable-character-resolution/variants/{r20,r15,r12p5,r10,r7p5,r5,r2p5}.png` — seven LANCZOS downscales of the byte-identical Experiment 08 master (686×2966, Consolas 20 px em) |
| Character-height categories | 20 / 15 / 12.5 / 10 / 7.5 / 5 / 2.5 px (font em) — all seven present |
| Ground truth | `experiments/08-ocr-character-fidelity/ground_truth.txt` — 111 lines, 2,956 chars, 118 identifiers; copied byte-identical into the experiment (`analysis/ground_truth.txt`) |
| Image count | 7 benchmark images × 4 configurations = 28 OCR runs |
| Crop | Production detector re-run per image; **all 7 crop regions reproduce Experiment 09's recorded detector output exactly** (e.g. r20 region 502×2851 → 534×2883 with padding), confirming the same-crop invariant |

**Real-video (qualitative only):** 10 CODE frames at 360p from the same target video
(`https://youtu.be/h8lZCEpiFOI?si=X_NiJF9xItGhGteX`), frames from the Experiment 10 sample
(`experiments/10-real-video-character-resolution/frames/360p/`). Fixed predetermined selection,
3 early / 4 middle / 3 late by position within each third of the sample (first / middle / last
CODE frame), **not** chosen by OCR quality:

early: `t=163, t=457, t=810` · middle: `t=869, t=1045, t=1222, t=1516` · late: `t=1634, t=1987, t=2222`

Crops use the Experiment 10 production-detector regions (`regions.json`) + 16 px padding, exactly
as Experiment 13 did. **No ground truth exists for these frames → qualitative only.**

---

## 6. Configurations

All four configurations upscale the **byte-identical shared crop** of each source (same crop
coordinates by construction — one crop per source, produced once by the production detector).

| Config | Scale | Method | Implementation |
| --- | --- | --- | --- |
| **A** — current baseline | 2× | nearest-neighbour | exact production upscaler: Go `preprocess.Scale` via the experiment's `prep` helper |
| **B** | 3× | nearest-neighbour | same production `preprocess.Scale` at factor 3 |
| **C** | 3× | bicubic | OpenCV `cv2.resize(INTER_CUBIC)` |
| **D** | 3× | ESPCN | OpenCV `dnn_superres` + `ESPCN_x3.pb` — the exact Experiment 13 method, reproduced from the local Exp 13 implementation |

The 3× factor is applied to the same cropped region as 2× (measured, not assumed — see §11).
Dimensions verified for every source: crop `W×H` → A `2W×2H`, B/C/D `3W×3H`.

No other processing was added: no sharpening, denoising, contrast, grayscale, thresholding,
padding or crop changes.

**Run order:** A → B → C → D per source (kept for reporting consistency; benchmark sources ran
before real frames). Not re-ordered based on results.

---

## 7. Overall Results

Primary metrics are the **cleaned** transcription (production cleanup) against the **full**
ground truth, aggregated by summing edit distances / matches over the 7 benchmark images
(identical GT per image, so each condition weighs equally). The crop clips the right edge of each
line (~46 visible chars — the same constant for every configuration), so deltas are unaffected by
the choice of comparison target; the crop-visible target is also reported.

| Configuration | Char Accuracy | CER | Identifier Accuracy | Exact-Line Accuracy | OCR time (7 imgs) |
| --- | ---: | ---: | ---: | ---: | ---: |
| **A — 2× nearest (baseline)** | **0.6250** | 0.3750 | **0.5448** | 0.2819 | 350.4 s |
| B — 3× nearest | 0.6266 | 0.3734 | 0.5799 | 0.2574 | 380.1 s |
| **C — 3× bicubic** | **0.6345** | 0.3655 | **0.6174** | **0.3012** | 395.1 s |
| D — 3× ESPCN | 0.6245 | 0.3755 | 0.5823 | 0.2921 | 386.3 s |

**Deltas vs baseline (full target):**

| Config | Δ Char Accuracy | Δ Identifier Accuracy | Δ Exact-Line |
| --- | ---: | ---: | ---: |
| B — 3× nearest | +0.16 pp | +3.51 pp | −2.45 pp |
| C — 3× bicubic | **+0.95 pp** | **+7.26 pp** | +1.93 pp |
| D — 3× ESPCN | −0.05 pp | +3.75 pp | +1.02 pp |

**Crop-visible target** (Exp 09 convention, 46 chars/line): A 0.6225 / 0.5391,
B 0.6188 / 0.5689, C 0.6290 / 0.6037, D 0.6205 / 0.5764 (char acc / ident) — same ordering and
deltas, so the conclusion does not depend on the target.

**Secondary diagnostic — parser output** (5 `#property` + 1 `#include` in the ground truth; a
correct parse of incorrect text is not correctness): A recovered 5/1 at 20 px (values corrupted),
C recovered 5/1 at 20, 12.5, 10 and 7.5 px; B at 20, 15, 10 px; D at 20, 15, 10 px. Below 5 px no
configuration recovers any property. Parser success was **not** used as an accuracy metric, per
the brief.

---

## 8. Results by Character Height

Cleaned vs full ground truth. Format per cell: **char accuracy / identifier accuracy** (CER /
line-exact available in `analysis/comparison.json`).

| Height | A (2× nearest) | B (3× nearest) | C (3× bicubic) | D (3× ESPCN) |
| --- | ---: | ---: | ---: | ---: |
| 20 px | 0.826 / 0.814 | 0.826 / 0.839 | 0.802 / **0.873** | 0.827 / 0.831 |
| 15 px | 0.723 / 0.593 | **0.859** / **0.848** | 0.755 / 0.652 | 0.841 / 0.831 |
| 12.5 px | 0.684 / 0.627 | 0.697 / 0.636 | **0.825** / **0.839** | 0.692 / 0.619 |
| 10 px | **0.824** / 0.805 | 0.814 / 0.814 | 0.492 / 0.678 | 0.782 / 0.763 |
| 7.5 px | 0.755 / 0.678 | 0.681 / 0.568 | **0.813** / **0.805** | 0.572 / 0.576 |
| 5 px | 0.484 / 0.297 | 0.454 / 0.347 | **0.604** / 0.449 | 0.586 / 0.458 |
| 2.5 px | 0.079 / 0.000 | 0.055 / 0.009 | 0.152 / 0.025 | 0.072 / 0.000 |

Reading:

- **15 px** — the biggest single gain: B +13.5 and D +11.8 points of character accuracy over A.
  This is notable because 15 px is where production already "works"; it is the condition where the
  Experiment 09 knee sits, and the model's run-to-run variance here is also the largest (see §12).
- **12.5 px and 7.5 px** — bicubic improves both by +14.1 / +5.8 points; ESPCN regresses at
  7.5 px (−18.3), which looks like a single-run outlier (Exp 13 measured ESPCN 3× ≈ neutral at
  7.5 px).
- **5 px** — bicubic +12.0, ESPCN +10.2 — the largest *absolute* 3× gains are here, consistent
  with the Experiment 13 mechanism (crossing the viability threshold). Nearest 3× does not help
  at 5 px (−3.0).
- **10 px** — bicubic collapses to 0.492 (baseline 0.824) in this run; a clear single-run outlier
  that must not be over-read either way.
- **2.5 px** — all configurations remain unusable (0.05–0.15).

Because every cell is a single non-deterministic run, per-height differences below ~5 points
cannot be separated from noise (see §12); the *pattern* (gains at 5/12.5/15 px, especially for
bicubic and ESPCN) is the signal to test further, not any individual cell.

---

## 9. Error Analysis

**Substitution / deletion / insertion totals** (sum over the 7 benchmark images, cleaned vs full GT):

| Config | Substitutions | Deletions | Insertions |
| --- | ---: | ---: | ---: |
| A | 1,137 | 6,273 | 349 |
| B | 1,049 | 6,360 | 318 |
| C | 1,464 | 5,814 | 284 |
| D | 840 | 6,688 | 242 |

Deletions dominate every configuration — two constant sources: the crop's right-edge clipping
(≈46 visible chars/line, identical for all configs) and whole-line loss at low resolution. 3×
configurations trade fewer deletions for more substitutions (bicubic especially: −459 del, +327
sub), i.e. they recover more characters but misread some of the recovered ones.

**Identifier corruption (concrete):** ground truth `int fastHandle = INVALID_HANDLE;` at 12.5 px:

- A: `int fastHandle = INVALID HANDLE;` (underscore lost)
- B: `int fastHandle = INVALID_HANDLE;` (exact)
- C: `int fastHandle = INVALIDHANDLE;` (underscore lost)
- D: `int fastHandle = INVALID_HANDLE;` (exact)

At 5 px the handle lines do not survive in **any** configuration (whole lines dropped or
hallucinated) — the identifiers `fastHandle` / `slowHandle` / `INVALID_HANDLE` appear verbatim in
1/8 sampled identifiers for every config at 5 px.

**Identifier exact-match (118 GT identifiers):** A matches 64/118, B 68/118, C **73/118**, D
68/118. Identifiers missing in **all 7 images** for every config include `FILE_TXT`,
`INIT_PARAMETERS_INCORRECT`, and (for A/D) `SYMBOL_ASK` — long or underscore-heavy names in the
right-clipped or low-resolution zone. 3× does not fix these; it mostly preserves more of the
short/medium identifiers.

**No new hallucination class:** the confusion patterns are the same families Experiment 09/13
documented (`0`→`8`, `_`→space, `#`→`//`, `;`→`.`), not new behaviour introduced by 3×.

---

## 10. Real-Video Qualitative Check

**QUALITATIVE REAL-VIDEO CHECK — 10 frames, no ground truth; NOT formal accuracy measurements.**
Per frame: raw transcription length, `[UNCLEAR]` flag, parser record counts, OCR time, and sent
image dimensions.

| Frame (360p) | cfg A 2× | cfg B 3×n | cfg C 3×bic | cfg D 3×espcn |
| --- | --- | --- | --- | --- |
| t=163 | 328 ch / 0/0 / 20.3 s | 244 / 0/0 / 23.2 | 349 / [UNCLEAR] / 24.3 | 340 / 3/0 / 25.6 |
| t=457 | 582 / 0/0 / 22.1 | 757 / 0/0 / 30.0 | 820 / 0/0 / 30.8 | 621 / 0/0 / 27.1 |
| t=810 | 730 / 0/1 / 24.0 | 726 / 3/0 / 27.6 | 751 / 0/0 / 31.0 | 974 / 0/0 / 35.0 |
| t=869 | 465 / 0/0 / 19.5 | 484 / 0/0 / 29.3 | 472 / 0/0 / 28.8 | 391 / 0/0 / 27.5 |
| t=1045 | 602 / 0/0 / 21.2 | 749 / 0/0 / 24.0 | 658 / 0/0 / 22.4 | 775 / 0/0 / 22.9 |
| t=1222 | 152 / 0/0 / 19.8 | 96 / 0/0 / 24.6 | 420 / 0/0 / 26.6 | 252 / 0/0 / 25.2 |
| t=1516 | 628 / 0/0 / 22.3 | 644 / 0/0 / 26.6 | 628 / 0/0 / 26.8 | 362 / 0/0 / 22.7 |
| t=1634 | 341 / 0/0 / 18.5 | 316 / [UNCLEAR] / 18.8 | 383 / 0/0 / 19.9 | 347 / 0/0 / 19.6 |
| t=1987 | 715 / [UNCLEAR] / 29.9 | 739 / 0/0 / 38.1 | 762 / 0/0 / 38.9 | 760 / 0/0 / 39.9 |
| t=2222 | 678 / 0/0 / 23.4 | 744 / 0/0 / 32.1 | 776 / 0/0 / 31.2 | 845 / 0/0 / 35.6 |

Observations (qualitative): all configs produce short, partially hallucinated transcriptions at
this source quality (96–974 chars for ~15–25 source lines), and the parser recovers essentially
nothing (the only property records produced are 3 on t=163-D and 3 on t=810-B; all other runs 0/0)
— matching Experiment 13's inconclusive real-video behaviour. 3× produces longer raw
transcriptions on most frames (more text recovered), but no config is usable end-to-end on 360p
frames without further work. Raw outputs are preserved under `analysis/ocr/t00xxx_<cfg>/raw.txt`
for inspection.

---

## 11. Computational Cost

**Upscale generation (per image, largest benchmark crop 534×2883):**

| Config | Cost |
| --- | --- |
| A — 2× nearest (Go production upscaler) | ≈ 0.7 s (includes process start + PNG encode) |
| B — 3× nearest (Go production upscaler) | ≈ 1.4 s |
| C — 3× bicubic | ≈ 0.04 s |
| D — 3× ESPCN (`ESPCN_x3.pb`, 92 KB, CPU) | ≈ 2.0 s |

**OCR (model inference through the production client), benchmark:** mean per image A 50.1 s,
B 54.3 s, C 56.4 s, D 55.2 s (3× is ~5–12 % slower than 2×; the vision encoder dominates, so the
2.25× pixel increase costs far less than linearly). Real frames 18.5–40 s each. **Total OCR wall
time 61.1 min for 68 jobs** (28 benchmark + 40 real), including two 5-minute server timeouts
(retried successfully, see §14/notes).

**Dimensions (measured, not assumed):** every crop `W×H` → A `2W×2H`, B/C/D `3W×3H` (e.g. r20
534×2883 → A 1068×5766, B/C/D 1602×8649). All 68 verified.

**Memory:** ESPCN model ≈ 92 KB (negligible). Vision server working set ≈ **5.1 GB** observed
(private ≈ 13 GB with n_ctx 262144); ESPCN/bicubic add no measurable memory.

**Cost conclusion:** 3× costs ~10 % more OCR time and (for ESPCN) ~2 s/image upscaling. Bicubic
is effectively free computationally.

---

## 12. Regression Analysis

Does 3× degrade the conditions where 2× already suffices (15–20 px)?

| Height | A | B (Δ) | C (Δ) | D (Δ) |
| --- | ---: | ---: | ---: | ---: |
| 15 px | 0.723 | 0.859 (+13.5) | 0.755 (+3.2) | 0.841 (+11.8) |
| 20 px | 0.826 | 0.826 (+0.0) | 0.802 (−2.4) | 0.827 (+0.1) |

No meaningful regression at 15–20 px: B and D are flat-to-better; C loses 2.4 points at 20 px
only. That single cell must be weighed against the noise floor: the **identical** 2× baseline at
15 px scored 0.852 in Experiment 09 and 0.723 in this run (≈13-point swing on the same
configuration), so a 2.4-point single-run difference is not demonstrably a regression. There is
no evidence of a systematic high-resolution sacrifice; the regression rule therefore does **not**
trigger a production-adoption veto, though the 20 px bicubic cell is flagged for the follow-up
test.

**Noise floor (important):** this is a single run of a non-deterministic inference path (the
`temperature=0` value is omitted from the request, so the server default applies — production
behaviour, documented, not fixed). A second full run (≈ +60 min) was judged too expensive for the
available hardware, so per the brief **one full run was performed and this limitation is recorded
explicitly**. Cross-run evidence of the noise: Exp 09 vs this run on the identical A config at
15 px differ by ~13 points; per-height cells within this run swing ±10–18 points between configs
(e.g. r10-C 0.492 vs r10-A 0.824). Deltas below ~5 points are therefore not significant on a
single run; only the largest per-height deltas and the identifier result should be treated as
candidate signals.

---

## 13. Success Criteria

Explicit evaluation of every pre-registered condition (do not move the goalposts):

| # | Criterion | Result |
| --- | --- | --- |
| P1 | 3× bicubic **or** 3× ESPCN improves **character accuracy by ≥ 5 pp** over the 2× baseline on the FULL benchmark | **FAIL** — best (bicubic) is +0.95 pp; ESPCN −0.05 pp |
| P2 | ... and **identifier accuracy improves by ≥ 5 pp** | **PASS** for bicubic (+7.26 pp); FAIL for ESPCN (+3.75 pp) and nearest (+3.51 pp) |
| P3 | ... and the improvement is not caused by sacrificing performance at higher-resolution conditions | **PASS (marginal)** — no systematic 15–20 px regression; bicubic's single −2.4 pp at 20 px is within the documented noise floor |
| — | **PRIMARY SUCCESS (P1 ∧ P2 ∧ P3)** | **FAIL** (P1 fails decisively) |
| S1 | Secondary: character accuracy ≥ 3 pp **OR** identifier accuracy ≥ 5 pp | **PASS for C** (identifier +7.26 pp) → C is **PROMISING BUT NOT YET PRODUCTION-JUSTIFIED**; B and D fail both arms |
| R1 | Regression rule: meaningful 15–20 px regression ⇒ do not recommend | Not triggered (see §12) |
| C1 | Cost rule: prefer 3× bicubic over ESPCN if Δchar < 3 pp AND Δident < 5 pp | **PASS** — bicubic vs ESPCN: +1.0 pp char, +3.5 pp ident, both under thresholds ⇒ **prefer bicubic** |

---

## 14. Final Decision

Exactly one decision, per the evidence:

### **3× IS PROMISING BUT REQUIRES ANOTHER CONTROLLED TEST**

Reasoning, plainly:

1. **The primary claim fails.** The full-benchmark character-accuracy gain of the best 3× method
   is ~1 point, not the ~15–20 points Experiment 13's single-point synthetic test suggested.
   Experiment 14's controlled production-path result therefore **does not authorize changing the
   production baseline to 3×**.
2. **But 3× is not dead.** 3× bicubic improves identifier accuracy by +7.3 points (meets the
   secondary bar), and per-height character gains at 5 px (+12), 12.5 px (+14) and 15 px
   (+12–13) are large and concentrated exactly in the low-resolution zone that motivated the
   experiment.
3. **The run-to-run non-determinism makes the deltas unprovable from one run.** The same
   configuration differs by ~13 points between runs; several per-height cells (r10-C, r7p5-D)
   are implausible outliers. Neither "adopt" nor "keep baseline forever" is defensible on this
   evidence.

Configuration classifications:

| Config | Classification |
| --- | --- |
| A — 2× nearest | **CURRENT BASELINE** (unchanged) |
| B — 3× nearest | **NOT WORTH KEEPING** (no metric meets a bar; line accuracy regresses) |
| C — 3× bicubic | **PROMISING** (identifier ≥ 5 pp; per-height char gains; simplest cheap method) |
| D — 3× ESPCN | **NOT WORTH KEEPING** (no char gain; ident below threshold; adds cost/complexity vs C) |

Per the cost rule, **if** 3× is ever adopted, bicubic is the preferred method over ESPCN.

Production was **not** modified to enact this decision. No merge. No pull request.

**Operational notes:** two of 68 OCR jobs (r2p5-A, t02222-B) hit the production 5-minute server
timeout once and were retried successfully; final metrics use the successful attempts. The
`temperature` omitempty observation and single-run limitation are recorded above for the project
owner.

---

## 15. Recommended Next Experiment

Exactly one (not implemented here):

> **Experiment 15 — determinism-controlled 3× bicubic vs 2× baseline (repeat-run A/B).**
> Run configurations A (2× nearest) and C (3× bicubic) **N ≥ 3 times each** over the same
> seven-image Experiment 09 benchmark with the unchanged production pipeline and this experiment's
> harness, reporting per-condition **median and min–max range** instead of single values. Success
> = C's median character accuracy is ≥ 5 pp above A's median on the full benchmark AND its median
> identifier accuracy is ≥ 5 pp above A's, with no overlap of the ranges at 15–20 px.

That single experiment converts "promising" into either "production candidate" or a rejection,
and it is cheap (~3 × 12 min of OCR, no new data, no new model, no production change).

---

## Appendix — Artifacts & Reproducibility

All experiment code and outputs are local and gitignored (same practice as every previous
experiment; nothing generated is committed):

- **Harness:** `experiments/14-production-3x-upscale-validation/`
  - `prep/main.go` → `prep.exe` — Go helper reusing the **exact** production crop
    (`preprocess.Process`, scale 1) and upscaler (`preprocess.Scale`) for configs A/B.
  - `generate.py` — shared crop per source; produces A/B (Go production upscaler) and C/D
    (cv2 bicubic / ESPCN_x3, the Experiment 13 method) → `analysis/manifest.json`.
  - `run_ocr.py` — runs the production CLI (`bin/extract.exe --no-crop`) over all 68 variants,
    resumable → `analysis/ocr/<key>/{raw,parsed,stderr}.txt`, `ocr_manifest.json`.
  - `compare.py` — metrics (Exp 08/09/13 methodology, numpy-verified) → `analysis/comparison.json`.
- **Key data files:** `analysis/manifest.json` (crop coordinates, dimensions, config metadata),
  `analysis/ocr_manifest.json` (timings, parser counts), `analysis/comparison.json` (all per-image
  and aggregate scores), 68 raw model responses under `analysis/ocr/`.
- **Reproduce:** `python generate.py && python run_ocr.py && python compare.py` (needs the model
  server on 127.0.0.1:8080 and `bin/extract.exe` built).
- **Repository checks (required gate):** gofmt clean, `go vet` clean, `go test` green, `go build`
  clean — run at completion; all existing tests pass, no production code modified
  (see branch diff: `.gitignore` only).

*Generated 2026-08-20; git commit `5dbb282` (main) at branch creation. Final commit recorded on
the branch.*
