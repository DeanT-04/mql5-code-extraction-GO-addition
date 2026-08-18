# 13 — Prompt-Only Experiment (Literal Visual Transcription)

A controlled, single-variable experiment to answer one question:

> Does a more focused "literal visual transcription" prompt reduce the
> character / punctuation / completion / truncation errors of **MiniCPM-V 4.6
> Q4_K_M** compared with the existing baseline prompt?

Only the vision prompt text was changed. The image, detector, crop, padding,
scale, enhancement, model, quantization, server, sampling, parser and cleanup
logic are all identical to the frozen `crop + 2×` baseline.

---

## 1. Hypothesis

The model may be *interpreting* code rather than performing literal visual
transcription. A prompt that emphasises "transcribe exactly what is visible,
character by character — never correct, complete, substitute, normalise or
truncate" might reduce character substitution, punctuation substitution,
hallucinated completion, token completion and truncation.

This was explicitly **not** a claim that prompt engineering would fix the
problem — only the cheapest controlled hypothesis to test first.

## 2. Exact prompt used (new variant)

The single deliberate variant replaces `transcriptionPrompt` in
`internal/vision/prompt.go` (one edit, no other production change):

```
You are a literal visual transcription engine.

Transcribe the MQL5 source code that is actually visible in the image,
character by character, exactly as it appears.

This is transcription, not interpretation, reconstruction, or code generation.

Rules:

1. Output ONLY the source code visible in the image.
2. Do not correct, complete, or "fix" the code.
3. Do not infer or invent missing characters, lines, or identifiers.
4. Do not complete truncated identifiers or tokens.
5. Preserve every character exactly as visible: case, punctuation, and symbols.
6. In particular preserve # / \ _ . < > : ; , " ' ( ) { } [ ] exactly.
7. Do not substitute one character for another even if another would look more correct.
8. Keep / as / and \ as \; never normalize path separators.
9. Do not rewrite, shorten, or re-punctuate URLs.
10. Do not truncate long strings or long identifiers.
11. Do not transcribe UI text, title bars, tabs, toolbars, terminals, or logs.
12. Do not add Markdown fences, explanations, summaries, or surrounding text.
13. If a character cannot be reliably read, write [UNCLEAR] in its place.
14. If an entire line is unreadable, write [UNCLEAR] on that line.
15. Never silently guess.

The goal is faithful, literal transcription of the visible source code.
```

The baseline prompt (unchanged on `main`) is the 20-rule "source-code
transcription engine" text it replaces; both prompts already share the core
"transcription, not generation" idea. The new variant adds the explicit
character list, the "do not substitute / normalize / shorten / truncate"
clauses, and the "do not transcribe UI / title / toolbar / terminal / log
text" clause.

## 3. Conditions

| Field | Baseline | New |
| --- | --- | --- |
| Branch | `experiment/2x-vs-4x-upscale` (scale2 artifacts) | `experiment/01-prompt-only` (from `main` @ `e1f90e9`) |
| Change | none (original prompt) | `internal/vision/prompt.go` only |
| Command | `extract --image "images/image N.png" --scale 2` | identical |
| Detection / crop | automatic | identical |
| Padding | 16 px | identical |
| Enhancement | none | identical |
| Model | MiniCPM-V 4.6 (Instruct) Q4_K_M | identical |
| Server | `llama-server b10144`, `--reasoning off`, `-c 4096` | identical |
| Temperature | 0 | identical |
| Parser / cleanup | unchanged | unchanged |

## 4. Crop invariance (verified)

The detector produced the **identical crop** for every image (e.g.
`x=331..734 y=39..651` for image 2, `x=331..1204 y=42..448` for image 1), so
the only variable is the prompt.

## 5. Number of runs

3 runs per image × 4 images = **12 model runs** for the new prompt, compared
against the existing 3-runs-per-image baseline artifacts
(`end_to_end_scale_comparison/imageN/scale2/runM/`). No conclusion is drawn
from any single run.

## 6. Parser output (what the tool emits)

| Image | Baseline (3 runs) | New prompt (3 runs) |
| --- | --- | --- |
| 1 | `copyright`, `link`, `version` — correct ×3 | identical ×3 |
| 2 | 5 `#property` + 1 `#include` ×3 (link value varies) | 5 `#property` + 1 `#include` ×3 (link consistently truncated) |
| 3 | 0 records ×3 | 0 records ×3 |
| 4 | 0 records ×3 | 0 records ×3 |

Directive counts are unchanged. The only parser-level difference is in the
*value* of image 2's `link` (see §8).

## 7. Image-by-image results

- **Image 1** — 3/3 `#property` lines correct with the `#` preserved and the
  full URL `https://www.MrCapFree.com` intact in every run. `INIT_SUCCEEDED`
  spelled correctly 1/3, `INIT_SUCCESEDED` / `INIT_SUCCESED` 2/3 — the **same
  spread as baseline**. UI chrome ("www.youtube.com … press Esc", "Wakawaka by
  MrCapFree.mq5", "Mr CapFree") still transcribed in all 3 runs. **No change.**
- **Image 2** — all 5 `#property` lines carry a correct `#` and correct *keys*
  in every run (baseline run2 emitted `#property "link" "…"` and run3 emitted
  `#property strip`; the new prompt has **no** key/strict errors). However the
  `link` value is now `https://www.M` in **all 3 runs** — a consistent
  truncation the baseline never produced (baseline: `Mr.CapFree.mq5` /
  `MrCapFree.com` / `MrCapFree`). `#include <Trade\Trade.mqh>` is unchanged
  (`/`→`\` persists). **Mixed — cleaner keys, worse link.**
- **Image 3** — enums only (0 directives, correct). `LotSizeingEnum` typo 2/3
  (baseline 3/3), but the new prompt introduced `ExtremeriskPreset` (2/3) and
  `ThisStrategy` (2/3) where baseline had `ExtremeRiskPreset` / `IsStrategy`
  correct 3/3. **Slightly worse identifier fidelity.**
- **Image 4** — struct only (0 directives, correct). `MaxGridLotMultiplier`
  truncated in **all 3** runs (`…Multipli` / `…Multiplie`; baseline had the
  full identifier 1/3). New `date time` split-word error in run 2 (baseline
  had `OPOTriggered` instead). **No improvement on truncation.**

## 8. Punctuation comparison

- `#` — correct at both prompts in all runs on images 1 and 2. **Tie.**
- `<` `>` `"` `;` `,` `{}` — correct at both. **Tie.**
- `/` in `Trade/Trade.mqh` — **still lost** at the new prompt; it renders `\`
  in all 3 runs, identical to baseline. The explicit "keep / as /" instruction
  had **no effect**. **Tie (both wrong).**
- Quotes — one new-prompt run (image 2 run 1) dropped the closing `"` on the
  `description` value; baseline emitted balanced quotes. **Marginally worse.**

## 9. Identifier comparison

| Identifier | Baseline | New prompt |
| --- | --- | --- |
| `LotSizingEnum` (2) | `LotSizeingEnum` ×3 | `LotSizeingEnum` ×2, correct ×1 |
| `ExtremeRiskPreset` (3) | correct ×3 | `ExtremeriskPreset` ×2, correct ×1 |
| `IsStrategy` (3) | `IsStrategy` ×3 | `ThisStrategy` ×2, correct ×1 |
| `MaxGridLotMultiplier` (4) | full ×1, truncated ×2 | truncated ×3 |
| `OPTriggered` (4) | `OPOTriggered` ×1, correct ×2 | correct ×3 |
| `datetime` (4) | correct ×3 | `date time` ×1, correct ×2 |

Net identifier fidelity is **not improved** — the "do not complete / truncate /
substitute" instructions did not stop long-identifier truncation or
substitution, and two new substitution errors appeared on image 3.

## 10. Hallucination comparison

- Image 1 still transcribes the browser/overlay text `www.youtube.com … Esc`
  and the title-bar/author chrome in every run (baseline did too). The "do not
  transcribe UI / title / toolbar / terminal / log text" instruction had **no
  effect**.
- Image 2 still transcribes the tab label `WakaWaka by MrCapFree.mq5 *` (as
  `w Wakawa …` / `wawak …` / `wakaWaka …`) in every run.
- **Tie — hallucinated UI text is not reduced.**

## 11. `[UNCLEAR]` behaviour

No `[UNCLEAR]` marker was produced in any baseline or new-prompt run. The model
never uses the escape hatch even when it demonstrably cannot read a character
(it silently guesses instead). **The `[UNCLEAR]` instruction is ineffective in
practice.**

## 12. Determinism observations

The model remained non-deterministic at temperature 0 under the new prompt:
`INIT_SUCCEEDED`/`INIT_SUCCESEDED`/`INIT_SUCCESED` (image 1),
`LotSizeingEnum`/`LotSizingEnum` and `ExtremeRiskPreset`/`ExtremeriskPreset`
(image 3), `date time`/`datetime` (image 4). **The prompt does not reduce
run-to-run variance.**

## 13. Conclusion

**NO MEANINGFUL CHANGE (mixed, marginally worse).**

The literal-transcription prompt did **not** materially improve transcription.
The headline failures are unchanged or worse:

- `/`→`\` in `Trade/Trade.mqh` — unchanged (explicit instruction ignored).
- Long-identifier / URL truncation — unchanged or worse (`MaxGridLotMultiplier`
  0/3 full vs 1/3; image 2 link now consistently cut to `https://www.M`).
- UI / title-bar hallucination — unchanged.
- Non-determinism — unchanged.
- `[UNCLEAR]` — still never used.

The only positive was cleaner `#property` *keys* and the `strict` keyword on
image 2 (baseline had a quoted-key and a `strip` typo), which is outweighed by
the new URL truncation and new identifier substitutions.

**Decision: DISCARD.** Keep the original baseline prompt on `main`. The
remaining errors are model-level OCR failures that do not respond to prompt
phrasing. Do not tweak the wording further — that would violate the
one-variant rule.

## 14. Recommended next step

Continue to Experiment 2 (crop inspection) and Experiment 3 (existing
preprocessing), then compare — the prompt variable is now ruled out.
