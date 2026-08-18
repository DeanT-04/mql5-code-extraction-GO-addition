# 12 — Scale Comparison: 2× vs 4× Upscale

A controlled, single-variable experiment to answer one question:

> Does raising the existing upscale factor from 2× to 4× produce a meaningful
> improvement in **MiniCPM-V 4.6 Q4_K_M** transcription accuracy on the
> project's real screenshots?

Only the `--scale` factor was changed. The detector, crop, padding,
enhancement, prompt, model, quantization, parser, and server configuration are
all identical to the established `crop + 2×` baseline.

---

## 1. Objective

Determine whether `automatic crop + 4× upscale` transcribes MQL5 source more
accurately than `automatic crop + 2× upscale` (the current default), and
whether any gain justifies the extra image size.

## 2. Existing baseline

`internal/preprocess` already supports `--scale 1..4` (`MaxScale = 4`), with
`DefaultScale = 2`. `crop + 2×` is the shipped default; `--scale 4` was already
exposed by the CLI and documented in `README.md` as "D — crop + 4× upscale".
**No production code was changed for this experiment** — the 4× path already
existed and worked.

## 3. Exact test conditions

| Condition | 2× | 4× |
| --- | --- | --- |
| Command | `extract --image "images/image N.png" --scale 2` | `extract --image "images/image N.png" --scale 4` |
| Detection | automatic (unchanged) | identical |
| Padding | 16 px (default) | identical |
| Enhancement | none (default) | identical |
| Prompt | unchanged | identical |
| Model | MiniCPM-V 4.6 (Instruct), Q4_K_M | identical |
| Server | `llama-server b10144`, `--reasoning off`, `-c 4096` | identical |
| Temperature | 0 | identical |
| Parser | `internal/extract`, unchanged | identical |

The **only** intended difference is the upscale factor applied to the same
automatically-detected crop.

## 4. Hardware / runtime conditions

| Field | Value |
| --- | --- |
| OS | Windows 11 (build 26200), Git Bash (MINGW64) |
| CPU | AMD Ryzen 7 PRO 3700U (4 cores / 8 threads) |
| GPU | AMD Radeon Vega 10 (integrated, 2 GB shared) — no CUDA; Vulkan build |
| RAM | 14,222 MB total |
| Go | 1.26.5 |
| llama.cpp | b10144 (Vulkan), `winget install ggml.llamacpp` |
| Model | `MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf` |
| Server | `llama-server -m MiniCPM-V-4_6-Q4_K_M.gguf --mmproj mmproj-model-f16.gguf --reasoning off --host 127.0.0.1 --port 8080 -c 4096` |

## 5. Image set

The same four established screenshots (`images/image 1.png` … `image 4.png`,
1918×1078/1075 PNG, "MQL5 Algo Forge" / "Waka Waka EA"). No new, modified, or
manually-cropped images were introduced.

## 6. Number of runs

3 runs per image per scale = **4 images × 2 scales × 3 runs = 24 model runs**.
Because MiniCPM-V 4.6 is known to be non-deterministic even at temperature 0,
no conclusion is drawn from a single arbitrary run — each condition is judged
across its 3 repeats.

## 7. Crop invariance (STEP 11 — verified)

The detector produced the **identical crop region** for both scales on every
image; only the output dimensions scale. This confirms the experiment isolates
the upscale variable.

| Image | Crop (x, y) | Crop size | 2× output | 4× output |
| --- | --- | --- | --- | --- |
| 1 | 331..1204, 42..448 | 874×407 | 1812×878 | 3624×1756 |
| 2 | 331..734, 39..651 | 404×613 | 872×1290 | 1744×2580 |
| 3 | 331..735, 42..769 | 405×728 | 874×1520 | 1748×3040 |
| 4 | 331..831, 50..872 | 501×823 | 1066×1710 | 2132×3420 |

## 8. Parser record comparison (what the tool actually outputs)

| Image | 2× (3 runs) | 4× (3 runs) |
| --- | --- | --- |
| 1 | `copyright`, `link`, `version` — correct ×3 | identical ×3 |
| 2 | 5 `#property` + 1 `#include` ×3 (link URL varies) | 5 `#property` + 1 `#include` ×3 (link URL + include path truncated) |
| 3 | 0 records (region = enums only) ×3 | 0 records ×3 |
| 4 | 0 records (region = struct fields only) ×3 | 0 records ×3 |

Images 3 and 4 contain no directives in the detected region, so 0 records is
the correct outcome for both conditions; they are compared on raw transcription
quality below.

## 9. Directives — `#property`

- **Image 1** — 3/3 `#property` lines correct in every run at both scales.
  The `#` survived in all 6 runs (vs `rproperty` on the original, un-cropped
  baseline). **Tie.**
- **Image 2** — all 5 `#property` lines carry a correct `#` in every run at
  both scales (the `#` no longer drops here). **Tie on the `#` itself.** The
  *values* differ (see §11–12).

## 10. `#include` — image 2 (the only image with an include)

| Scale | Observed (3/3 runs) | vs ground truth `<Trade/Trade.mqh>` |
| --- | --- | --- |
| 2× | `<Trade\Trade.mqh>` | full two-component path, wrong separator (`/`→`\`) |
| 4× | `<Trade.mqh>` | **first component `Trade/` dropped entirely** |

4× **loses the whole `Trade/` component**, which 2× preserves (with only the
known `/`→`\` error). **2× wins.**

## 11. Critical punctuation

- `#` — correct at both scales in all runs on images 1 and 2 (no `#`→`r`
  regression seen in this test). **Tie.**
- `<` `>` `"` `;` `,` `{}` — rendered correctly at both scales. **Tie.**
- `/` (in `Trade/Trade.mqh`) — lost at both scales; 2× renders `\`, 4× drops the
  component. Neither is correct, 2× is closer. **2× (marginally) wins.**
- Long-value truncation — at 4× the `link` URL `https://www.MrCapFree.com` is
  consistently cut to `https://www.M`. **2× wins.**

## 12. Identifiers

| Identifier (image) | 2× | 4× |
| --- | --- | --- |
| `LotSizingEnum` (2) | `LotSizeingEnum` ×3 (typo) | `LotSizingEnum` ×3 (**correct**) |
| `AllowSell2` (3) | correct ×3 | `AllowSell12` ×1 (new typo), correct ×2 |
| `MaxGridLotMultiplier` (4) | truncated `…Multipli` ×2, full ×1 | truncated `…Multipli` ×2, full ×1 |
| `OPTriggered` (4) | `OPOTriggered` ×1, correct ×2 | correct ×3 |
| `datetime` (4) | correct ×3 | `dateTime` ×1 (wrong case), correct ×2 |

The only identifier 4× fixed (`LotSizingEnum`) is not a directive; the
long-identifier truncation (`MaxGridLotMultiplier`) is **unchanged** by scale —
it is a model-level length limit, not a resolution limit. **Overall tie, with
slightly more noise at 4×.**

## 13. Non-determinism (STEP 7 — verified)

The model remained non-deterministic run-to-run at temperature 0: image 2's
`link` value differed across the three 2× runs (`Mr.CapFree.mq5` / correct /
mangled), and image 4's `OPTriggered`↔`OPOTriggered` and
`MaxGridLotMultiplier`↔`MaxGridLotMultipli` varied. This is why results are
judged across 3 repeats, not single runs.

## 14. Processing / inference cost

| Image | 2× (r1/r2/r3) | 4× (r1/r2/r3) |
| --- | --- | --- |
| 1 | 35/5/5 s | 35/5/5 s |
| 2 | 11/8/8 s | 37/8/8 s |
| 3 | 38/10/10 s | 42/12/11 s |
| 4 | 41/12/11 s | 41/12/12 s |

The first run of each (image, scale) combination is slow (~35–42 s) — a
vision-encoder/device warm-up — while steady-state runs take 5–12 s regardless
of scale. **4× images are 4× the pixels but add no meaningful steady-state
inference time** (the cost is dominated by LLM decode, not vision encoding).
No optimization was attempted (per the experiment rules).

## 15. Comparison table

| Image | 2× | 4× | Winner |
| --- | --- | --- | --- |
| 1 | 3/3 `#property` correct, reproducible | 3/3 correct, but more gutter/comment noise (`//+`, line numbers) | **Tie** |
| 2 | 5 `#property` + `<Trade\Trade.mqh>`; link URL mostly intact | 5 `#property` but link → `https://www.M`, include → `<Trade.mqh>` | **2×** |
| 3 | enums with `LotSizeingEnum` typo | same, + `AllowSell12` typo in one run | **Tie** |
| 4 | struct fields; `MaxGridLotMultiplier` truncated ×2 | same truncation, + `dateTime` case error in one run | **Tie** |

### Summary

**2×:**
- correct `#property`: 3/3 (image 1), 5/5 (image 2) — all `#` survive
- correct `#include`: `Trade\Trade.mqh` (full path, `/`→`\` error)
- identifier accuracy: `MaxGridLotMultiplier` truncated 2/3 runs; `LotSizeingEnum` typo
- obvious punctuation errors: `/`→`\` in include path
- runtime: 5–12 s steady-state

**4×:**
- correct `#property`: 3/3 (image 1), 5/5 (image 2) — all `#` survive
- correct `#include`: `Trade.mqh` (**`Trade/` component dropped**)
- identifier accuracy: same `MaxGridLotMultiplier` truncation; `LotSizingEnum` fixed; new `dateTime`/`AllowSell12` typos
- obvious punctuation errors: link URL truncated to `https://www.M`; include component dropped
- runtime: 5–12 s steady-state (no meaningful extra cost)

## 16. Final conclusion

**4× does not improve transcription accuracy.** On images 1, 3 and 4 the two
scales are essentially equal (the same correct directives where present, and
the same residual OCR errors where absent). On image 2 — the only image that
exercises `#include` and a long URL — **4× is clearly worse**, deterministically
truncating the link to `https://www.M` and dropping the `Trade/` component of
the include path across all three runs, while 2× preserved the full path and
(usually) the full URL.

This is **Outcome D (mixed, leaning C on the directive-relevant image)**. The
remaining errors are **character-level OCR failures** (dropped `/`, truncated
long tokens/URLs, `#`↔`r`, `strict`↔`strip`, `datetime`↔`dateTime`) that do not
respond to resolution — they persist unchanged (or worsen) at 4×.

**Decision: keep `crop + 2×` as the default.** It is already the default, so
this requires no code change.

## 17. Recommended next step

Re-test the same `crop + 2×` pipeline at a **higher quantization — Q8_0, then
F16** — of the same MiniCPM-V 4.6 model. This experiment has now ruled out
resolution (image scale) as the lever; quantization/precision is the cheapest
remaining variable that could plausibly recover the dropped `#`/`/` characters
and long-token truncation, before concluding the model capacity itself is the
bottleneck (see `09_MODEL_ACCURACY.md` §Root-cause candidates).

## Future ideas — NOT IMPLEMENTED

(Observed during this experiment but deliberately left alone, per the rules.)

- Post-OCR character correction / MQL5-specific cleanup of `#`, `/`, `\`.
- A longer/adaptive crop that avoids truncating the rightmost characters.
- Ensemble voting or multiple model passes to counter non-determinism.
- A larger or different vision model.
- Line-by-line OCR with per-line crops.
