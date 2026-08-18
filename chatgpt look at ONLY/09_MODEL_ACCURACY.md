# 09 — Model Accuracy

## Status

**Measured against the real model, but GROUND TRUTH UNAVAILABLE** (no
accompanying `.mq5` sources for the four screenshots exist in the repository),
so exact-match percentages cannot be computed. The assessment below is based on
direct inspection of the real transcriptions in `end_to_end/image_N_raw.txt`.

## Observed failure classes (real MiniCPM-V 4.6, Q4_K_M, CPU)

The model does **not** behave as a faithful transcription engine on these
MetaTrader 5 screenshots. Four recurring failure classes:

### 1. Dropped / substituted `#` (fatal)

`#property` is the exact token this tool extracts, yet the model frequently
loses the `#`:

| Expected | Transcribed |
| --- | --- |
| `#property copyright "Mr CapFree"` | `rproperty copyright "Mr CapFree"` |
| `#property link "..."` | `rproperty link "..."` |
| `#property copyright "Mr CapFree"` | `copyright "Mr CapFree"` (no `#`) |
| `#property link "..."` | `property link "..."` (no `#`) |

`#` → `r` and `#` → (nothing) are both meaningful errors (see the phase prompt's
own examples).

### 2. Hallucinated non-code content

The model invents text that is not source code:

- `www.youtube.com - to exit full screen, press Esc`
- `Wakwa Waka by MrCapFree.m5` (title bar, duplicated as `wakawa by McRapFree*5`)
- terminal log: `Time 2026.03.23 …`, `Git 2026.03.23 …`,
  `Message MQL5 Algo Forge activated`, `1 personal projects found`,
  `251 public projects found`

### 3. Identifier / punctuation mangling

| Expected (from the visible code) | Transcribed |
| --- | --- |
| `int OnInit()` | `Int Init()` / `31 InonInit()` |
| `enum LotSizingNum` | `Lotsizingum` |
| `enum AllowBuySell` | `AllowBuySellnum` |
| `Trade/Trade.mqh` (inside `<…>`) | `Trade\Trade.mh` (inside `"…"`) |

### 4. Silent guessing instead of `[UNCLEAR]`

The prompt instructs the model to write `[UNCLEAR]` for anything it cannot
read. It produced `[UNCLEAR]` **zero** times across all four images, while
still producing many confident-but-wrong characters. This confirms the risk
flagged in `06_KNOWN_LIMITATIONS.md`: the `[UNCLEAR]` escape hatch only works if
the model chooses to use it, and this model does not.

## Per-image classification

| Image | Classification | Notes |
| --- | --- | --- |
| image 1.png | **Unusable** | all `#property` misread as `rproperty`; UI hallucination |
| image 2.png | **Significant errors** | 2 of 4 `#property` correct; `#include` path wrong; dropped `#` on 2 lines |
| image 3.png | **Unusable** | only misread `enum` blocks; no directives |
| image 4.png | **Significant errors** (region has no directives) | variable block transcribed with many identifier errors |

## Root-cause candidates (not yet isolated)

The phase prompt (section 24) requires checking these before changing models:

1. **Image resolution** — 1920×1080 screenshots are sliced by the projector into
   ~862 vision tokens. Small font in the IDE may be below the model's effective
   OCR resolution.
2. **Quantization** — Q4_K_M is the lowest useful quant. Q6_K/Q8_0 (or the F16
   checkpoint) may transcribe `#` more reliably, at higher memory cost.
3. **Model capacity** — the LLM is only 0.8 B params; precise code OCR may
   simply be beyond it regardless of settings.
4. **Prompt** — the prompt is already strict; the failure is confident-wrong
   guessing, not the prompt ignoring instructions.

None of these were isolated further in this phase; the evidence is recorded
here for whoever next investigates.

## Recommendation (for the record)

This phase's real testing demonstrates that **MiniCPM-V 4.6 (Q4_K_M, CPU) is
not suitable for faithful MQL5 source transcription**. Per the phase prompt,
the model is not being replaced in this session; the failure is documented
rather than hidden. A follow-up should first re-test at Q8_0/F16 and on
higher-resolution, IDE-only (no UI chrome) crops before considering a
different/larger vision model.

## What remains unmeasured

- Exact-match / differing-line / differing-character counts (no ground-truth
  `.mq5` source in the repo).
- Whether Q8_0/F16 or a cropped, higher-DPI image changes the result.
- Whether a different model performs better.
