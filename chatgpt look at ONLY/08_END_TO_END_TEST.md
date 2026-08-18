# 08 — End-to-End Test (Real Images, Real Model)

This phase ran the complete pipeline against the **real** MiniCPM-V 4.6 model:

```
REAL IMAGE → REAL llama-server → REAL MiniCPM-V 4.6 → REAL Go client → REAL transcription → deterministic parser
```

## 1. Environment

| Field | Value |
| --- | --- |
| OS | Windows 11 (build 26200), Git Bash (MINGW64) |
| CPU | AMD Ryzen 7 PRO 3700U (4 cores / 8 threads) |
| GPU | AMD Radeon Vega 10 (integrated, 2 GB shared) — no CUDA |
| RAM | 14,222 MB total |
| Go | 1.26.5 (`CGO_ENABLED=0`) |
| llama.cpp | b10144 (Vulkan build), installed via `winget install ggml.llamacpp` |

## 2. Model + server actually used

- Model: **MiniCPM-V 4.6** (Instruct) — ~1 B params (SigLIP2-400M + Qwen3.5-0.8B).
- Quantization: **Q4_K_M** GGUF, `MiniCPM-V-4_6-Q4_K_M.gguf` (529,101,504 bytes).
- Projector: `mmproj-model-f16.gguf` (1,108,746,944 bytes).
- Both downloaded from `openbmb/MiniCPM-V-4.6-gguf` and byte-verified against the
  HF file listing.
- Server command:

```bash
llama-server \
  -m MiniCPM-V-4_6-Q4_K_M.gguf \
  --mmproj mmproj-model-f16.gguf \
  --reasoning off \
  --host 127.0.0.1 --port 8080 \
  -c 4096
```

Server log confirmed: `load_model: loaded multimodal model`, `n_slots = 4`,
`n_ctx_slot = 4096`, listening on `http://127.0.0.1:8080`.

## 3. Image inventory (measured with the real CLI)

| Image | Size (B) | Format | Width | Height | Aspect ratio |
| --- | ---: | --- | ---: | ---: | --- |
| image 1.png | 635,520 | PNG | 1918 | 1078 | 1.78 |
| image 2.png | 749,169 | PNG | 1918 | 1075 | 1.78 |
| image 3.png | 837,599 | PNG | 1918 | 1078 | 1.78 |
| image 4.png | 699,383 | PNG | 1918 | 1078 | 1.78 |

All four are ~1920×1080 screenshots of the **MetaTrader 5 "MQL5 Algo Forge"**
terminal showing a "Waka Waka EA" source file (title bars, tab numbers, log
pane, and code all visible). No accompanying `.mq5` source exists in the repo,
so exact character-level ground truth is unavailable (see 09).

## 4. Per-image results (REAL model)

Each image was run as:

```bash
extract --image "images/image N.png" --base-url http://127.0.0.1:8080 \
        --raw-out "chatgpt look at ONLY/end_to_end/image_N_raw.txt"
```

The server processed ~862 vision tokens per image (prompt eval ~24–30 tok/s,
decode ~31 tok/s on CPU), ~38–44 s per image, `truncated = 0` on every request.

### IMAGE: image 1.png — FAIL (no directives extracted)

- Exit code: 0 · ~44 s
- `[UNCLEAR]`: none (the model silently misread instead of marking).
- Parsed output: **empty** (no `#property` / `#include`).
- Why: the model transcribed `#property` as **`rproperty`** on all three
  property lines and hallucinated the title bar and terminal log:

```
6 rproperty copyright "Mr CapFree"
7 rproperty link "https://www.MrCapFree.com"
8 rproperty version "1.00"
...
Int Init(){ return(INIT_SUCCEED); }   // "int OnInit()"
...
Message MQL5 Algo Forge activated
1 personal projects found
251 public projects found
```

The `#` → `r` substitution is fatal for this tool: the parser correctly finds
nothing, but the transcription is not faithful.

### IMAGE: image 2.png — PARTIAL

- Exit code: 0 · ~43 s
- Parsed output:
  ```
  property	version	"1.00"
  property	description	"Waka Waka EA"
  include	local	Trade\Trade.mh
  ```
- The model read **two** `#property` lines correctly but **dropped the `#`** on
  the two preceding ones (`copyright "Mr CapFree"`, `property link "..."`), so
  those were lost.
- The `#include` was misread: the real directive is `<Trade/Trade.mqh>` (system,
  angle brackets, forward slash), but the model wrote `"Trade\Trade.mh"`
  (quotes + backslash + missing `q`), so the parser classified it as `local`
  with a wrong path.
- Also hallucinated `www.youtube.com - to exit full screen, press Esc` and the
  terminal log lines.

### IMAGE: image 3.png — FAIL (no directives extracted)

- Exit code: 0 · ~41 s
- Warning: `stripped Markdown fences from the response` (model wrapped output
  in a ```mql5 fence).
- Parsed output: **empty**.
- The model emitted only the `enum` blocks, misreading `enum LotSizingNum` as
  `Lotsizingum` and `enum AllowBuySell` as `AllowBuySellnum`; no `#property` or
  `#include` lines survived.

### IMAGE: image 4.png — FAIL (no directives extracted)

- Exit code: 0 · ~8 s
- Warning: `stripped Markdown fences from the response`.
- Parsed output: **empty**.
- The model emitted a fenced block of global variable declarations
  (`string SymbolName;`, `datetime LastMainUpdate;`, … `};`) — no directives in
  that region of the file, and the region itself is transcription-plausible but
  has obvious errors (`Gridopped`, `PatterValue`, `LastBuyP`, duplicated
  `LastSellGridTime`).

## 5. Raw evidence

Preserved per image under `chatgpt look at ONLY/end_to_end/`:

- `image_N_raw.txt` — complete, unmodified model response (via `--raw-out`).
- `image_N_parsed.txt` — stdout from the deterministic parser.
- `image_N_stderr.txt` — stderr diagnostics (image dims + warnings).

The earlier wire-level **stub** fixtures were moved to
`end_to_end/stub_fixtures/` so both are available for comparison.

## 6. Memory (measured)

While idle after serving all four images:

| Metric | Value |
| --- | ---: |
| Working set | 1,861 MB |
| Peak working set | 1,903 MB |
| Private (committed) bytes | 3,057 MB |

See `10_MEMORY_TEST.md`. The 4 GB target is **met** (peak working set ~1.9 GB;
committed private bytes ~3.06 GB — under 4 GB, though with less headroom than
the working-set figure suggests).

## 7. Final summary

| Image | Resolution | Model result | [UNCLEAR] | Parser | Exact match | Overall |
| --- | --- | --- | --- | --- | --- | --- |
| image 1.png | 1918×1078 | `#property`→`rproperty`, hallucinated UI | none | FAIL (0 records) | GROUND TRUTH UNAVAILABLE | FAIL |
| image 2.png | 1918×1075 | 2 lines correct, 2 `#` dropped, `#include` mangled | none | PARTIAL (3 records, 1 wrong) | GROUND TRUTH UNAVAILABLE | PARTIAL |
| image 3.png | 1918×1078 | only misread `enum` blocks | none | FAIL (0 records) | GROUND TRUTH UNAVAILABLE | FAIL |
| image 4.png | 1918×1078 | fenced variable block only | none | FAIL (0 records) | GROUND TRUTH UNAVAILABLE | FAIL |

## 8. Honest conclusion

The **mechanics** of the pipeline work end-to-end: real image → real
llama-server → real MiniCPM-V 4.6 → real Go client → real parser, with correct
`--raw-out`, `[UNCLEAR]` detection, fence-stripping, and 4 GB-respecting memory.

The **transcription accuracy** of MiniCPM-V 4.6 (Q4_K_M, CPU) on these real
MetaTrader screenshots is **poor for faithful source-code extraction**:

- `#` is frequently dropped or misread (`rproperty`), which breaks the exact
  token this tool exists to find.
- The model hallucinates UI chrome (title bars, "press Esc" hints, terminal
  log lines).
- Identifiers and punctuation are mangled (`enum LotSizingNum` → `Lotsizingum`,
  `Trade/Trade.mqh` → `Trade\Trade.mh`, `int OnInit()` → `Int Init()`).
- It does **not** use the `[UNCLEAR]` escape hatch the prompt provides — it
  silently guesses instead.

Net: **MiniCPM-V 4.6 Q4_K_M is not a reliable transcription engine for this
task** at these resolutions/this quantization on this machine. See
`09_MODEL_ACCURACY.md` for the detailed accuracy discussion and next steps.
