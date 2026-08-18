# 16 — Controlled Experiment Summary

Final cross-experiment report for the three single-variable OCR-improvement
experiments, run in order against the frozen `main` baseline. Each experiment
changed exactly one variable and is recorded on its own branch (no merges).

---

## 1. Baseline (frozen, unchanged)

```
screenshot
  → automatic source-region detection + crop
  → 2× nearest-neighbour upscale
  → no enhancement (--preprocess none)
  → MiniCPM-V 4.6 Q4_K_M (llama-server b10144, --reasoning off, -c 4096, temp 0)
  → original transcription prompt
  → deterministic MQL5 parser
```

`main` is at `e1f90e9` and was **not modified** during any experiment.

## 2. Experiment 1 — Prompt only (`experiment/01-prompt-only`)

- **Hypothesis:** a literal visual-transcription prompt reduces character /
  punctuation / completion / truncation errors.
- **Change:** replaced the vision prompt in `internal/vision/prompt.go` with a
  15-rule literal-transcription variant (no other change).
- **Runs:** 12 (4 images × 3).
- **Result:** NO MEANINGFUL CHANGE (mixed, marginally worse). `#`/`#property`
  survived, but `/`→`\` in the include path persisted, the image-2 link URL
  became consistently truncated to `https://www.M`, long-identifier truncation
  persisted, UI/title hallucination persisted, and new identifier substitutions
  appeared. `[UNCLEAR]` was never emitted.
- **Conclusion:** DISCARD — keep the original prompt.
- **Recommendation:** ruled out prompt as a lever.

## 3. Experiment 2 — Crop inspection (`experiment/02-crop-inspection`)

- **Hypothesis:** the automatic crop may contain unnecessary visual material.
- **Observations:** the crop is tight and safe (no clipping, first/last lines
  preserved, deterministic). The only "unnecessary material" is a dark title
  bar captured by the 16 px top padding and the left line-number gutter —
  neither of which affects directive extraction.
- **Change:** none (no justified modification).
- **Conclusion:** CURRENT CROP IS ALREADY GOOD.
- **Recommendation:** leave the detector and padding untouched.

## 4. Experiment 3 — Existing preprocessing (`experiment/03-existing-preprocessing`)

- **Hypothesis:** one existing lightweight mode may make characters easier to
  read.
- **Test matrix:** `none` / `gray` / `contrast` / `sharpen` / `threshold`,
  4 images × 3 runs = 60 runs.
- **Result:** NONE IS BEST. No mode gives a repeatable net improvement.
  `gray`/`sharpen` introduced empty outputs; `contrast` dropped `#property`;
  `threshold` fixed the long-identifier truncation on image 4 (3/3 vs 1/3) but
  broke directive parsing on image 2 (binarized gutter → `6.` line numbers the
  cleanup does not strip → 0 records).
- **Conclusion:** DISCARD all modes — keep `none`.
- **Recommendation:** ruled out existing preprocessing as a lever.

## 5. Comparison

| Version | Accuracy impact | Complexity | Regressions | Decision |
|---------|-----------------|------------|-------------|----------|
| main | baseline | baseline | baseline | **KEEP** |
| prompt | no meaningful change | none | URL truncation, new identifier typos | DISCARD |
| crop | no change | none | none | KEEP (already good) |
| preprocessing | no net improvement | none | gray/sharpen empty; threshold breaks image 2 | DISCARD |

## 6. Current best version

**`main`** — `crop + 2× + none + original prompt + MiniCPM-V Q4_K_M`. None of
the three experiments produced a repeatable improvement over it.

## 7. What we learned

### Proven facts (observed, repeated)

1. Automatic crop + 2× materially improves `#property` over the full screenshot.
2. 4× does not help and can be worse (report 12).
3. Prompt phrasing does not change transcription fidelity; the model ignores
   explicit "do not substitute / normalize / shorten / truncate" instructions.
4. The crop is tight and safe; its only extra material (title bar, gutter) is
   benign to directive extraction.
5. None of the five existing preprocessing modes gives a repeatable net gain;
   binarization trades long-glyph gains for thin-punctuation/gutter losses.
6. The model is severely non-deterministic at temperature 0 — the frozen `none`
   baseline gave 5/5 directives on image 2 in report 12 but 0/3 in experiment 3
   under identical settings.
7. `[UNCLEAR]` is never emitted; the model silently guesses instead.
8. The `/`→`\` `#include` path error persists across scale, prompt and
   preprocessing changes.

### Hypotheses (not proven)

- A higher quantization (Q8_0/F16) would recover the dropped `#`/`/` — untested
  (out of scope; current hardware cannot run it).
- A deterministic post-transcription cleanup could recover the `/`→`\` path
  error — untested (separate experiment, out of scope).

## 8. Remaining failure modes

- `#` dropped/mangled (`#property` → `rproperty`/`property`).
- `/` → `\` in `#include` paths (`Trade/Trade.mqh` → `Trade\Trade.mqh`).
- Long identifiers truncated (`MaxGridLotMultiplier`).
- URLs truncated (`https://www.MrCapFree.com` → `https://www.M`).
- Run-to-run non-determinism at temperature 0.
- UI / title-bar / gutter hallucination in the raw transcription.
- `[UNCLEAR]` escape hatch unused.

## 9. Recommended next step

**One recommendation:** the remaining failure modes are model-level, and the
three cheapest levers (prompt, crop, preprocessing) are now ruled out. The next
single experiment should re-test the frozen pipeline at a **higher quantization
(Q8_0) of the same MiniCPM-V 4.6 model** — the only untested cheap variable that
could plausibly recover the dropped `#`/`/` characters — as soon as hardware
capable of running Q8_0 is available. Until then, do **not** patch around the
model with post-processing hacks; keep the `crop + 2× + none` baseline.

If the Q8_0 test also fails, the evidence would point to the model's own
capacity as the bottleneck, and the discussion should move to whether a
different (not merely re-quantized) model is warranted — a decision for after
that experiment, not now.
