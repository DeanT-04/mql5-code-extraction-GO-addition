# 24 — Temporal OCR Consensus (Experiment 11)

**Branch:** `experiment/11-temporal-ocr-consensus` (from `main`, isolated — not merged)
**Status:** complete (80/80 frames OCR'd; consensus + metrics computed)
**One-line answer:** multiple consecutive 360p frames, OCR'd independently and combined by
simple consensus, do **not** produce a more faithful MQL5 transcription than the best
individual frame. Temporal consensus is a dead end for this source because the per-frame
signal is already **zero** for the identifiers that matter — the errors are systematic
illegibility, not independent noise a vote can average out.

---

## 1. Executive Summary

Experiment 10 established that the real target video at 360p has code at **median ~5.4 px
em** (0% of frames reaching even 10 px, against a ~15 px viable target). Experiment 11 asks
the natural follow-up: can the fact that the source is **video** — many nearby frames of the
*same* content — compensate for that, via simple temporal consensus over independent OCR
outputs?

The answer, measured against exact ground truth, is **no**.

1. **The enabling condition holds.** The production model (MiniCPM-V 4.6 Q4_K_M,
   `temperature=0`) is strongly non-deterministic run-to-run: ten OCR passes over *byte-
   identical* frames produced transcripts from 1915 to 2460 chars, with character accuracy
   spread 0.415–0.505. So the experiment was a fair test — there was plenty of variation for
   consensus to exploit.

2. **But the variation is pure noise, not recoverable signal.** At 5.4 px the model never
   transcribes the domain-critical identifiers correctly in *any* frame. Of the 13
   identifiers the spec names as important (`fastHandle`, `slowHandle`, `INVALID_HANDLE`,
   `ORDER_TYPE_BUY`, `ORDER_TYPE_SELL`, `fastMA`, `slowMA`, `INIT_SUCCEEDED`, `INIT_FAILED`,
   `INIT_PARAMETERS_INCORRECT`, `PRICE_CLOSE`, `MODE_SMA`, `PERIOD_H1`), **12 were never read
   correctly in any of the 20 controlled frames** (the sole exception, `PRICE_CLOSE`, in one
   frame). Majority voting among a dozen equally-wrong readings (`fastTrade`, `fastframe`,
   `_fastdeine`, `fastSteade`, `fasttimee`, …) cannot produce `fastHandle`.

3. **Consensus never beats the best individual frame.** Character accuracy of the majority-
   vote consensus at N=1/3/5/10 frames (0.447 / 0.419 / 0.503 / 0.500 for the identical-
   frame set) never exceeds the best single frame (0.505); at N=3 and N=10 it is clearly
   worse. Line-level and identifier-level consensus fare no better.

4. **The real video behaves the same way.** Across the 6 sampled windows the OCR output is
   extremely unstable: consecutive frames differ by a mean character error rate of 0.28–0.44
   and share essentially **0% identical lines** — again pure model noise, with no correct
   signal to recover.

**Final decision:** NO MEANINGFUL BENEFIT (§12). Temporal redundancy does not compensate for
low per-frame resolution, because the failure is *systematic* (the glyphs are unreadable),
not *stochastic* (independent per-frame noise around a readable answer).

---

## 2. Hypothesis

A single frame may read a token as `fastHand1e`, another as `fastHandle`, another as
`fastHand1e`. If the correct characters survive in several independent OCR outputs, simple
consensus (majority vote) might recover the correct transcription. The experiment tests, with
**no image change and no model change**:

> can multiple consecutive 360p video frames, OCR'd independently, be combined by simple
> consensus to produce a **more faithful** transcription than the **best individual frame**?

The null result is one of the four valid outcomes the spec anticipated (no meaningful
difference), and it is what we found.

---

## 3. Test Video

| Field | Value |
| --- | --- |
| Video ID | `h8lZCEpiFOI` |
| Title | Moving Average Crossover EA mql5 Programming |
| URL | https://youtu.be/h8lZCEpiFOI |
| Duration | 2372.56 s (~39.6 min) |
| Frame rate | 25 fps |
| Resolution | 640×360 (360p) — the only genuinely obtainable stream (Exp 10, §4) |
| Container / codec | mp4 / H.264 (AVC) |
| Source file | `datasets/youtube/h8lZCEpiFOI/source/video.mp4` (already on disk) |

The higher-resolution streams were **not** attempted (out of scope; Exp 10 established they
are not obtainable with the local tooling). The 360p master was used as-is.

---

## 4. Sample Windows

### Real video — 6 stable code windows

Candidate windows were drawn from Experiment 10's CODE-classified timestamps, then screened
for display stability (frames extracted 0.5 s apart over a 4.5 s span; `drift` = max mean
absolute pixel diff vs the first frame, `frac_changed` = fraction of pixels moving by >15
gray levels). Only windows where the same source stays on screen were kept; unstable
(typing/scrolling) timestamps such as t=339, t=633, t=1222, t=1987 were discarded.

| Window | t (s) | Section | drift | frac_changed | # frames |
| --- | ---: | --- | ---: | ---: | ---: |
| W1 | 163 | early | 0.90 | 0.010 | 10 |
| W2 | 692 | early-mid | 0.93 | 0.010 | 10 |
| W3 | 1045 | middle | 0.99 | 0.015 | 10 |
| W4 | 1634 | late | 0.63 | 0.006 | 10 |
| W5 | 2046 | late | 0.93 | 0.010 | 10 |
| W6 | 2222 | late-late | 0.76 | 0.009 | 10 |

Each window contributes **10 frames at 0.5 s spacing** (a 4.5 s span of stable code). All 60
frames entered the production pipeline unchanged.

### Controlled source (exact ground truth) — added per the chosen approach

The real video's exact source is **not recoverable** (the description carries only marketing
links, and at 360p/5.4 px the code is unreadable), so quantitative accuracy cannot be
computed for it without inventing ground truth (which the spec forbids). To answer the
accuracy question, a **controlled source with known ground truth** was added — the same
MQL5 source used by Experiments 08/09 (a moving-average-crossover EA containing the spec's
identifiers), rendered at the real video's measured median **5.4 px em** (scale 0.27 of the
Experiment 08 master, 186×802 px), then turned into two frame sets:

- **`same`** — 10 byte-identical copies. The only variation OCR sees is the model's own
  run-to-run non-determinism.
- **`h264`** — the image encoded as a short H.264 clip (CRF 30) and decoded back to 10
  frames, adding codec noise. Result: max mean abs diff between frames = **0.007/255**, i.e.
  effectively identical — confirming that for *static* code, consecutive video frames are
  near-identical and the real source of variation is the model, not the frames.

Ground truth: **2956 chars, 111 lines, 118 distinct identifiers**.

---

## 5. Baseline (best individual frame)

For each controlled frame set, every one of the 10 OCR transcripts was scored against ground
truth. The baseline is the **best individual frame** (oracle maximum — the spec's "best
individual frame" evaluated against ground truth), plus the fixed first frame (N=1) as the
deterministic no-picking reference.

| Frame set | N=1 (frame 0) char acc | per-frame char acc range | **best single** |
| --- | ---: | ---: | ---: |
| `same` (identical) | 0.447 | 0.415–0.505 | **0.505** |
| `h264` (re-encoded) | 0.445 | 0.261–0.485 | **0.485** |

The wide per-frame spread (e.g. 0.261 to 0.485 in `h264`) is itself a finding: the model's
run-to-run non-determinism is enormous at this resolution. Note the best single frame is an
**oracle** — selecting it requires ground truth, which a real deployment would not have.

---

## 6. Consensus Results

Three simple, deterministic strategies were implemented (no learned model, no image pixels
combined, no external service):

- **A** — best individual frame (baseline, §5).
- **B** — majority vote at character positions, after pairwise Needleman–Wunsch global
  alignment to a median-length reference (ties → reference).
- **C** — line-level majority (align transcripts as sequences of lines, vote per line).
- **D** — identifier consensus (align as sequences of identifier tokens, vote per token).

Character accuracy vs ground truth (strategy B unless noted):

| Frame set | best single | N=1 | N=3 | N=5 | N=10 |
| --- | ---: | ---: | ---: | ---: | ---: |
| `same` | **0.505** | 0.447 | 0.419 | 0.503 | 0.500 |
| `h264` | **0.485** | 0.445 | 0.404 | 0.480 | 0.385 |

Identifier exact-match rate (strategy D) vs best single:

| Frame set | best single | N=5 (D) | N=10 (D) |
| --- | ---: | ---: | ---: |
| `same` | 0.356 | 0.347 | 0.381 |
| `h264` | 0.347 | 0.339 | 0.339 |

In every case the consensus **equals or under-performs** the best individual frame on the
primary metric (character accuracy); the single apparent identifier gain (0.356→0.381 at
N=10) is a +2.5 pt movement on one sub-metric while that strategy's character accuracy is
0.32 — not a faithful transcription.

---

## 7. Metrics

Full metrics for the controlled `same` set (character accuracy / CER / exact-line accuracy /
identifier accuracy; strategy B):

| Condition | char acc | CER | exact-line | ident |
| --- | ---: | ---: | ---: | ---: |
| best single | **0.505** | 0.495 | 0.234 | 0.356 |
| N=1 (frame 0) | 0.447 | 0.553 | 0.189 | 0.339 |
| N=3 (B) | 0.419 | 0.581 | 0.171 | 0.271 |
| N=5 (B) | 0.503 | 0.497 | 0.216 | 0.347 |
| N=10 (B) | 0.500 | 0.500 | 0.189 | 0.381 |

Insertions / deletions / substitutions (N=5 B, `same`): **104 / 896 / 470**. The error budget
is dominated by **deletions and substitutions** (the model silently drops or mangles
characters), with comparatively few insertions — consistent with unreadable glyphs, not
hallucinated extra text. (Ground truth is authoritative; parser success was not used as a
metric — indeed the parser found 0 `#property`/`#include` records in most controlled frames.)

---

## 8. Error Analysis

**Consensus failing to correct errors (the dominant case).** The model never reads the
domain-critical identifiers correctly in any frame, so there is no correct signal for a vote
to recover. `fastHandle` appears as `fastTrade`, `fastframe`, `_fastdeine`, `fastSteade`,
`fasttimee`, `faststepn`, `_fastdne`, … — dozens of wrong variants, zero correct ones. The
N=5 consensus "stabilises" onto one of these wrong readings (`int fasttfaae = SLOM;` for the
ground-truth `int fastHandle = INVALID_HANDLE;`), never onto the correct one.

**Consensus introducing errors.** At N=3 the consensus is *worse* than a single frame
(`same`: 0.419 vs best 0.505; `h264`: 0.404 vs 0.485) — a small sample lets a minority of
bad readings flip majority columns to the wrong character.

**Consensus correcting errors (weak, and only vs the fixed first frame).** The one place
consensus shows any gain is against the *fixed* first frame, not the best frame: N=5
consensus (0.503) beats N=1 (0.447) by +5.6 pt on `same`. That is, consensus recovers a few
common characters that frame 0 happened to get wrong — but it only reaches parity with, and
never exceeds, the best single frame.

**The decisive observation.** The best single frame matched 43 of 118 ground-truth
identifiers — but those 43 are almost all trivial tokens (`int`, `input`, `double`, `bool`,
`return`, `void`, `for`, `if`, `include`, `property`, `Trade`, `t`, `i`). All 75 missing
identifiers are the meaningful ones (`fastHandle`, `slowMA`, `INVALID_HANDLE`,
`ORDER_TYPE_BUY`, `POSITION_TYPE_BUY`, `CopyBuffer`, `PositionGetInteger`,
`SymbolInfoDouble`, `iMA`, `MODE_SMA`, `PERIOD_H1`, `CTrade`, `TRADE_MAGIC`, …). The
~0.35 aggregate identifier rate is carried entirely by common short tokens; the identifiers
this extraction task actually needs are at **0%** — and consensus cannot create signal that
no frame contains.

---

## 9. Temporal Stability

How similar are the OCR outputs across consecutive frames?

**Real video (mean consecutive-frame CER, and % identical lines):**

| Window | consecutive CER | identical lines |
| --- | ---: | ---: |
| t=163 | 0.415 | 0.0% |
| t=692 | 0.372 | 0.9% |
| t=1045 | 0.308 | 3.5% |
| t=1634 | 0.279 | 0.0% |
| t=2046 | 0.380 | 0.0% |
| t=2222 | 0.444 | 0.8% |

The OCR result is **extremely unstable** even for static code: consecutive frames differ by
~28–44% of their characters, and essentially **no line is identical across 10 frames**. This
is model non-determinism, not content change (the frames are pixel-stable, §4). The frames
do provide "useful variation" in the raw sense — but it is all noise, because none of it
contains the correct characters.

The `same` controlled set quantifies this directly: ten passes over *identical* bytes yielded
character accuracies of 0.415, 0.491, 0.418, 0.505, 0.489, 0.477, 0.505, 0.415, 0.478, 0.494
— a ±5 pt swing with no input change at all.

---

## 10. Computational Cost

| Quantity | Value |
| --- | --- |
| Per-frame OCR (real 360p crop) | ~17–28 s (median ~20 s) |
| Per-frame OCR (controlled 186×802 image) | ~33–68 s (median ~55 s) |
| Total OCR (80 frames + 6 retries) | ~4280 s (~71 min) |
| Consensus processing (all strategies, all N) | **127 s** |
| Model timeouts (transient hangs) | 6/86 attempts (~7%); each burns the 5-min cap |

Consensus is **computationally negligible** relative to OCR (~3% of total time) — the cost of
the technique is not its drawback. The drawback is that it buys no fidelity. Also noted: the
model occasionally hangs (timeout) on specific inputs, requiring retries; this is a real
operational cost of CPU inference with this model, independent of consensus.

---

## 11. Comparison

| Question | Answer |
| --- | --- |
| Does consensus beat the **best individual frame**? | **No** — at every N, consensus ≤ best single. |
| Does consensus beat a **fixed** single frame (N=1)? | Yes, marginally (0.447→0.503 at N=5), i.e. it reaches best-single parity. |
| Does more frames help? | **No** — N=10 is no better than N=5 and usually worse; N=3 is worse than N=1. |
| Do line/identifier strategies help? | **No** — line (C) and identifier (D) consensus never beat the char-level best single. |
| Does the "identical vs re-encoded" frame distinction matter? | **No** — H.264 re-encoding of static code yields near-identical frames, so both sets reduce to "multiple OCR passes over the same image". |

The conclusion is robust: temporal consensus is **not** a mechanism that recovers accuracy
the per-frame OCR lacks.

---

## 12. Final Decision

**NO MEANINGFUL BENEFIT.**

Temporal OCR consensus does not produce a more faithful MQL5 transcription than the best
individual frame. At its optimum (N≈5) it merely *matches* the best single frame; at N=3 and
N=10 it is actively worse. The reason is structural, not incidental: at ~5.4 px em the model's
errors are **systematic** (the glyphs are illegible), so no individual frame ever contains the
correct characters and a majority vote has nothing correct to converge on. The variation that
looks like "independent noise" is actually independent *error*, uncorrelated with the truth.

This is consistent with the Experiment 09/10 line: ~5.4 px sits in the "severe/danger" region,
and temporal redundancy cannot substitute for resolution.

---

## 13. Next Experiment

**Recommendation (one only, not implemented here):**

**Re-run this identical consensus protocol on the controlled source at the ~15 px viable
resolution** (and one mid size, e.g. ~10 px), where Experiment 09 showed single-frame OCR is
reliable. This cleanly separates two competing explanations for the null result — (a)
consensus is fundamentally neutral/harmful, or (b) consensus only fails when the source is
illegible (as here) — and would tell us whether the technique has *any* value once the
per-frame signal is adequate. The resolution-acquisition fix (≥720p) recommended by
Experiment 10 remains the independent prerequisite for the real video.

---

### Appendix — reproducibility

Local (gitignored) tooling and data under `experiments/11-temporal-ocr-consensus/`:

- `select_windows.py` — window stability probe + frame extraction (`stability.json`).
- `run_ocr.py` — unchanged production pipeline per frame (`ocr_summary.json`, `results/`).
- `render_controlled.py` — 5.4 px em render + `same`/`h264` frame sets (`controlled_meta.json`).
- `consensus.py` — alignment (Needleman–Wunsch, numpy), strategies A/B/C/D, metrics, stability.
- `ground_truth.txt`, `consensus.json`, `n5_consensus_same.txt`, `error_analysis.txt` — data.

No Go source, no prompt, no model, and no production pipeline were modified. The production
CLI (`bin/extract.exe`) was rebuilt from the unchanged `main`-line source and invoked with
the default preprocessing and default model settings exactly as Experiments 07–09.
