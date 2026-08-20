# 17 — Parser / Cleanup Robustness

A controlled, single-variable experiment testing one hypothesis: can the
existing deterministic cleanup/parser safely tolerate a clearly identifiable
editor line-number formatting artefact (`N. ` — digit + period) **without
attempting to correct any actual source-code character**?

Branch: `experiment/04-parser-cleanup-robustness` (starts from `main` `e1f90e9`).
No merge. `main` is untouched.

---

## 1. Hypothesis

Some model outputs contain obvious editor/UI formatting artefacts that prevent
otherwise useful source code from being parsed. The existing cleanup already
strips the gutter shapes `6 #property`, `6#property`, and `6//#property`, but
not the shape

```
6. #property
```

which the model actually emitted under `--preprocess threshold` (report 15 §5).
The question is whether `stripLineNumbers` can be made tolerant of this
`digit + period` gutter format deterministically, without ever altering
uncertain source characters.

This is **not** an OCR-correction experiment. Slash correction, identifier
completion, URL completion, punctuation correction, etc. are all out of scope.

## 2. Baseline (frozen, unchanged)

```
screenshot
  → automatic source-region detection + crop
  → 2× nearest-neighbour upscale
  → no enhancement (--preprocess none)
  → MiniCPM-V 4.6 Q4_K_M (llama-server b10144, --reasoning off, -c 4096, temp 0)
  → original transcription prompt
  → vision.Clean (stripWrapper → stripLineNumbers)
  → deterministic MQL5 parser (internal/extract)
```

`main` is at `e1f90e9` and was **not modified** by this experiment.

## 3. Existing implementation

Cleanup happens **before** parsing, and only in image mode (the `.mq5` file
path reads the source directly and never runs `Clean`):

```
vision.Transcribe
  → Clean(raw)                       internal/vision/clean.go
      → stripWrapper                 strips blank lines / fences / wrapper text
      → stripLineNumbers             strips gutter line numbers
  → emit(res.Text)                   cmd/extract/main.go
      → extract.Properties / Includes  internal/extract (no line-number logic)
```

`stripLineNumbers` (frozen `main`) splits the text into lines and, per line:

1. trims leading whitespace and counts the leading run of decimal digits;
2. if there are no digits, or the digits run to the end of line, leaves it;
3. otherwise strips the digit run when it is followed by:
   - whitespace (`"6 #property"`, `"12 CTrade Trade;"`), or
   - a directive (`"12#include"`), or
   - a comment (`"5 //+..."`).

The parser itself (`internal/extract`) performs no line-number handling: a
directive must start (after trimming) with `#property` / `#include`. So a line
that still carries a `6. ` prefix is silently rejected. Diagnostics already
exist and are adequate: `Result.Raw` preserves the unmodified response,
`Result.Warnings` reports `"stripped line numbers from the response"`, and
`Result.Unclear` surfaces `[UNCLEAR]` markers.

## 4. Artefact catalogue

Assembled from the real MiniCPM-V raw outputs in `end_to_end/`,
`end_to_end_crop/`, and the experiment-03 `end_to_end_preprocessing/` runs.

| Artefact | Example (observed) | Clearly noise? | Current handling | Safe to remove? |
|---|---|---|---|---|
| Gutter number + space | `6 #property copyright "…"` (gray/sharpen) | Yes | Stripped | Yes (already) |
| Gutter number + space before identifier | `12 CTrade Trade;` | Yes | Stripped | Yes (already) |
| Glued gutter number + directive | `12#include <Trade/Trade.mqh>` | Yes | Stripped | Yes (already) |
| Glued gutter number + comment | `5 //+…` | Yes | Stripped | Yes (already) |
| **Gutter number + period + space** | `6. #property copyright "…"`, `11. #include <Trade\Trade.mqh>` (threshold) | **Yes** | **NOT stripped → directive dropped** | **Yes (this change)** |
| Bare gutter fragment | `5.` (threshold) | Yes | Left as-is | No need (harmless) |
| Markdown fence | `` ```mql5 … ``` `` | Yes | Stripped | Yes (already) |
| Wrapper text around fence | `Here is the code:` | Yes | Stripped | Yes (already) |
| Float literal | `3.14`, `1.5`, `10.0`, `1.5f` | No (source) | Preserved | N/A — must preserve |
| Bare integer | `123` | Ambiguous | Preserved | N/A — must preserve |
| Dropped `#` | `copyright "Mr CapFree"` (none) | No (OCR error) | Preserved | MUST NOT fix |
| Slash → backslash | `Trade\Trade.mqh` | No (OCR error) | Preserved | MUST NOT fix |
| Truncated URL | `https://www.j` | No (OCR error) | Preserved | MUST NOT fix |
| Truncated identifier | `MaxGridLotMultipli` | No (OCR error) | Preserved | MUST NOT fix |
| Hallucinated UI/title text | `WakaWaka by MrCapfree.mq5 *`, `www` | Yes but not reliably distinguishable | Preserved | No (out of scope) |

The only new, confirmed, mechanically distinguishable artefact is the
`digit + period + whitespace/#///` gutter shape.

## 5. Proposed change

One function, `stripLineNumbers` in `internal/vision/clean.go`. After counting
the leading digit run, it now consumes a single following period **only when
the period is the gutter separator and not part of a numeric literal**:

```go
if trimmed[j] == '.' {
    if j+1 >= len(trimmed) || (trimmed[j+1] >= '0' && trimmed[j+1] <= '9') {
        continue // "3.14", "1.5f", "10.0", and bare "6." are left alone
    }
    j++ // consume the period, then fall through to the existing cases
}
```

The existing switch (whitespace / `#` / `//`) then strips the prefix exactly as
before. Net effect, uniformly with the already-established `digits + whitespace`
rule:

```
"6. #property"   → "#property"
"11. #include"   → "#include"
"123. int foo()" → "int foo()"
"6.#property"    → "#property"
"6.//comment"    → "//comment"

"3.14"  → "3.14"   (unchanged)
"1.5"   → "1.5"    (unchanged)
"10.0"  → "10.0"   (unchanged)
"1.5f"  → "1.5f"   (unchanged)
"6."    → "6."     (unchanged)
```

Nothing else changed: no parser, prompt, crop, scale, preprocessing, model,
server, or sampling change. No new package, dependency, or abstraction.

## 6. Tests

All in `internal/vision/clean_test.go`, using the existing `Clean` +
`slices` pattern (no new infrastructure).

**Positive**

- `TestCleanStripsPeriodLineNumbers` — `5.` / `6. #property copyright "…"` /
  `11. #include <Trade/Trade.mqh>` / `12. int OnInit() { return 0; }` →
  `5.` preserved, the other three stripped; warning emitted.

**Negative**

- `TestCleanPreservesNumericLiterals` — `3.14`, `1.5`, `10.0`, `2.0`,
  `1.5f`, `0.5` all unchanged; no warning.
- `TestCleanPeriodBeforeCommentIsGutter` — documents the one genuinely
  ambiguous shape, `1. // comment` → `// comment`, and why it cannot affect
  extraction (comment lines produce no directive output).

**Regression**

- The existing `TestCleanStripsLineNumbers`,
  `TestCleanLeavesBareNumbersAndIdentifiersAlone`, and all other `TestClean*`
  tests are unchanged and still pass, so the established `N `/`N#`/`N//`
  behaviour and the plain-text / fence / wrapper / [UNCLEAR] behaviour are
  preserved.

## 7. Real model output comparison

Input: the **verbatim** `image2/threshold/run1` raw model output (MiniCPM-V 4.6
Q4_K_M, real run), which carries the `N. ` gutter. The baseline path is the
frozen `stripLineNumbers`; the experiment path is the new `Clean`.

```
RAW (model):
    6. #property copyright "Mr CapFree"
    7. #property link "https://www.j"
    8. #property version "1.00"
    9. #property strip
    10. #property description "Waka Waka B"
    11. #include <Trade\Trade.mqh>
    12. #include <Trade.mqh>
    ...

BASELINE (old stripLineNumbers):
    6. #property copyright "Mr CapFree"     ← prefix NOT stripped
    7. #property link "https://www.j"
    ...

EXPERIMENT (new Clean):
    #property copyright "Mr CapFree"
    #property link "https://www.j"
    #property version "1.00"
    #property strip
    #property description "Waka Waka B"
    #include <Trade\Trade.mqh>
    #include <Trade.mqh>

BASELINE parser result:  0 property + 0 include = 0 records
EXPERIMENT parser result: 5 property + 2 include = 7 records
    property  copyright    "Mr CapFree"
    property  link         "https://www.j"
    property  version      "1.00"
    property  strip
    property  description  "Waka Waka B"
    include   system       Trade\Trade.mqh
    include   system       Trade.mqh
```

The recovery is genuine: the model **had already produced** all five
`#property` lines and both `#include` lines; the `N. ` prefix was the only
thing blocking them.

The out-of-scope model errors are preserved verbatim in the experiment output,
exactly as the safety rules require: `https://www.j` (truncated URL),
`strip` (misread `strict`), and `Trade\Trade.mqh` (`/`→`\`) are **not**
"corrected".

## 8. Results

- **Improvements:** the `N. ` gutter no longer defeats extraction. On the real
  threshold output the parser went from 0 to 7 records, recovering information
  the model had already produced. This holds across all three threshold runs
  (run1–run3 all carry the same `N. ` shape and all previously parsed to 0).
- **Regressions:** none. Full suite passes (see below). Numeric literals,
  bare numbers, and the `.mq5` file mode are unaffected.
- **Unchanged behaviour:** the frozen `none` baseline never emits `N. ` in the
  observed data (it emits `N ` or drops the `#` entirely), so for the current
  production pipeline the change is a **no-op**. The benefit is defensive: it
  only materialises if/when a gutter with a period is transcribed.

Verification (this machine has no C toolchain, so `-race` is unavailable and
`./bash/dev.sh` falls back to plain `go test`, as documented):

```
$ ./bash/dev.sh
==> format  (clean)
==> vet     (clean)
==> lint    0 issues.
==> test    ok  .../cmd/extract           88.0% of statements
            ok  .../internal/extract     93.2% of statements
            ok  .../internal/preprocess  92.8% of statements
            ok  .../internal/vision      90.4% of statements
==> build   (clean)
==> tidy    (clean)
==> done ✔  all checks passed
```

## 9. Safety analysis

What legitimate source content could the change affect?

- **Numeric literals — protected.** The guard `trimmed[j+1]` is a digit ⇒
  leave alone means `3.14`, `1.5`, `10.0`, `1.5f`, `0.5` are never touched.
  A leading digit run followed by a period followed by another digit is a
  number, not a gutter.
- **Bare `N.` — protected.** `6.` with nothing after the period is left alone.
- **The one ambiguous shape — `1. // comment`.** This reads either as the
  float literal `1.` followed by a comment, or as gutter line `1.` before a
  commented line. The change treats it as a gutter, **exactly as the existing
  code already treats `1 // comment`** (digits + whitespace). It introduces no
  new class of ambiguity — it only extends the established rule to the
  period form. And because comment lines produce no directive output, this
  decision cannot change what the parser extracts.
- **`.mq5` file mode — unaffected.** `Clean` only runs on image transcription;
  a real source file is parsed directly, so a genuine `1. // comment` in a
  source file is never touched.
- **No repair, no inference.** The change never rewrites `\`→`/`, `O`→`0`,
  `l`→`1`, `strip`→`strict`, truncated URLs, or truncated identifiers. It only
  deletes a leading digit-run-plus-period prefix, which is mechanical and
  content-agnostic.

The change removes a formatting artefact whose structure is clearly
recognisable (digits + period + separator), does not require understanding the
programmer's intent, cannot reasonably destroy legitimate code under the
supported screenshot format (a gutter number), is deterministic, and is
explained in one comment block.

## 10. Conclusion

**KEEP.**

Every success criterion is met: a real, observed artefact (`N. `); a
deterministic recognition rule (period not followed by a digit); a
deterministic transformation (strip the prefix); tests proving numeric
literals and bare numbers are preserved; a measurable improvement in parser
acceptance (0 → 7 records on real model output); no regressions; and no
architectural complexity beyond one small function edit.

The one honest caveat: the change is a **no-op for the frozen `none` baseline**,
because `none` does not emit `N. ` in the observed data. Its value is defensive
robustness — the model demonstrably *can* emit this gutter shape, and when it
does, the parser now recovers the source the model actually produced instead of
silently dropping it.

## 11. Recommendation

Adopt the one-line `stripLineNumbers` extension (merge it) as a safe, minimal,
zero-regression defensive robustness improvement — while accepting explicitly
that it does not change the frozen production baseline's output and only pays
off when the model transcribes a period-bearing gutter. It should not be
treated as an OCR-accuracy fix, and no further cleanup "repair" rules should be
added on its back.
