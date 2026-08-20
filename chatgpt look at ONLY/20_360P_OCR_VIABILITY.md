# 20 — 360p Real-World OCR Viability

A controlled, single-question **integration** experiment. It is **not** an OCR-improvement
experiment, **not** a cropper experiment, **not** a prompt experiment, and **not** another
acquisition experiment. It answers exactly one question:

> Can the **existing production OCR pipeline**, unchanged, extract useful MQL5 source code
> from real-world frames of the **640 × 360** source we can reliably obtain?

Branch: `experiment/07-360p-ocr-viability` (starts from `main` `5dbb282`). No merge. `main`
is untouched. The OCR pipeline is untouched (the only tracked change on this branch is a
`.gitignore` entry for local artifacts).

---

## 1. Objective

Experiments 05 and 06 established that free, local, anonymous acquisition tops out at
**360p** (`datasets/youtube/h8lZCEpiFOI/source/video.mp4`), and that every exercised path
to 720p/1080p was blocked. Experiment 06 ended with the explicit deferral:

> "The decision to invest in high-res acquisition should be deferred until an OCR experiment
> shows 360p+upscale is genuinely the bottleneck."

This experiment is that experiment. It measures the **current baseline honestly**: feed a
small, representative sample of real 360p frames through the unchanged pipeline and determine
**whether the resolution problem is actually the bottleneck** — or whether the pipeline
already does something useful with 360p.

The hypothesis is deliberately neutral: *640 × 360 may or may not be sufficient. Measure it.*

---

## 2. Source

| Field | Value |
| --- | --- |
| Video ID | `h8lZCEpiFOI` |
| Title | "Moving Average Crossover EA mql5 Programming" |
| Resolution | **640 × 360** (360p) |
| Container / codec | mp4 / H.264 |
| Frame rate | 25 fps |
| Duration | 2372.56 s (~39.5 min) |
| Total frames | 59,314 |
| File | `datasets/youtube/h8lZCEpiFOI/source/video.mp4` (65,530,050 bytes) |

Re-verified during this experiment with `ffprobe`: `width=640, height=360`, `r_frame_rate=25/1`,
`duration=2372.56`. This is the same file Experiment 05 acquired and Experiment 06 re-verified;
no re-download was attempted (source-quality is frozen for this experiment).

The video is a screen-recording tutorial. Its real content alternates between the MetaTrader 5
terminal UI (charts, Navigator/Toolbox panels, trade history), a code editor showing the EA
source, and transitions. This is exactly the mixed real-world distribution the experiment
wanted to sample.

---

## 3. Sample Strategy

- **Tool**: `ffmpeg` frame extraction (`-ss <t> -i video.mp4 -frames:v 1 -q:v 2`), PNG output at
  the native 640×360.
- **Count**: **20 frames** (within the 15–30 guidance; 20 gives broad coverage while keeping CPU
  inference practical).
- **Selection**: evenly spaced across **2%–98% of the duration**:

  `t_i = 0.02·D + 0.96·D · (i / 19)`, `i = 0..19`, `D = 2372.56 s`

  → **47.45 s to 2325.11 s**, i.e. one frame roughly every **~120 s (2 min)**.

  This spreads the sample over the beginning, early coding, middle, late coding and end without
  clustering around any single timestamp, and deliberately **does not** assume any given
  timestamp contains code.

- **Reproducibility**: the exact timestamps are recorded in
  `experiments/07-360p-ocr-viability/sample.json` (local, not committed) and listed in the
  results table below.

No frame was discarded based on its content. All 20 extracted frames were kept and passed
through the pipeline unchanged.

---

## 4. Pipeline Configuration

**The production pipeline was used unchanged.** The branch starts from `main` `5dbb282` and
contains **no** changes to any Go source, configuration, or the pipeline — verified with
`git diff main` (only `.gitignore` differs).

The production invocation (defaults in `cmd/extract/main.go`):

```
extract --image <frame.png>
```

| Stage | Production value |
| --- | --- |
| Source frame | 640 × 360 PNG (native, no resizing) |
| Automatic crop | enabled (`internal/preprocess`, Otsu + gutter detection) |
| Crop padding | 16 px (default) |
| Upscale | **2×** nearest-neighbour (default) |
| Preprocessing | **none** (default) |
| Model | MiniCPM-V 4.6, **Q4_K_M** (`MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf`) |
| Server | `llama-server` v10144 (`d73c1d6b2`), `--reasoning off --host 127.0.0.1 --port 8080` |
| Request timeout | 5 m (default `VISION_TIMEOUT`) |
| Cleanup | deterministic `internal/vision` cleanup (unchanged) |
| Parser | deterministic `internal/extract` (unchanged) |

Two **capture-only** flags were added per frame — `--raw-out` (saves the model's unmodified
response) and `--debug-crop` (saves the exact bytes sent to the model). Neither alters the
pipeline; they only record its inputs/outputs for analysis. No `--no-crop`, `--scale`,
`--preprocess`, or `--pad` overrides were used.

---

## 5. Results

`Crop` shows the detected region (`WxH` before padding/scale) — every frame cropped
successfully (no fallbacks). `OCR` is the raw-response character count / outcome. `Parser`
lists the records the deterministic parser accepted. `Assessment` applies only to code frames.

| Frame | Time | Category | Crop (WxH) | OCR | Parser | Assessment |
| --- | --- | --- | --- | --- | --- | --- |
| 001 | 00:47.45 | OTHER (terminal UI) | 471×329 | 261 ch | — | non-code |
| 002 | 02:47.33 | CODE | 110×323 | 354 ch | **3 `property`** | **GOOD** |
| 003 | 04:47.20 | OTHER (panel UI) | 96×345 | 253 ch | — | non-code |
| 004 | 06:47.08 | CODE | 199×337 | 550 ch | — (`#`→`@`) | PARTIAL |
| 005 | 08:46.96 | CODE | 216×337 | 399 ch | — | PARTIAL |
| 006 | 10:46.83 | CODE | 147×322 | 545 ch | — | PARTIAL |
| 007 | 12:46.71 | CODE | 160×322 | 484 ch | — | PARTIAL |
| 008 | 14:46.59 | CODE | 247×322 | 416 ch | — | PARTIAL |
| 009 | 16:46.46 | CODE | 211×322 | 512 ch | — | PARTIAL |
| 010 | 18:46.34 | UNKNOWN (timeout) | 213×322 | 0 ch | — | FAILED |
| 011 | 20:46.22 | OTHER (chart UI) | 478×327 | 463 ch | — | non-code |
| 012 | 22:46.10 | TRANSITION | 296×335 | 15 ch | — | non-code |
| 013 | 24:45.97 | CODE | 186×322 | 581 ch | — | PARTIAL |
| 014 | 26:45.85 | CODE | 119×148 | 190 ch | — | FAILED |
| 015 | 28:45.73 | CODE | 247×288 | 714 ch | — | PARTIAL |
| 016 | 30:45.60 | CODE | 182×337 | 412 ch | **1 `include`** | **GOOD** |
| 017 | 32:45.48 | OTHER (trade history) | 429×325 | 222 ch | — | non-code |
| 018 | 34:45.36 | CODE | 149×306 | 781 ch | — | PARTIAL |
| 019 | 36:45.23 | CODE | 325×194 | 653 ch | — | PARTIAL |
| 020 | 38:45.11 | OTHER (chart UI) | 370×105 | 417 ch | — | non-code |

The two correct extractions (verbatim parser output):

```
# frame_002
property	copyright	"Copyright 2022"
property	link	"https://www.tm."
property	version	"1.00"

# frame_016
include	system	Trade/Trade.mqh
```

---

## 6. Summary

| Metric | Value |
| --- | ---: |
| Total sampled frames | 20 |
| Code frames | 13 |
| Non-code frames (UI / transition) | 6 |
| Unknown (timeout, no output) | 1 |
| Successful code extractions | **2** |
| Partial code extractions (recognizable code, 0 records) | 10 |
| Failed code extractions | 1 |
| **Success rate over code frames** | **2 / 13 = 15.4%** |
| Non-code false positives | **0** |
| Crop fallbacks | **0** |

This is evidence for an engineering decision, not a benchmark — the sample is intentionally
small. The pattern across the 13 code frames is consistent, however: **two frames extracted
correct records; the other eleven produced recognizably-MQL5 text whose directives the strict
parser correctly rejected.**

---

## 7. Failure Analysis

The pipeline was inspected stage-by-stage to locate the **earliest** failure per failed code frame.

| Stage | Verdict | Evidence |
| --- | --- | --- |
| Source quality (360p) | **Not the earliest failure** | The model read the code's structure and most words correctly (`int fastHandle;`, `if(fastHandle == INVALID_HANDLE)`, `CopyBuffer`, `trade.PositionOpen`, `ORDER_TYPE_BUY`, `#include <Trade/Trade.mqh>`). Information survives 360p + 2× upscale. |
| Crop | **Not a failure** | 0/20 fallbacks. Detected regions were passed on in every frame. (One code frame, 014, had a small 119×148 crop — a possible crop-accuracy issue, but the dominant failure is elsewhere.) |
| **OCR (transcription fidelity)** | **Earliest and dominant failure** | Character-level mangling, especially the one character the parser requires: **`#` is read as `@`** (frame 004: `#property` → `@property`), plus identifier noise (`SMA`→`sm`, `SYMBOL`→`Symbol`, `IsLongPeriod`→`IsUplopederor`, `fastHandle`→`fasthandile`). |
| Cleanup / parser | **Correct, not a failure** | The parser rejected every mangled line and produced **zero false positives** across all 20 frames. It is strict — which is why `@property` yields no record. |

The concrete failure chain, illustrated by the clearest case (**frame 004**, 06:47):

```
SOURCE READABLE            (the #property block is on screen and legible)
   ↓
CROP CORRECT               (region detected, 2× upscaled, sent to the model)
   ↓
OCR FAILURE                (#property → @property; "input int" → "input int ...", etc.)
   ↓
PARSER (correctly) silent  (0 records — @property is not #property)
```

Two additional, distinct failure modes were observed:

1. **Runaway generation → timeout.** Two frames (001, 010) triggered non-terminating model
   generation that exhausted the 5-minute client timeout
   (`vision: request timed out after 5m0s: context deadline exceeded`). This is the pipeline's
   run-to-run non-determinism: the same frame 001 that timed out here had completed in ~21 s in
   an earlier smoke run on the identical input.
2. **Fragmentary output.** Frame 014 returned only fragments (`fast moving average'); die,0,0,…`),
   consistent with both a small crop and the model's known fidelity limits.

The single most important finding: **`#property`/`#include` depend on exactly one character, and
that character is the one the model most reliably corrupts.** This matches the previously
documented MiniCPM-V limitation (`09_MODEL_ACCURACY.md`), now confirmed on real 360p video —
so it is a **model-fidelity** property, not obviously a resolution artifact.

---

## 8. 360p Assessment

**Q1 — Is 640 × 360 sufficient for the existing pipeline to extract useful MQL5 code from at
least some real-world frames?**

**Yes.** Two of the thirteen code frames produced exactly correct parser output (frame 002: three
`#property` lines; frame 016: `#include <Trade/Trade.mqh>`). The pipeline *can* make useful use
of 360p.

**Q2 — Is 640 × 360 sufficiently reliable that we should continue developing the video pipeline
around it?**

**No.** The success rate over code frames is 15.4% (2/13), with 10 partial and 1 failed, plus a
10% runaway-timeout rate. That is not a foundation to build the video pipeline on.

These are different questions, and the answers point in different directions: 360p is *not
categorically insufficient* (information survives; crop works; 2 frames extract cleanly), but
the *pipeline as a whole* is not reliable at 360p. The failure analysis shows the bottleneck is
**OCR transcription fidelity (the `#`→`@` class of errors), not source resolution** — so the
resolution question this experiment set out to answer is answered only partially.

---

## 9. Recommendation

**INCONCLUSIVE.**

The experiment conclusively shows the current pipeline is **not reliable** on 360p (15.4%),
and it conclusively shows **where** it fails — OCR character fidelity, not crop and not a
missing code region. But it cannot attribute that failure to *resolution*: the same `#`-mangling
is documented on clean, high-resolution screenshots (`09_MODEL_ACCURACY.md`), and the model read
most of the 360p code correctly. The evidence therefore does **not** support "360p clearly
destroys the information" (which would argue HIGHER RESOLUTION REQUIRED), and it does **not**
support CONTINUE WITH 360P (too unreliable). The single-resolution, single-model design cannot
separate "resolution" from "model fidelity", so the resolution question remains open — with a
strong signal that **resolution is probably not the real bottleneck**.

Concretely: the expensive work Experiment 06 could not complete (PO-token / cookies / 720p+
acquisition) is very likely **not** the thing blocking this project. The blocking problem is the
transcription model's fidelity on directive characters.

---

## 10. Next Step

Recommend the **next experiment only** (not implemented here):

> A controlled, single-variable **OCR transcription-fidelity** experiment that isolates the
> `#`→`@` failure: present the *same* `#property` / `#include` lines to the unchanged pipeline at
> increasing effective resolutions (and/or compare against a known-good transcription) to
> determine whether the corruption is a function of input resolution or a fixed property of the
> MiniCPM-V 4.6 Q4_K_M transcription stage.

This directly tests the hypothesis raised by this experiment — that the bottleneck is OCR
fidelity, not source resolution — and tells us whether to invest in a better transcription
stage rather than in YouTube high-resolution acquisition.

**Stop.** No full-video processing, no frame filtering, no dataset generation at scale, no
pipeline optimisation, no resolution acquisition work.
