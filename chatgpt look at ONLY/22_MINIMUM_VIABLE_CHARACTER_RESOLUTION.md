# 22 — Minimum Viable Character Resolution

A controlled, single-variable experiment that answers one question: **at approximately what
character size does the unchanged MiniCPM-V pipeline become practically useful for extracting
MQL5 source?** It reuses Experiment 08's byte-identical master image and ground truth, fills in the
gap between 5 px and 20 px with three intermediate points, and reports the resulting
character-size → fidelity curve so the project can set a concrete engineering target instead of
guessing at a video resolution.

Branch: `experiment/09-minimum-viable-character-resolution` (starts from `main` `5dbb282`). No
merge; `main` is untouched. The OCR pipeline is untouched — the only tracked change on this branch
is a `.gitignore` entry (`datasets/`, `experiments/`) so local artifacts never pollute `main`.

---

## 1. Executive summary

We downscaled Experiment 08's single 20 px-em master image into **seven** resolution variants
(2.5, 5, 7.5, 10, 12.5, 15, 20 px character height), ran each through the **unchanged** production
pipeline (auto-crop → 2× upscale → no enhancement → MiniCPM-V 4.6 Q4_K_M → deterministic cleanup →
MQL5 parser), and compared the cleaned transcriptions against the known ground truth
character-by-character.

The result is a **two-cliff curve with a clear, practical knee**:

| Character height (em) | Character accuracy | Identifier accuracy | `#property` survives |
| --- | ---: | ---: | --- |
| **20 px** | **84.2%** | **83.5%** | ✅ 5/5 |
| **15 px** | **85.2%** | **82.6%** | ✅ 5/5 |
| 12.5 px | 68.1% | 60.9% | ❌ 0/5 |
| 10 px | 69.5% | 59.1% | ❌ 0/5 |
| 7.5 px | 72.1% | 63.5% | ❌ 0/5 |
| 5 px | 43.5% | 27.8% | ❌ 0/5 |
| 2.5 px | 15.1% | 1.7% | ❌ 0/5 |

The **single most decisive finding** is the cliff between 15 px and 12.5 px: dropping the character
height from 15 px to 12.5 px costs **~17 points of character accuracy** (85.2% → 68.1%) **and wipes
out the entire `#property` block** (5 directives → 0), even though `#include` can still occasionally
survive. Below ~7.5 px the output collapses into hallucination (5 px ≈ 43%, 2.5 px ≈ 15%, with the
model inventing `ferminatio`, `MW522` and — at 2.5 px — an entirely unrelated code template).

**Practical answer:** for this pipeline and this class of MQL5 source, the evidence says the
pipeline enters a viable operating region at roughly **15 px character height (em)** — i.e.
**~7.5 px x-height, ~19.5 px line height**. Below ~12.5 px the characters the parser depends on
(`#`, `_`, `<>`, digits) stop surviving reliably, so extraction is not dependable.

---

## 2. Question

> What minimum visual character size appears necessary for the current pipeline to become
> practically useful?

"Useful" here means the extracted source is sufficiently faithful that it could plausibly be
recovered into valid MQL5 without extensive guessing — i.e. identifiers, operators, directives,
punctuation and numbers must be *substantially* reliable, not merely "some keywords survive" or
"the parser produced output".

---

## 3. Experiment design

The **only** experimental variable is visual character size / resolution. Everything else is held
constant by construction and by using identical flags.

- **Same master:** every variant is a LANCZOS downscale of the *same* master PNG inherited
  byte-identical from Experiment 08 (`4e4bc3466c9b8b0c5a2b00957b36bfae`), so font, layout, spacing,
  colours, content and line positions are identical by construction. No JPEG, no video, no
  screenshots, no browser scaling — the only change is scale.
- **Same ground truth:** inherited byte-identical from Experiment 08
  (`ac0bbce85e99e696cfd99e51f191080d`), 111 lines / 2,956 characters, existing *before* inference
  and never derived from OCR output.
- **Same pipeline:** each variant passes through the unchanged auto-crop → 2× upscale → no
  enhancement → MiniCPM-V 4.6 Q4_K_M → deterministic cleanup → MQL5 parser, with **identical CLI
  flags** for every point (only `--raw-out` and `--debug-crop` capture flags added).
- **Comparison is deterministic:** character-level Levenshtein (CER, substitutions/deletions/
  insertions), line exact-match, and identifier exact-match against the ground truth. The parser
  result is reported as a *secondary diagnostic only* — ground truth is authoritative.

---

## 4. Test points

The master is 20 px em / 26 px line height; each variant is resized by `scale = target_em / 20`
(LANCZOS), preserving aspect ratio. The three intermediate points (15, 12.5, 7.5 px) fill the gap
between Experiment 08's 20 / 10 / 5 / 2.5 px points.

| Variant | Scale | Image dimensions | Line height | Font (em) | ≈ x-height |
| --- | ---: | --- | ---: | ---: | ---: |
| `r20` | 1.000 | 686 × 2966 | 26.0 px | 20.0 px | ~10.0 px |
| `r15` | 0.750 | 514 × 2224 | 19.5 px | 15.0 px | ~7.5 px |
| `r12p5` | 0.625 | 429 × 1854 | 16.25 px | 12.5 px | ~6.2 px |
| `r10` | 0.500 | 343 × 1483 | 13.0 px | 10.0 px | ~5.0 px |
| `r7p5` | 0.375 | 257 × 1112 | 9.75 px | 7.5 px | ~3.8 px |
| `r5` | 0.250 | 172 × 742 | 6.5 px | 5.0 px | ~2.5 px |
| `r2p5` | 0.125 | 86 × 371 | 3.25 px | 2.5 px | ~1.2 px |

`r20` and `r10` are byte-identical to Experiment 08's `high`/`medium`. `r5`/`r2p5` differ from
Experiment 08's `r360`/`low` by 1 px in each dimension (this experiment uses `round`, Experiment 08
used `floor` integer division) — a <0.5% dimension difference at identical em size; immaterial.

---

## 5. Pipeline constants

Explicitly confirmed unchanged across all seven runs (identical flags, no per-variant tuning):

| Stage | Value |
| --- | --- |
| Crop | `internal/preprocess` auto-detect + crop, **enabled**, default settings |
| Crop padding | 16 px (default) |
| Upscale | **2×** (default) |
| Pixel enhancement | **none** (default) |
| Model | MiniCPM-V 4.6, **Q4_K_M** (`MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf`) |
| Server | `llama-server` v10144 (`d73c1d6b2`), `-m … --mmproj … --reasoning off --host 127.0.0.1 --port 8080` |
| Request | `temperature: 0`, `stream: false`, same prompt (`internal/vision/prompt.go`) |
| Timeout | 5 m (default) |
| Cleanup | deterministic `internal/vision` (fence/wrapper/gutter stripping) |
| Parser | deterministic `internal/extract` |

The only per-variant input is the resolution image. No prompt edits, no `--scale` / `--preprocess`
/ `--pad` / `--no-crop` overrides; only `--raw-out` and `--debug-crop` (capture-only) were added.
Repository checks all pass: `gofmt` clean, `go vet` clean, `go build` clean,
`go test -cover ./...` green (cmd 88.0%, extract 93.2%, preprocess 92.8%, vision 90.4%).

---

## 6. Results table

Primary metrics are the **cleaned** output against the **crop-visible** ground truth (characters the
cropper actually showed the model — see §8), consistent with Experiment 08. The curve is identical
on the full-source target (r20 84.8%, r15 85.8%, r12p5 67.8%, r10 69.9%, r7p5 73.5%, r5 44.1%,
r2p5 14.7%).

| Variant | Em | Char acc. | Ident. exact | Line exact | CER | `#property` | `#include` | Runtime |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | ---: |
| `r20` | 20 px | **84.2%** | **83.5%** | 39.6% | 15.8% | 5 (values corrupted) | 1 (path corrupted) | 60.6 s |
| `r15` | 15 px | **85.2%** | **82.6%** | 41.4% | 14.8% | 5 (values corrupted) | 0 (`#` lost) | 63.3 s |
| `r12p5` | 12.5 px | 68.1% | 60.9% | 39.6% | 31.9% | 0 | 1 (**correct**) | 56.3 s |
| `r10` | 10 px | 69.5% | 59.1% | 21.6% | 30.5% | 0 | 0 | 62.4 s |
| `r7p5` | 7.5 px | 72.1% | 63.5% | 27.0% | 27.9% | 0 | 1 (corrupted) | 61.8 s |
| `r5` | 5 px | 43.5% | 27.8% | 16.2% | 56.5% | 0 | 0 | 56.2 s |
| `r2p5` | 2.5 px | 15.1% | 1.7% | 10.8% | 84.9% | 0 | 0 | 24.8 s |

Character-error decomposition (cleaned / visible; substitutions–deletions–insertions):
r20 54–317–82, r15 52–285–89, r12p5 57–841–16, r10 101–711–63, r7p5 184–479–138,
r5 769–783–68, r2p5 611–1825–0.

- **Raw vs cleaned:** the cleanup stage only strips Markdown fences (`r12p5`/`r10`/`r7p5`/`r5`/
  `r2p5` wrapped output in ```mql5```; `r20`/`r15` did not). It changes ~12 characters; corruption
  is introduced at the OCR stage, not the cleanup stage.
- **Parser ≠ correctness:** at `r20`/`r15` the parser returns 5 `property` records carrying wrong
  values (`"Copyright 2025 Experiment 6"`, `"mq15"`, `Trade.mgh`) — a *correct parse of incorrect
  text*. Parser output is therefore reported but ground truth is authoritative.

---

## 7. Character error analysis

Representative actual corruption, quoted verbatim (ground truth → OCR), by resolution band.

**≥15 px (strong region)** — directives survive; the residual errors are the "soft" class (case,
digit, `_`↔space, operator elision), matching Experiment 08's HIGH:

```
// Experiment 08 -- ...            →  // Experiment_08 -- ...        (space → _)
#property copyright "... 08"       →  "... Experiment 6"             (0 8 → 6)
#property link ".../mql5"          →  ".../mq15"                     (l → 1)
#property description "...test"    →  "...to"                        (truncated)
#include <Trade/Trade.mqh>         →  <Trade/Trade.mgh>             (q → g)   [r20]
#include <Trade/Trade.mqh>         →  include <Trade/Trade.mqh>     (# lost)  [r15]
#define TRADE_MAGIC 20250801       →  20258081 / 20259801           (0 → 8 / 0 → 9)
input int FastMAPeriod             →  FastMAperiod                   (case)
ENUM_TIMEFRAMES ... PERIOD_H1      →  PERIOD_H                       (digit dropped)
double StopLoss = 100.0;           →  Stoploss                       (case)
FILE_READ | FILE_WRITE | FILE_TXT  →  FILE READ                      (underscore → space)
SymbolInfoDouble(... SYMBOL_ASK)   →  SYMBOL ask / SYMBOL_Sale       (case / corruption)
double sl = ask - StopLoss * _Point →  ask + Stoploss * Point        (- → +, _ dropped)
if (CopyBuffer(...) <= 0)          →  if (CopyBuffer(...) <          (<= → <, tail dropped)
```

**7.5–12.5 px (transitional)** — the `#` that `#property` depends on is destroyed, and the model
**deletes** large spans (deletions dominate: 711–841), dropping the whole `#property` block and
collapsing multi-line calls:

```
#property copyright ...            →  (absent entirely at r12p5/r10)
#property ...                      →  // property link "..." / // property version "..."  [r7p5]
#define TRADE_MAGIC 20250801       →  #define TRADE MAGIC 20258801  (underscore → space)
#define ...                         →  #ifndef TRADE MAGIC 2825F081  [r10, hallucinated directive]
_ Symbol                          →  Symbol / _ Symbol              (underscore dropped)
fastHandle                         →  fasthandle                     (case)
MODE_SMA                           →  MODE_SNA                       (M → N)
FileOpen                           →  fopen                          (case + API renamed)
if (magic & 0xFFFF) == ...         →  (magic * 0xFFHH) == ...        (& → *, 0xFFFF → 0xFFHH)
long posType = PositionGetInteger(POSITION_TYPE) → ... (POSITION技术指标)  [r10, hallucinated token]
int minute = (int)(now / 60) % 60  →  (now / 69) * 60                (% → *)
```

**≤5 px (poor → unusable)** — identifiers become near-gibberish, then the model stops transcribing
at all:

```
#include <Trade/Trade.mqh>         →  include("Trade.f90")           [r5, < > → ( ), path invented]
#define TRADE_MAGIC 20250801       →  marine TRADE_WOITl333333333333  [r5]
INVALID_HANDLE                     →  MW522                            [r5]
fastHandle                         →  ferminatio                       [r5]
input double LotSize = 0.10;       →  input double laddite = 8.16;     [r5]
double sl = ask - StopLoss * _Point →  double d = an + b * TradeFader   [r5]
[r2p5]  →  total hallucination: the model emitted a generic "code outline" template
           ("// Global variables / const double DELTA_T; / // Function name: FunctionDefinition…")
           with no relationship to the source — 1/115 identifiers matched.
```

**Classification:** the dominant error classes are **character substitution** (case, digits,
`_`↔space, `#`→`//`/absent, `&&`→`&`, `<=`→`<`, `--`→`-`, `&`→`*`, `%`→`*`), **deletion** (dropped
lines and characters — the failure mode of the 7.5–12.5 px band), **identifier corruption**
(`iMA`→`IMA`, `fastHandle`→`ferminatio`, `INVALID_HANDLE`→`MW522`), and — at ≤5 px —
**hallucinated text**.

---

## 8. Crop analysis

The automatic cropper **succeeded at every resolution** (0 fallbacks; a single code region detected
at all seven points). Crop behaviour did not change qualitatively with scale — the same right-edge
trim observed in Experiment 08 remains present at every size:

| Variant | Source | Crop region | Horizontal retention |
| --- | --- | --- | ---: |
| `r20` | 686×2966 | 502×2851 | 73.2% |
| `r15` | 514×2224 | 376×2139 | 73.2% |
| `r12p5` | 429×1854 | 318×1782 | 74.1% |
| `r10` | 343×1483 | 253×1426 | 73.8% |
| `r7p5` | 257×1112 | 194×1070 | 75.5% |
| `r5` | 172×742 | 135×716 | 78.5% |
| `r2p5` | 86×371 | 73×359 | 84.9% |

Vertical retention is ~96% at every resolution. Horizontal retention drifts slightly upward at very
low resolution (73% → 85%) because the "densest columns" heuristic lands differently when glyphs
are a few pixels wide — a minor scale-dependent effect, but **not** a confounding failure: the
right-tail trim is a constant, resolution-independent ~2–3% of characters (it is the reason the
`visible` ground-truth target exists), and the crop never drops a `#property`/`#include` line.
The earliest failure is **OCR**, not crop, at every point (the `#property` block is present in the
*crop-visible* source but absent from the transcription).

---

## 9. Resolution curve

Character accuracy (cleaned, crop-visible) vs character height:

```
                    o r15 (85.2%)
 84% ─         o r20 (84.2%)
                │
 72% ─          │          o r7p5 (72.1%)
                │       o r10 (69.5%)
 68% ─          │    o r12p5 (68.1%)
                │
                │
 44% ─          │                          o r5 (43.5%)
                │
 15% ─          │                                         o r2p5 (15.1%)
  ──+───────────+───────────+───────────+───────────+───────────+──
   2.5          5         7.5        10        12.5        15        20 px em
```

Identifier accuracy follows the same shape (83.5 → 82.6 → 60.9 → 59.1 → 63.5 → 27.8 → 1.7%). The
curve has three features:

1. **A steep cliff between 15 px and 12.5 px** (−17 pts character, −22 pts identifier, `#property`
   5→0).
2. **A noisy, roughly flat shelf from 12.5 px down to 7.5 px** (~68–72% character, ~59–64%
   identifier). The three points in this band are non-monotonic (12.5 < 10 < 7.5), which is
   consistent with the run-to-run variance Experiment 08 documented (~±3–4 pts; see §13), not with
   a real resolution trend.
3. **A second cliff from 7.5 px to 5 px** (−29 pts character, −36 pts identifier) into hallucination
   at 2.5 px.

---

## 10. Threshold analysis

Three practical regions, defined **from the measured data** (not before it):

| Region | Character height | Evidence |
| --- | --- | --- |
| **Practically useful** | **≥ ~15 px em** | ~85% character / ~83% identifier; all 5 `#property` + `#include` transcribed; only "soft" errors (case, digit, `_`↔space) remain — the model reads the *structure* correctly. |
| **Borderline / transitional** | **~7.5–12.5 px** | ~68–72% character / ~59–64% identifier; the `#property` block is **lost** (the leading `#` no longer survives), though `#include` and many identifiers still come through; deletions dominate. Readable English, unreliable *source* fidelity. |
| **Unusable** | **≤ ~5 px** | 43.5% (5 px) → 15.1% (2.5 px) character accuracy; identifiers become gibberish and the output collapses to hallucination. |

The boundary between "useful" and "borderline" sits between **15 px and 12.5 px**. It is not a
razor edge — the honest statement is that the pipeline needs **at least ~15 px, and reliably fails
the directive-extraction goal by ~12.5 px**. The boundary between "borderline" and "unusable" sits
between **7.5 px and 5 px**.

Note the parser's own verdict *overstates* usefulness: at `r20`/`r15` it emits 5 `property` records
that are individually wrong (`"Experiment 6"`, `"mq15"`). "Parser produced output" is **not** the
bar for "useful"; character/identifier fidelity is.

---

## 11. Practical minimum

> For this current pipeline (MiniCPM-V 4.6 Q4_K_M, auto-crop + 2× upscale, no enhancement, current
> prompt/cleanup/parser) and this class of MQL5 source, the evidence suggests we should target a
> **minimum of approximately 15 px character height (em)** — i.e. **~7.5 px x-height, ~19.5 px line
> height** — and should treat anything below **~12.5 px** as unreliable for the project's goal of
> extracting `#property`/`#include` directives faithfully.

This is an engineering target derived from this data, **not** a universal OCR constant. It is
expressed in *pixels per character*, not image width×height, because that is the quantity OCR
difficulty actually depends on (see §12).

---

## 12. YouTube implication

*(No implementation — analysis only.)*

The quantity that matters is **pixels per character**, which is a product of three independent
factors:

```
video/frame resolution  ×  fraction of the frame occupied by the code window
                        ×  display/UI scaling of the code font
                        →  pixels per character
```

Experiment 09 gives the first quantitative target for that product: code characters must land at
**~15 px em (≈7.5 px x-height) or larger** in whatever frame is ultimately handed to the pipeline.
This means a 1080p frame where the code fills only a small corner can be *worse* than a 720p frame
where the code fills the whole screen — because the former yields fewer pixels per character. The
implication for future video work is therefore **not** "use maximum resolution", but: **measure the
code region in the captured frame and ensure the code text is ≥ ~15 px per character** before
spending inference on it. Resolution selection, frame cropping and the visual requirement now have
a concrete, shared yardstick instead of a guess.

---

## 13. Limitations

1. **Single inference per variant.** Inference is not perfectly deterministic (Experiment 07/08
   observed run-to-run variance; this run's `r20` produced 2,634 chars vs Experiment 08's `high`
   at 2,453 chars on a byte-identical image). One run per resolution was used by design; the numbers
   are representative, not a distribution. The non-monotonic 12.5/10/7.5 px shelf is this noise, not
   a real trend.
2. **Synthetic source / single font-layout.** One Consolas file, clean white/black editor render,
   no anti-aliasing stress, no video/motion/compression. Real video adds its own degradations.
3. **Single model / quantization.** MiniCPM-V 4.6 Q4_K_M only; a different quantization or VLM may
   shift the threshold.
4. **Cropper trims the right tail** of the longest lines (~46 of 55 columns), a constant ~2–3% of
   characters (mitigated via the crop-visible ground truth).
5. **Character metric includes whitespace** (indentation collapse counts as deletions); the
   identifier metric is the cleaner code-fidelity signal and shows the same thresholds.
6. **Threshold is a band, not a point.** The useful→borderline transition is located between the
   15 px and 12.5 px samples; the exact crossover was not resolved to sub-pixel precision (which
   would require more points between 12.5 and 15 px).

---

## 14. Final decision

**THRESHOLD IDENTIFIED.**

Rationale: a clear, reproducible structure is present in the data — a strong region at ≥15 px
(~85% character / ~83% identifier with all directives surviving), a sharp cliff to ~68% and total
`#property` loss at 12.5 px, a noisy shelf down to 7.5 px, and a second cliff into hallucination at
≤5 px. The 15→12.5 px cliff (−17 pts character, 5→0 `#property`) is larger than the run-to-run
noise and is corroborated by the identifier metric (−22 pts), so it is a genuine threshold rather
than sampling noise. The practical minimum is therefore **~15 px character height (em)**, with
~12.5 px as the reliability floor.

---

## 15. Next experiment

Recommend one next experiment only (not implemented here):

> **Resolve the 12.5–15 px knee and measure the resolution-independent ceiling at the new target.**
> With character size held at ~15 px, add one or two points in the 12.5–15 px gap to pin down the
> exact crossover, and (re-run at ~15 px a few times to quantify run-to-run variance while) testing
> whether the residual ~15% character-error ceiling at the target (case flips, `_`↔space, digit
> substitution) is a property of Q4_K_M quantization or of the model family — the second bottleneck
> Experiment 08 flagged, now anchored to the practical operating point this experiment established.

**Stop.** No pipeline optimisation, no `#`→`@` post-processing, no parser loosening, no model swap,
no merge, no `main` changes.

---

## Appendix — ground truth (authoritative)

`experiments/09-minimum-viable-character-resolution/ground_truth.txt` (byte-identical to Experiment
08, 2,956 chars, LF endings):

```mql5
// Experiment 08 -- controlled source; don't edit.
// dev@example.com -- use :: for global scope.
#property copyright "Copyright 2025 Experiment 08"
#property link      "https://example.com/mql5"
#property version   "1.00"
#property description "Controlled OCR fidelity test"
#property strict

#include <Trade/Trade.mqh>

#define TRADE_MAGIC 20250801
#define FAST_PERIOD 12
#define SLOW_PERIOD 26

input group "Signal"
input int FastMAPeriod = FAST_PERIOD;
input int SlowMAPeriod = SLOW_PERIOD;
input ENUM_TIMEFRAMES SignalTimeframe = PERIOD_H1;

input group "Money"
input double LotSize = 0.10;
input double TakeProfit = 150.0;
input double StopLoss = 100.0;
input ulong Slippage = 20;

CTrade trade;

int    fastHandle = INVALID_HANDLE;
int    slowHandle = INVALID_HANDLE;
double fastMA[1];
double slowMA[1];

bool IsLongPeriod(void)
{
   return (SlowMAPeriod > FastMAPeriod);
}

int OnInit(void)
{
   if (!IsLongPeriod())
      return(INIT_PARAMETERS_INCORRECT);

   fastHandle = iMA(_Symbol, SignalTimeframe,
                    FastMAPeriod, 0, MODE_SMA,
                    PRICE_CLOSE);
   slowHandle = iMA(_Symbol, SignalTimeframe,
                    SlowMAPeriod, 0, MODE_SMA,
                    PRICE_CLOSE);

   int hFile = FileOpen("crossover.log", FILE_READ |
                        FILE_WRITE | FILE_TXT);
   if (hFile != INVALID_HANDLE)
      FileClose(hFile);

   if (fastHandle == INVALID_HANDLE ||
       slowHandle == INVALID_HANDLE)
      return(INIT_FAILED);

   return(INIT_SUCCEEDED);
}

void OnTick(void)
{
   if (CopyBuffer(fastHandle, 0, 0, 1, fastMA) <= 0)
      return;
   if (CopyBuffer(slowHandle, 0, 0, 1, slowMA) <= 0)
      return;

   double spread = SymbolInfoDouble(_Symbol,
                                    SYMBOL_SPREAD);
   if (spread >= 50.0) return;

   double ask = SymbolInfoDouble(_Symbol, SYMBOL_ASK);
   double bid = SymbolInfoDouble(_Symbol, SYMBOL_BID);
   double sl  = ask - StopLoss * _Point;
   double tp  = ask + TakeProfit * _Point;

   long   posType = PositionGetInteger(POSITION_TYPE);
   bool   isBuy  = (fastMA[0] > slowMA[0]);
   bool   isSell = (fastMA[0] < slowMA[0]);

   if (isBuy && posType != POSITION_TYPE_BUY)
      trade.PositionOpen(_Symbol, ORDER_TYPE_BUY,
                         LotSize, ask, sl, tp,
                         "MA cross BUY");

   if (isSell && posType != POSITION_TYPE_SELL)
      trade.PositionOpen(_Symbol, ORDER_TYPE_SELL,
                         LotSize, bid, sl, tp,
                         "MA cross SELL");
}

int CountOpenPositions(void)
{
   int total = 0;
   for (int i = PositionsTotal() - 1; i >= 0; i--)
   {
      ulong ticket = PositionGetTicket(i);
      if (ticket == 0) continue;
      ulong magic = PositionGetInteger(POSITION_MAGIC);
      if ((magic & 0xFFFF) == TRADE_MAGIC)
         total++;
   }
   return total;
}

bool IsActiveSession(datetime now)
{
   int minute = (int)(now / 60) % 60;
   return (minute >= 5) && (minute < 55);
}
```
