# 23 — Real-Video Character Resolution (Experiment 10)

**Branch:** `experiment/10-real-video-character-resolution` (from `main`, isolated — not merged)
**Status:** measurement complete; OCR spot check not run (model unavailable — see §9)
**One-line answer:** at the only genuinely obtainable resolution (360p), the real
target video's code is **median ~5.4 px em** (range 4.6–7.7 px), with **0% of
code frames reaching 10 px**, let alone the ~15 px target. The source would only
reach the viable region at ~1080p, which the current acquisition cannot download.

---

## 1. Executive Summary

Experiment 09 established that the current MiniCPM-V 4.6 pipeline needs
**~15 px em character height** to operate reliably, with a sharp degradation
below ~12.5 px and fundamental failure at ~5 px and under. Experiment 10 tests
that requirement against the real target video (`h8lZCEpiFOI`).

Findings:

1. **Resolution is the bottleneck, and 360p is all we can get.** The video is
   listed at 144p–1080p, but only the progressive **360p** stream is genuinely
   downloadable with the existing local `yt-dlp` tooling. The 480p/720p/1080p
   DASH streams return HTTP 403 / "sign in" / PO-token failures (§4).

2. **At 360p the code is far below the viable threshold.** Across 40 sampled
   frames, 29 contained code. The measured character height was **median
   5.38 px em** (min 4.62, max 7.69), i.e. line height 6–10 px (median 7 px).
   **0% of code frames reached even 10 px em**; 86% fell in the 5–7.4 px band.
   This is the "severe/danger" region of the Experiment 09 curve.

3. **The presentation is a secondary limiter.** The code editor pane occupies
   only ~12–57% of the frame (median ~29%) — the presenter's screen shows the
   editor alongside other content. But this alone does not explain the result:
   the code glyphs are intrinsically ~5 px at 360p.

4. **Projection (clearly labelled as inference, not measurement):** because
   pixels-per-character scale ~linearly with stream resolution for the same
   source, native **1080p (3×) would give ~16 px em** and **720p (2×) ~10.8 px
   em**. So ~1080p — not 720p — is the minimum source resolution that would
   plausibly reach the ~15 px target.

**Final decision:** SOURCE IS NOT VIABLE AT CURRENT ACQUISITION QUALITY (§14).
The video is *conditionally* viable, but only if a ~1080p stream can actually be
obtained — which the current local mechanism cannot do.

---

## 2. Test Video

| Field | Value |
| --- | --- |
| Video ID | `h8lZCEpiFOI` |
| Title | Moving Average Crossover EA mql5 Programming |
| URL | https://youtu.be/h8lZCEpiFOI |
| Duration | 2372.56 s (~39.6 min) |
| Frame rate | 25 fps |
| Container / codec | mp4 / H.264 (AVC) |
| Duration / fps source | `ffprobe` of the downloaded 360p master |

Acquisition method: existing local `yt-dlp` (2026.07.04) — the same mechanism
used by prior experiments. The master file already on disk
(`datasets/youtube/h8lZCEpiFOI/source/video.mp4`) is the progressive 360p stream
(format 18, 640×360, ~62.5 MiB).

---

## 3. Sampling Methodology

- **Number of timestamps:** 40.
- **Temporal distribution:** evenly spaced every ~59 s across the whole video,
  from t=45 s to t=2340 s (avoiding only the first/last few seconds). This
  covers early, middle and later sections and naturally hits coding sections,
  non-coding sections and transitions.
- **Selection:** deterministic arithmetic spacing — no cherry-picking, no
  best-frame selection.
- **Frame extraction:** `ffmpeg -ss <t> -i video.mp4 -frames:v 1` (input seek,
  first frame at/after t). 40/40 frames extracted successfully.
- **CODE / NON-CODE / MIXED classification:** a **coarse, documented proxy**
  (this experiment deliberately does not build an automated classifier). A
  frame is classified by detecting uniform-pitch text-line runs (monospace code
  has exactly uniform line spacing; menus, talking heads, charts do not):
  - **CODE** — ≥ 8 uniform text lines with ≥ 50% uniform gap ratio (a real code block).
  - **MIXED / UNCERTAIN** — a small uniform run (4–7 lines), or code-like text
    alongside other content.
  - **NON-CODE** — no uniform text run (charts, menus, titles, talking head).
  The classification was cross-checked against the production code-region
  detector (§5), which independently confirmed the code region in the CODE/MIXED
  frames and a short heading/other region in the NON-CODE frames.

This is the one place the experiment is weaker than the spec's ideal of
"manual/visual classification": an agent cannot literally view frames, so the
classification is structural (projection + region detection), not human.
Uncertainty is documented in §13.

---

## 4. Resolution Availability

Advertised vs. actually-obtainable (YouTube is the source of truth only when a
stream can actually be decoded into local frames):

| Resolution | Advertised (yt-dlp `-F`) | Actually obtainable |
| --- | --- | --- |
| 144p / 240p | yes | not tested (below scope) |
| **360p** | yes (format 18 progressive, AVC+audio) | **YES — downloaded & decoded** |
| 480p | yes (135 AVC / 244 VP9 / 397 AV1 DASH) | **NO — HTTP 403** |
| 720p | yes (136 AVC / 247 VP9 / 398 AV1 DASH) | **NO — HTTP 403** |
| 1080p | yes (137 AVC / 248 VP9 / 399 AV1 DASH) | **NO — HTTP 403 / "sign in"** |

Acquisition attempts made (all bounded, then abandoned per the spec's
"don't fight YouTube" rule):

- `default` player client (format 134–137): **HTTP 403 Forbidden** at the
  download-data step.
- `tv` client: **"The page needs to be reloaded."**
- `ios` / `android` clients: hang on the local `bgutil-ytdlp-pot-provider`
  PO-token script (the bgutil server is not running).
- `web_safari` / `mweb` / `web_embedded`: format 137 **not available**.
- `web_creator`: **"Please sign in"** (requires cookies/auth).

Root cause: YouTube now requires PO tokens (bot-check) for the DASH video-only
streams; the local PO-token provider server is not operational, and higher
streams are not exposed to the clients that don't need tokens. Per the spec this
is documented and the experiment continues with the genuinely available source.

**Conclusion:** the only usable source is **640×360 (360p)**. The multi-resolution
same-timestamp comparison (§8) therefore could not be performed empirically.

---

## 5. Character-Size Measurements

Full table. Frame dimensions are 640×360. `em` (character height) is derived from
the measured line pitch using the Experiment 09 convention `em = line_height / 1.3`
(Consolas 20 px em ↔ 26 px line advance). `glyph` = median glyph ink extent.
"Code region" = the production detector's region bbox (original-frame pixels);
occupancy = region area / frame area.

| t(s) | Class | em (px) | line_h (px) | glyph (px) | lines | region (W×H) | occupancy |
| ---: | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 45 | MIXED | 6.92 | 9.0 | 7.0 | 4 | 477×329 | 0.68 |
| 104 | NON-CODE | — | — | — | 0 | 10×14 | 0.00 |
| 163 | CODE | 5.38 | 7.0 | 4.0 | 19 | 194×337 | 0.28 |
| 222 | CODE | 5.38 | 7.0 | 4.0 | 24 | 104×335 | 0.15 |
| 280 | MIXED | 6.54 | 8.5 | 5.0 | 4 | 481×328 | 0.69 |
| 339 | CODE | 5.00 | 6.5 | 3.0 | 25 | 190×337 | 0.28 |
| 398 | CODE | 4.62 | 6.0 | 4.0 | 26 | 80×336 | 0.12 |
| 457 | CODE | 5.00 | 6.5 | 5.0 | 26 | 220×337 | 0.32 |
| 516 | CODE | 4.62 | 6.0 | 4.0 | 30 | 223×337 | 0.33 |
| 575 | CODE | 5.38 | 7.0 | 5.0 | 26 | 208×335 | 0.30 |
| 633 | CODE | 5.38 | 7.0 | 4.0 | 22 | 154×322 | 0.22 |
| 692 | CODE | 5.38 | 7.0 | 5.0 | 25 | 151×322 | 0.21 |
| 751 | MIXED | 6.15 | 8.0 | 5.0 | 5 | 139×322 | 0.19 |
| 810 | CODE | 5.38 | 7.0 | 4.0 | 25 | 220×337 | 0.32 |
| 869 | CODE | 5.38 | 7.0 | 5.0 | 19 | 240×322 | 0.34 |
| 928 | CODE | 5.38 | 7.0 | 5.0 | 20 | 247×322 | 0.35 |
| 987 | CODE | 5.38 | 7.0 | 4.5 | 24 | 211×322 | 0.30 |
| 1045 | CODE | 5.38 | 7.0 | 5.0 | 27 | 155×322 | 0.22 |
| 1104 | CODE | 5.38 | 7.0 | 4.0 | 19 | 307×337 | 0.45 |
| 1163 | CODE | 5.38 | 7.0 | 5.0 | 21 | 212×322 | 0.30 |
| 1222 | CODE | 7.69 | 10.0 | 4.0 | 13 | 400×328 | 0.57 |
| 1281 | MIXED | 6.15 | 8.0 | 4.0 | 5 | 472×327 | 0.67 |
| 1340 | NON-CODE | — | — | — | 0 | 302×101 | 0.13 |
| 1398 | NON-CODE | — | — | — | 0 | 297×335 | 0.43 |
| 1457 | CODE | 5.38 | 7.0 | 5.0 | 23 | 212×322 | 0.30 |
| 1516 | CODE | 5.38 | 7.0 | 4.5 | 26 | 217×337 | 0.32 |
| 1575 | MIXED | 5.38 | 7.0 | 6.0 | 10 | 339×240 | 0.35 |
| 1634 | CODE | 5.38 | 7.0 | 5.0 | 23 | 132×328 | 0.19 |
| 1693 | MIXED | 6.92 | 9.0 | 3.0 | 5 | 447×294 | 0.57 |
| 1752 | CODE | 5.38 | 7.0 | 5.0 | 27 | 248×291 | 0.31 |
| 1810 | CODE | 5.38 | 7.0 | 4.0 | 28 | 183×337 | 0.27 |
| 1869 | CODE | 5.00 | 6.5 | 4.0 | 27 | 221×282 | 0.27 |
| 1928 | CODE | 5.38 | 7.0 | 4.5 | 28 | 219×284 | 0.27 |
| 1987 | CODE | 5.38 | 7.0 | 5.0 | 27 | 329×335 | 0.48 |
| 2046 | CODE | 4.62 | 6.0 | 4.0 | 31 | 178×337 | 0.26 |
| 2105 | CODE | 5.38 | 7.0 | 5.0 | 29 | 150×289 | 0.19 |
| 2163 | CODE | 5.38 | 7.0 | 5.0 | 27 | 304×229 | 0.30 |
| 2222 | CODE | 5.38 | 7.0 | 5.0 | 25 | 305×201 | 0.27 |
| 2281 | NON-CODE | — | — | — | 0 | 360×312 | 0.49 |
| 2340 | NON-CODE | — | — | — | 0 | 370×328 | 0.53 |

Method calibration: the same measurement on the Experiment 09 master reproduced
the known sizes exactly — 20 px em → 20.0 (line 26.0), 15 → 15.0/15.4,
12.5 → 12.3, 10 → 10.0, 7.5 → 7.7, 5 → 5.4, 2.5 → 2.3–3.1 (deviations at small
sizes are integer-pixel rounding of the line pitch). The real video's "line
7 px / glyph ~5 px" signature is pixel-for-pixel the same as Experiment 09's
**5 px em** variant.

---

## 6. Distribution

Character-height distribution over the **29 CODE frames** (360p):

| Band | Count | % of CODE frames |
| --- | ---: | ---: |
| ≥ 15 px | 0 | 0.0% |
| 12.5–14.9 px | 0 | 0.0% |
| 10–12.4 px | 0 | 0.0% |
| 7.5–9.9 px | 1 | 3.4% |
| 5–7.4 px | 25 | 86.2% |
| < 5 px | 3 | 10.3% |

| Primary metric | Value |
| --- | --- |
| % CODE frames ≥ 15 px | **0.0%** |
| % CODE frames ≥ 12.5 px | **0.0%** |
| Median em | **5.38 px** |
| Min em | 4.62 px |
| Max em | 7.69 px |
| Median line height | 7.0 px |
| Median glyph extent | 4.5 px |

---

## 7. Screen Layout

- The code is presented in a **MetaEditor-style editor pane** occupying a modest
  fraction of the frame, not full-screen.
- CODE-frame code-region width: **80–400 px (median 212 px)** of the 640 px frame;
  height 201–337 px (median 328 px, i.e. the editor pane spans most of the frame
  height).
- Code-region occupancy of the frame: **12%–57%, median ~29%** (so "code occupies
  ~25–30% of the frame" is the typical case; a minority of frames show a wider
  editor at ~45–57%).
- The presenter's screen shows the editor next to other UI (file tree /
  properties / tool panels), so even a native-resolution capture would only
  devote part of the frame to code — but that is secondary to the absolute
  glyph size, which is small at 360p regardless of layout.

---

## 8. Same-Timestamp Resolution Comparison

**Not performed — higher resolutions are not obtainable** (§4). The spec's
preferred same-timestamp comparison requires actually downloading 360p/480p/720p/
1080p, which the current mechanism cannot do. This relationship was **not**
manufactured.

Instead, a clearly-labelled *projection* (inference, not measurement) is offered,
based on the fact that for the same source video the on-screen glyph size scales
~linearly with stream resolution (the identical assumption Experiment 09's
LANCZOS downscaling used):

| Stream | Linear scale vs 360p | Projected median em |
| --- | ---: | ---: |
| 360p (measured) | 1.0× | **5.4 px** |
| 480p | 1.33× | ~7.2 px |
| 720p | 2.0× | ~10.8 px |
| 1080p | 3.0× | ~16.1 px |

This projection must be verified by actually obtaining the higher streams (see
§15) — it is not a substitute for measurement.

---

## 9. OCR Spot Check

**Not performed.** The spot check requires the unchanged production pipeline with
MiniCPM-V 4.6 Q4_K_M served by `llama-server`. On this machine:

- `llama-server` v10144 is installed (correct version), but **not running**.
- The model files (`MiniCPM-V-4_6-Q4_K_M.gguf` 529 MB + `mmproj-model-f16.gguf`
  1.11 GB) are **not present** on this machine (searched all drives).

Consistent with the spec's "document it and continue" guidance (and the project's
own "the tool never downloads or installs models" policy), the model was not
downloaded and no OCR was run. This is recorded as a limitation, not a finding.

Qualitative read-across from Experiment 09 (which *did* run the identical
pipeline on controlled sources): a 5.4 px em sits on the steep part of the curve
between the 5 px point (43.5% character accuracy) and the 7.5 px point (72.1%),
so the real 360p video would be expected to behave like the "severe/danger"
region — consistent with Experiment 07's observation that 360p OCR was
essentially non-viable. This is an inference, not a new measurement.

---

## 10. Comparison with Experiment 09

| Threshold (Exp 09) | Meaning | Real video (360p) |
| --- | --- | --- |
| ~15 px em | viable region | **0% of frames reach it** (max 7.7 px) |
| ~12.5 px em | danger region | **0% of frames reach it** |
| ~5 px em | severe failure | **median 5.4 px — i.e. the typical code frame sits at the severe boundary** |

The real video's code at 360p is essentially the Experiment 09 "5 px" variant,
with the best frame (7.7 px) only just above it. There is no part of the sampled
video that naturally enters the viable region at 360p.

---

## 11. Engineering Implication

For future video ingestion, the limiting factor is **acquisition resolution**, not
the pipeline and not (primarily) the presentation:

- The current pipeline is already at its experimentally-established knee; it
  does not need changing. The measured problem is that the *input* is too small.
- Future ingestion must **obtain a higher-resolution stream** (target ~1080p);
  at 360p the input is ~3× too small in linear terms.
- Screen occupancy (~29%) is a secondary consideration: even a full-screen code
  crop would not rescue 360p (the glyphs are intrinsically ~5 px), but it *does*
  mean the code region should be cropped tightly before OCR — which the pipeline
  already does.

No production code was changed during this experiment.

---

## 12. Resolution Requirement

Expressed in pixels-per-character first, then translated:

- **Requirement (from Exp 09):** ≥ ~15 px em, warn below ~12.5 px.
- **Measured at 360p:** median 5.4 px em → **2.8× too small**.
- **Projected minimum source resolution:** ~1080p (1920×1080). At 3× linear
  scale it yields ~16 px em, clearing the ~15 px target. **720p (2×) yields only
  ~10.8 px**, which is below both the target and the 12.5 px warning line.

So the answer is **~1080p, not 720p** — *provided* the projection holds and a
1080p stream can actually be acquired. This must be confirmed by measurement
before it is treated as fact.

---

## 13. Limitations

- **Single resolution.** Only 360p was obtainable; the multi-resolution
  comparison and the 1080p "requirement" are projections, not measurements.
- **Classification is a structural proxy, not human visual inspection.** The
  CODE/MIXED/NON-CODE split is heuristic (uniform-line-run + production region
  detector). Boundary frames (the 6 MIXED) carry real uncertainty.
- **Small-size pixel quantisation.** At 5–7 px line pitch, `em = line/1.3` is
  quantised to ~±0.5–1 px (~±10–20%), enough to move a frame between adjacent
  bins but not enough to change the conclusion (everything is far below 15 px).
- **Character height definition.** `em` is derived from line pitch via the
  Experiment 09 Consolas ratio (1.3×). If the video's font has a different
  line-height ratio, the absolute em shifts slightly; the *ordering* relative to
  the 15 px target is unaffected.
- **Font-size / layout variation.** The presenter's font size and zoom vary
  across the video; the sample (40 points) captures the observed range but not
  every layout.
- **Compression effects.** 360p H.264 introduces blur that can merge faint
  strokes; at this size glyph extent may be under-estimated by a pixel or two.
- **OCR spot check not run** (model files/server unavailable) — the accuracy
  read-across in §9 is an inference from Exp 09, not new data.

---

## 14. Final Decision

**SOURCE IS NOT VIABLE AT CURRENT ACQUISITION QUALITY.**

At the only resolution the current local mechanism can actually obtain (360p),
the real video's code is median **5.4 px em** (0% ≥ 15 px, 0% ≥ 12.5 px, 0% ≥
10 px), placing it in the severe/danger region of the Experiment 09 curve.

The source is *conditionally* viable: it exists at 1080p on YouTube and would
project to ~16 px em — but that stream is not currently downloadable, so under
"current acquisition quality" the answer stands as not viable.

---

## 15. Next Experiment

**Recommendation (one only, not implemented here):**

**Acquire a genuine ≥720p (ideally 1080p) stream of `h8lZCEpiFOI`** — resolving
the PO-token/sign-in/403 block that currently prevents downloading the DASH
streams (e.g. by getting the local PO-token provider server running, or using a
signed-in cookie jar) — and re-run this exact same measurement so the
same-timestamp 360p-vs-1080p character-height comparison can be performed for
real, converting the §8/§12 projection into a measurement.

Secondary candidates explicitly *deferred* (do not implement now, per the spec):
automated code-frame classification, automatic frame sampling, and scene
detection — each was observed to be useful during this experiment but is out of
scope until the resolution question is closed.

---

### Appendix — reproducibility

Local (gitignored) tooling and data under `experiments/10-real-video-character-resolution/`:

- `extract.py` — timestamp sampling + ffmpeg frame extraction (40 frames).
- `measure.py` — projection-based line-pitch / em / glyph measurement + classification.
- `region.py` — production-detector code-region bbox cross-check.
- `sample.json`, `measurements.json`, `regions.json`, `frames/` — data.
- Method validated against `experiments/09-.../source_master.png` and its variants.

No Go source, no prompt, no model, and no production pipeline were modified.
