# 15 — Existing Preprocessing Modes

A controlled, single-variable experiment comparing the **five already-existing**
preprocessing modes (`none`, `gray`, `contrast`, `sharpen`, `threshold`) against
the same MiniCPM-V 4.6 Q4_K_M transcription task. No new preprocessing mode, no
new dependency, no detector/crop/scale/prompt/model/parser change.

This branch starts from `main`. The baseline prompt, detector, crop, scale
(2×), padding (16 px) and server are all unchanged; only `--preprocess` varies.

---

## 1. Hypothesis

One existing lightweight preprocessing mode may make the code characters easier
for the Q4_K_M model to read, at essentially zero cost (no new subsystem).

## 2. Test matrix

`crop + 2× + <mode>` for each of `none`, `gray`, `contrast`, `sharpen`,
`threshold`, on the same four screenshots.

| Field | Value |
| --- | --- |
| Command | `extract --image "images/image N.png" --scale 2 [--preprocess <mode>]` |
| Model | MiniCPM-V 4.6 (Instruct) Q4_K_M |
| Server | `llama-server b10144`, `--reasoning off`, `-c 4096` |
| Temperature | 0 |
| Detector / crop / padding | unchanged (identical crop for every mode) |
| Parser / cleanup | unchanged |

## 3. Number of runs

3 runs per image per mode = **4 × 5 × 3 = 60 model runs** (all `exit=0`).
Because the model is non-deterministic at temperature 0, each condition is
judged across its 3 repeats, and no conclusion is drawn from a single run.

## 4. Per-image directive results (parser output)

| Image | Expected | none | gray | contrast | sharpen | threshold |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | 3 `#property` | **3/3** | 1/3 (2 empty) | 2/3 (1 missing `copyright`) | 2/3 (1 empty) | 3/3 (1 URL truncated) |
| 2 | 5 `#property` + 1 `#include` | 0/3 | **3/3** (`string` typo, URL cut) | 0/3 | **3/3** (include path mangled) | 0/3 (line-number periods) |
| 3 | 0 (enums) | 0 ✓ | 0 ✓ | 0 ✓ | 0 ✓ | 0 ✓ |
| 4 | 0 (struct) | 0 ✓ | 0 ✓ | 0 ✓ | 0 ✓ | 0 ✓ |

Images 3 and 4 contain no directives, so 0 records is correct there; they are
compared on raw transcription quality (§6).

## 5. Per-mode directive behaviour

- **none (baseline)** — clean 3/3 on image 1 (full URL every run). On image 2
  this session the model dropped the `#property` keyword in all 3 runs
  (`copyright "…"`, `link "…"` with no `#property` prefix), giving 0 records.
  This is a **non-determinism artifact, not a baseline defect**: the identical
  command produced 5/5 `#property` + 1 `#include` in report 12.
- **gray** — recovered image 2 (5/5 + include) but consistently misread
  `strict` as `string`, truncated the link URL to `https://www.M`, and produced
  **empty output on 2/3 image-1 runs**.
- **contrast** — dropped `#property` on image 2 (0/3) and missed `copyright`
  once on image 1.
- **sharpen** — recovered image 2 (5/5 + include, `strict` correct) but badly
  mangled the include path (`Trade-trade.mqh`, `Trade-tradeqh`,
  `Trade TRADE. mhq`), truncated the URL, and produced empty output on 1/3
  image-1 runs.
- **threshold** — the raw output actually **contains all 5 `#property` lines**,
  but the binarized gutter made the model emit line numbers with a trailing
  period (`6. #property …`), which the existing `stripLineNumbers` cleanup does
  not strip. The parser therefore matched **0 directives on all 3 image-2
  runs**. This is a thin-character regression that defeats extraction.

## 6. Identifier fidelity (raw, non-directive)

### Image 3 (enums) — correct occurrences out of 3 runs

| Mode | `LotSizingEnum` | `ExtremeRiskPreset` | `AllowSell2` | `IsStrategy` |
| --- | --- | --- | --- | --- |
| none | 0/3 | 3/3 | 3/3 | 3/3 |
| gray | 0/3 | 3/3 | 3/3 | 3/3 |
| contrast | 1/3 | 2/3 | 3/3 | 3/3 |
| sharpen | 0/3 | 3/3 | 2/3 | 2/3 |
| threshold | 0/3 | 3/3 | **1/3** | 3/3 |

### Image 4 (struct) — full `MaxGridLotMultiplier` out of 3 runs

| Mode | full `MaxGridLotMultiplier` |
| --- | --- |
| none | 1/3 (truncated `…Multipli` ×2) |
| gray | 0/3 (`…Multipli` / `…Multiple` / `…Multiply`) |
| contrast | 0/3 (`…Multiplie` / `…Multiple` ×2) |
| sharpen | 0/3 (`…Multipli` / `…Multiplie` / `…Multiple`) |
| threshold | **3/3** (full) |

`threshold` is the **only** mode that repeatably fixed the long-identifier
truncation, and it also read `OPTriggered` and `datetime` correctly 3/3. But
this gain is on a struct-field name the parser does not use, and it is paired
with the image-2 directive-parsing regression (§5).

## 7. Punctuation / `#include` path

The `/` in `Trade/Trade.mqh` is lost or mangled in **every** mode — none
recovers it:

- none: `Trade trade.mqh` / `TradeTrade.mqh` (no `#` prefix either this session)
- gray: `Trade\Trade.mqh` (2/3), `TradeTrade.mqh` (1/3)
- contrast: `Trade.Trade.mqh` / `TradeTrade.mqh` / `Trade\Trade.mqh`
- sharpen: `Trade-trade.mqh` / `Trade-tradeqh` / `Trade TRADE. mhq`
- threshold: `Trade\Trade.mqh` (2/3, but line-number periods broke parsing)

No preprocessing mode improves the `/`↔`\` error; `sharpen` makes it worse.

## 8. Hallucination

All modes still hallucinate UI/title-bar text (e.g. `WakaWaka by MrCapFree.mq5 *`,
`www`). No mode reduces it.

## 9. Runtime observations

Steady-state 10–12 s per run regardless of mode; first-run warm-ups 34–42 s.
One `sharpen` run hit a transient 169 s outlier (server stall), not a mode
characteristic. No meaningful per-mode runtime difference.

## 10. Final ranking

1. **none** — best overall; its only failure is non-determinism, not the mode.
2. **threshold** — helps long identifiers but breaks directive parsing on the
   most directive-dense image (thin-character regression).
3. **gray** — recovers image 2 but misreads `strict` and truncates URLs.
4. **sharpen** — mangles include paths and adds empty runs.
5. **contrast** — drops `#property` with no compensating gain.

## 11. Conclusion

**NONE IS BEST — preprocessing does not provide a repeatable net improvement,
and the frozen `crop + 2× + none` baseline should be kept.**

The experiment reproduces exactly the failure the rules warned about: the
binarizing/thresholding modes improve *large* glyphs (image 4's long identifier)
while destroying *thin* punctuation and the gutter, which is a net regression.
No existing mode produces a repeatable improvement across meaningful cases, and
several (`gray`, `sharpen`) introduce new empty-output failures. The `/`→`\`
include error — the single most consequential remaining bug — is untouched by
every mode.

Two secondary findings:

1. **Non-determinism dominates.** Re-running the frozen `none` baseline this
   session yielded 0/3 directives on image 2, versus 5/5 in report 12 under
   identical settings. This caveats any single-session A/B comparison.
2. **The `threshold`/gutter interaction is a cleanup gap, not a preprocessing
   win.** `stripLineNumbers` handles `"6 "`, `"6#"`, `"6//"` but not `"6."`,
   so a binarized gutter defeats the parser. Fixing that would be a *separate*
   experiment (parser/cleanup), out of scope here.

## 12. Recommendation

Keep `none` as the default. Do not adopt any preprocessing mode. The remaining
errors are model-level (see reports 12–13) and are not addressable by these
existing modes.
