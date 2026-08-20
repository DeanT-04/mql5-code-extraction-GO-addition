# 21 — OCR Character Fidelity / Resolution Isolation

A controlled, single-variable experiment. It answers exactly one question: **does the current
MiniCPM-V pipeline convert additional visual resolution into materially better source-code
character fidelity?** It deliberately removes YouTube, video frames, compression and acquisition
from the picture by feeding a locally generated, known-text MQL5 image through the unchanged
production pipeline at four controlled resolutions.

Branch: `experiment/08-ocr-character-fidelity` (starts from `main` `5dbb282`). No merge. `main`
is untouched. The OCR pipeline is untouched — the only tracked change on this branch is a
`.gitignore` entry (`datasets/`, `experiments/`) so local artifacts never pollute `main`.

---

## 1. Executive summary

We rendered one fixed, known MQL5 source file (111 lines, 2,956 characters) into a single master
image and downscaled that **same** master into four resolution variants, then ran each through the
**unchanged** production pipeline (auto-crop → 2× upscale → no enhancement → MiniCPM-V 4.6 Q4_K_M →
deterministic cleanup → MQL5 parser) and compared the raw and cleaned transcriptions against the
ground truth character-by-character.

The result is a **clean, monotonic resolution→fidelity curve**:

| Resolution | Character accuracy | Identifier accuracy |
| --- | ---: | ---: |
| HIGH (20 px font) | **81.8%** | **83.5%** |
| MEDIUM (10 px font) | 72.6% | 63.5% |
| 640×360-equivalent (5 px font) | 43.0% | 27.8% |
| LOW (2.5 px font) | 9.1% | 0.9% |

Character fidelity **collapses as resolution drops**, and the same model that reaches 82% on
high-resolution input produces ~9% (near-total hallucination) at the lowest resolution on
identical content. The `#property` block is transcribed verbatim at HIGH, lost entirely at MEDIUM,
and becomes `// property` at the 640×360 equivalent. Resolution is therefore the **primary
bottleneck** for the 360p regime — with one important caveat: even at HIGH the pipeline plateaus at
~82% (not ~98%), so a secondary, resolution-independent model-fidelity ceiling remains (case
flips, `_`→space, digit substitution, `&&`→`&`).

---

## 2. Hypothesis

> Does character fidelity improve materially with increased visual resolution?

Formally: as the source image resolution increases (more pixels per glyph) while model, prompt,
crop, cleanup, parser, content and encoding stay constant, does character-level transcription
accuracy increase monotonically and materially?

---

## 3. Controlled source

The source is generated locally and is known with certainty: a single Python string is both
rendered to the image **and** written verbatim to `ground_truth.txt`, so the ground truth exists
before OCR and is never derived from OCR output.

| Field | Value |
| --- | --- |
| Ground-truth location | `experiments/08-ocr-character-fidelity/ground_truth.txt` (and inline in `render_source.py`, and reproduced in the appendix below) |
| Size | **111 lines, 2,956 characters** |
| Font | **Consolas** (monospace), 20 px em, 26 px line height, 40 px margin |
| Presentation | Clean editor-like: white background `#FFFFFF`, black text `#000000`, no gutter, no UI chrome |
| Master image | `source_master.png`, **686 × 2966 px** |

**Why it is controlled:** the text is fixed by construction; every resolution variant is a LANCZOS
resample of the *same* master pixels, so only resolution changes — font, layout, colours, spacing
and content are identical by construction. No screenshot, no video, no compression, no YouTube.

**Content coverage** (deliberately mixed, realistic MQL5, not a symbol table):

- Preprocessor: `#property` (×5), `#include <Trade/Trade.mqh>`, `#define` (×3)
- Comments (`//` with `@`, `::`, apostrophe), strings (`"MA cross BUY"`, `"crossover.log"`)
- Keywords (`input int double bool void ulong long return if else for continue`), functions
  (`OnInit`, `OnTick`, `IsLongPeriod`, `CountOpenPositions`, `IsActiveSession`), variables
- API calls: `iMA`, `CopyBuffer`, `SymbolInfoDouble`, `PositionGetInteger`, `PositionGetTicket`,
  `PositionsTotal`, `FileOpen`, `FileClose`, `trade.PositionOpen`
- Enums/constants: `ENUM_TIMEFRAMES`, `ORDER_TYPE_BUY/SELL`, `POSITION_TYPE_BUY/SELL`,
  `PERIOD_H1`, `MODE_SMA`, `PRICE_CLOSE`, `SYMBOL_ASK/BID/SPREAD`, `INVALID_HANDLE`, `INIT_*`,
  `FILE_READ/WRITE/TXT`
- Operators/punctuation: `# @ < > = == != <= >= + - * / % & | ! && || _ : ; , . " ' ( ) [ ] { }`
- **Single-character stress:** `fastHandle` vs `slowHandle`, `BUY` vs `SELL`, `<=` `>=` `==`,
  leading-underscore names (`_Symbol`, `_Point`), `::`, `;` — cases where one wrong character
  changes meaning.

---

## 4. Resolution variants

Each variant is the master downscaled by an integer factor (LANCZOS). Only resolution changes.

| Variant | Downscale factor | Image dimensions | Line height | Font (em) | ≈ x-height |
| --- | ---: | --- | ---: | ---: | ---: |
| `high` | 1 | 686 × 2966 | 26 px | 20 px | ~10 px |
| `medium` | 2 | 343 × 1483 | 13 px | 10 px | ~5 px |
| `r360` (640×360-equiv) | 4 | 171 × 741 | 6.5 px | 5 px | ~2.5 px |
| `low` | 8 | 85 × 370 | 3.25 px | 2.5 px | ~1.2 px |

> **640×360 equivalence note.** The real 360p source (Experiment 07) shows code at roughly
> 8–11 px line height; the `r360` variant at 6.5 px line height is therefore at the *small*
> end of that range — a conservative (slightly harder) 360p equivalent. Interpolation puts true
> 360p fidelity between the `r360` and `medium` rows (~50–60% character accuracy), which does not
> change any conclusion below.

---

## 5. Constant variables

Explicitly confirmed unchanged across all four runs (identical flags, no per-variant tuning):

| Stage | Value |
| --- | --- |
| Crop | `internal/preprocess` auto-detect + crop, **enabled**, default settings |
| Crop padding | 16 px (default) |
| Upscale | **2×** nearest-neighbour (default) |
| Pixel enhancement | **none** (default) |
| Model | MiniCPM-V 4.6, **Q4_K_M** (`MiniCPM-V-4_6-Q4_K_M.gguf` + `mmproj-model-f16.gguf`) |
| Server | `llama-server` v10144 (`d73c1d6b2`), `--reasoning off --host 127.0.0.1 --port 8080` |
| Request | `temperature: 0`, `stream: false`, same prompt (`internal/vision/prompt.go`) |
| Timeout | 5 m (default) |
| Cleanup | deterministic `internal/vision` (fence/wrapper/gutter stripping) |
| Parser | deterministic `internal/extract` |

The only per-variant inputs are the four resolution images. No prompt edits, no `--scale` /
`--preprocess` / `--pad` / `--no-crop` overrides were used; only `--raw-out` and `--debug-crop`
(capture-only, unchanged from production) were added.

---

## 6. Results table

Primary metrics use the **cleaned** output against the **crop-visible** ground truth (characters
the cropper actually showed the model — see §7/§8); raw-vs-cleaned and full-source numbers are
noted below.

| Resolution | Source dims | Crop | Raw chars | **Char acc.** | **Line exact** | **Ident. exact** | CER | Parser | Runtime |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | --- | ---: |
| HIGH | 686×2966 | ok | 2453 | **81.8%** | 40.5% | **83.5%** | 18.2% | 5 `property` + 1 `include` | 60.1 s |
| MEDIUM | 343×1483 | ok | 2366 | 72.6% | 38.7% | 63.5% | 27.4% | 1 `include` | 54.0 s |
| 640×360 | 171×741 | ok | 2022 | 43.0% | 18.9% | 27.8% | 57.0% | 1 `include` (wrong path) | 58.6 s |
| LOW | 85×370 | ok | 417 | 9.1% | 11.7% | 0.9% | 90.9% | none | 17.9 s |

Character-error decomposition (cleaned / visible): substitutions–deletions–insertions —
HIGH 65–443–15, MEDIUM 74–607–104, 640×360 637–928–69, LOW 145–2464–0.

- **Raw vs cleaned:** the cleanup stage only strips Markdown fences (HIGH, 640×360 and LOW all
  wrapped output in ```mql5```). It changes ~12 characters; **corruption is introduced at the OCR
  stage, not the cleanup stage.**
- **Full-source vs crop-visible:** full-source accuracy is ~1–2 pts lower (HIGH 81.0%, MEDIUM
  74.3%, 640×360 43.3%, LOW 8.8%) because the cropper trims the right tail of the ~10 longest
  lines (see §8). The trend is identical.

---

## 7. Character errors

Representative actual corruption, quoted verbatim (ground truth → OCR):

**HIGH** — directives survive, but subtle character errors persist:

```
#property copyright "Copyright 2025 Experiment 08"   →  "Copyright 2025 Experiment 6"   (0 8 → 6)
#include <Trade/Trade.mqh>                           →  <Trade/Trade.mgh>               (q → g)
input int FastMAPeriod  = FAST_PERIOD;               →  fastMAPeriod                     (F → f, case)
PRICE_CLOSE                                          →  PRICE CLOSE                      (_ → space)
// ... don't edit ... use :: for scope               →  ... don't edit ... use : for ...  (-- → -, :: → :)
if (fastMA[0] > slowMA[0]) && ...                    →  ... & ...                        (&& → &)
if (CopyBuffer(...) <= 0)                            →  ... < ...                        (<= → <)
#define TRADE_MAGIC 20250801                         →  20259801                         (0 → 9)
```

**MEDIUM** — the `#property` block is **lost entirely** (0 records), plus case/underscore/digit
errors:

```
#property copyright ...   →  (absent)
iMA                        →  IMA
MODE_SMA                   →  MODE_SNA
FileOpen                   →  fopen
INIT_SUCCEEDED             →  INIT_SUCCEED
if (!IsLongPeriod())       →  if (IsLongPeriod())        (! dropped)
int minute = (int)(now / 60) % 60   →  ... * 60          (% → *)
input double StopLoss = 100.0  →  180.0                  (digit)
```

**640×360** — the one character the parser needs (`#`) is destroyed, and identifiers are garbled:

```
#property                  →  // property               (# → //)
#include <Trade/Trade.mqh> →  #include "Trade/Trade.mq5"   (< > → " ", q → 5)
#define TRADE_MAGIC 20250801 →  Refine Trade_TRAD0_MP0426481
INVALID_HANDLE             →  WZALD_MP0426481
fastHandle                 →  fasttime
```

**LOW** — total hallucination: the model produced nothing of the source, inventing
`var int target;`, `Section "Section1" { ... }`, `Block "Block1" { ... }`, `// ... (rest of the
visible code)`. Zero identifiers matched (1/115).

**Classification** (where practical): the dominant classes are **character substitution** (case,
digits, `_`↔space, `#`→`@`/`//`, `&&`→`&`, `<=`→`<`, `::`→`:`, `--`→`-`), **identifier
corruption** (`iMA`→`IMA`, `fastHandle`→`fasttime`, `INVALID_HANDLE`→garbage), **punctuation
corruption** (underscores, braces, comparison operators), **whitespace** (indentation collapse),
**line loss** (the MEDIUM `#property` block), and — at LOW — **hallucinated text**. These grow in
severity as resolution falls; at HIGH only the "soft" classes (case, underscore, digit) remain.

---

## 8. Failure location

The earliest-failure chain is the same shape at every resolution:

```
SOURCE READABLE   (the controlled image is known-legible by construction)
   ↓
CROP CORRECT      (a single code region detected at all four resolutions; 0 fallbacks)
   ↓
OCR CORRUPT       (severity scales with resolution — this is the failure)
   ↓
PARSER (faithful) (parses exactly what it was given; it is NOT the failure)
```

Per-stage verdicts:

| Stage | Verdict | Evidence |
| --- | --- | --- |
| Source | Not a failure | Content is known and legible at high resolution. |
| Crop | **Correct, but trims right tails** | One region detected at every resolution, no fallbacks. The cropper's right edge stops at ~46–49 of 55 character columns, so the ~10 longest lines lose their last ~6–9 characters; this is a constant, resolution-independent effect (~2–3% of characters) and is handled by comparing against the crop-visible ground truth. (See §11 for the cropper's band-splitting at even larger fonts.) |
| **OCR** | **Earliest and dominant failure** | Character/identifier accuracy falls 82%→9% as resolution falls. The `#` that `#property` depends on survives at HIGH and is destroyed (`//`, `@`) below it. |
| Cleanup | Not a failure | Only strips Markdown fences (~12 chars); it neither adds nor removes corruption. |
| Parser | **Correct, not a failure** | It faithfully rejects mangled directives (0 false positives) and — importantly — faithfully *accepts* corrupted ones: HIGH's 5 `property` records carry wrong values (`"Experiment 6"`, `"Trade.mgh"`). Parser "success" therefore **masks** character corruption. |

**OCR vs parser, separated (the second question):** parser failure never occurred — the parser
extracted a record whenever a `#property`/`#include` line survived transcription. Every shortfall
is an **OCR character-fidelity failure**, not a parser failure. Concrete proof: at HIGH the parser
returns `property copyright "Copyright 2025 Experiment 6"` — a *correct parse of incorrect text*.

---

## 9. Resolution analysis

**Does increasing resolution materially improve character fidelity? Yes, decisively.**

Measured character accuracy vs resolution (cleaned, crop-visible):

```
HIGH      20 px em → 81.8%
MEDIUM    10 px em → 72.6%
640×360    5 px em → 43.0%
LOW      2.5 px em →  9.1%
```

Identifier accuracy follows the same curve (83.5% → 63.5% → 27.8% → 0.9%). The relationship is
monotonic and steep at the low end: halving the linear resolution from 10 px to 5 px cuts
character accuracy by ~30 points; halving again (5 px → 2.5 px) collapses it to ~9% (hallucination
threshold). This is a **clear trend, not noise** — the same model, prompt, crop and content
produce 9× better character accuracy at 8× the linear resolution.

Two important qualifiers keep this from being a naive "bigger is better":

1. **The benefit saturates.** HIGH (20 px em) is only ~9 points above MEDIUM (10 px em), and even
   HIGH never exceeds ~82%. Beyond ~20 px the pipeline enters diminishing returns — a
   resolution-independent ceiling (case flips, `_`→space, digit substitution) takes over.
2. **The collapse is real at the 360p scale.** The 640×360-equivalent is firmly in the steep part
   of the curve (43% character, 28% identifier). This is the regime the real project operates in.

---

## 10. Practical analysis — is 640×360 viable?

**No.** At the 640×360-equivalent the pipeline reproduces only **43% of characters and 28% of
identifiers** exactly; the `#` of `#property` becomes `//`, and the single `include` it does emit
carries a wrong path (`Trade/Trade.mq5`) and the wrong classification (`local` instead of
`system`, because `<>` became `""`). Interpolating to the true 360p text size (~9 px line height,
between the `r360` and `medium` rows) yields ~50–60% character / ~40–50% identifier accuracy —
still far below "reproduce source code accurately enough to be useful".

This is not "can the model read *some* text" (it can — structure and many words survive), but
"can it reproduce *source code*", where a single wrong character invalidates a line and the parser
depends on exactly the characters (`#`, `<`, `_`) the model most reliably corrupts at this scale.
The answer to the latter is **no**, and this experiment now attributes that failure to
**resolution** rather than to some fixed property of the model.

---

## 11. Limitations

1. **Single inference per variant.** Inference is not perfectly deterministic (Experiment 07
   observed run-to-run timeouts). One run per resolution was used by design (resolution isolation
   is the objective); the numbers are representative, not a statistical distribution.
2. **640×360 equivalence is approximate and conservative.** The `r360` variant uses 6.5 px line
   height, at the small end of the real 360p code-text range (~8–11 px); true 360p fidelity is
   likely somewhat higher than the `r360` row (interpolated above).
3. **Cropper trims the right tail of the longest lines** (~46–49 of 55 columns), a constant ~2–3%
   of characters. Mitigated by comparing against the crop-visible ground truth, but the rightmost
   ~6 characters of the longest lines (e.g. the tail of `trade.PositionOpen(...)`) are never shown
   to the model.
4. **Cropper band-splits at even larger fonts.** At 28 px em / 36 px line height the cropper's
   80 px merge-gap splits the block into 5 bands (its constants are tuned for ~1080p screenshots).
   The master was therefore capped at 20 px em so a single region is detected at all resolutions.
   This means "HIGH" here is ~1080p-scale code, not an arbitrarily large render.
5. **Character metric includes whitespace.** Indentation collapse (3→2 spaces) is counted as
   deletions; the identifier metric (whitespace-independent) is the cleaner signal for code
   fidelity and shows the same trend.
6. **Ground truth is a single file** (not a corpus); it is representative but not exhaustive of
   all MQL5 constructs.

---

## 12. Final decision

**RESOLUTION IS THE PRIMARY BOTTLENECK.**

Rationale: character fidelity is a clean monotonic function of resolution (81.8% → 72.6% →
43.0% → 9.1%) with model, prompt, crop, cleanup, parser and content held constant. The failure
mode at 360p — `#property`→`// property`, `INVALID_HANDLE`→garbage — is produced by the *same
model* that transcribes the identical text at 82% when given more pixels. Resolution, not the
transcription stage in isolation, is what pushes the pipeline from "mostly correct" to "garbage"
as the source shrinks.

The one caveat that prevents an unqualified claim: a **secondary, resolution-independent
fidelity ceiling** (~82% even at HIGH, from case flips, `_`→space, and digit substitution) means
resolution is not the *only* limit — but it is the *primary* bottleneck for the 360p regime the
project actually depends on, and chasing higher resolution is the correct first lever.

---

## 13. Recommended next step

Recommend the next experiment only (not implemented here):

> **A transcription-stage ceiling experiment.** With resolution held at the HIGH level (where
> resolution is no longer the limit), vary the *transcription stage only* — e.g. compare MiniCPM-V
> 4.6 Q4_K_M against a higher-precision quantization (Q8_0 / F16) or against a slightly larger VLM
> — on this same controlled source, to measure whether the residual ~18% character-error ceiling
> (case, `_`→space, digit substitution) is a property of Q4_K_M quantization or of the model
> family. This isolates the second bottleneck the way this experiment isolated the first.

**Stop.** No pipeline optimisation, no dictionary/post-processing for `#`→`@`, no parser
loosening, no model swap, no merge, no `main` changes.

---

## Appendix — ground truth (authoritative)

`experiments/08-ocr-character-fidelity/ground_truth.txt` (2,956 chars, LF line endings):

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
