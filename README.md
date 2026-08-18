# mql5-code-extraction-GO-addition

Minimal, secure, dependency-free Go tool that extracts `#property` and `#include` directives from MQL5 source files (indicators, EAs, scripts). It can also transcribe a screenshot of MQL5 code via a local vision-language model and run the same deterministic parser over the result. Zero third-party dependencies — standard library only.

## Quick start

```bash
./bash/setup.sh        # once: install golangci-lint + goimports (optional but recommended)
./bash/dev.sh          # full dev loop: format + vet + lint + race tests + build
./bash/git-push.sh     # stage → checks → commit → push (auto message; use -m "msg" for your own)
go run ./cmd/extract path/to/indicator.mq5
```

`extract` prints tab-separated records, one per directive:

```
property	indicator_buffers	4
property	indicator_color1	clrDodgerBlue
include	system	Trade/Trade.mqh
include	local	MyHeader.mqh
```

## Requirements

- Go 1.26+ (latest stable)
- bash (Git Bash on Windows, or any POSIX shell)

## Layout

```
.
├── bash/                  # dev scripts (dev.sh = checks, git-push.sh = git pipeline, setup.sh = toolchain)
├── cmd/
│   └── extract/           # CLI entry point (flags, exit codes, stdout/stderr)
├── internal/
│   ├── extract/           # pure parsing logic, no external deps
│   ├── preprocess/        # automatic code-region detection + crop + upscale
│   └── vision/            # image → local vision model → MQL5 text (HTTP client)
├── .golangci.yml          # lint config (gosec + standard linters)
├── .gitignore
└── AGENTS.md              # project conventions loaded into agent sessions
```

## Image / Vision Extraction

`extract` can also read an image (a screenshot of MQL5 source — an IDE window,
terminal, documentation page, etc.), send it to a local vision-language model,
and extract the same metadata from the transcription.

```bash
extract --image screenshot.png
```

The pipeline is:

```
image
  → automatic source-region detection + crop + upscale (internal/preprocess)
  → local vision model (transcription)
  → MQL5 source text
  → existing deterministic parser (internal/extract)
  → #property / #include records
```

By default the tool **automatically locates the code region of the screenshot,
crops it, and upscales it 2×** before sending it to the model — no manual
rectangle drawing. See "Automatic preprocessing" below. The original-image path
is preserved and can be selected with `--no-crop`.

The model is only a **transcription engine**. It is told to reproduce the
visible source code verbatim (indentation, casing, comments, directives) and
never to explain, summarize, fix, or otherwise rewrite it. All metadata
extraction is still performed by the deterministic Go parser in
`internal/extract`, so the AI never decides what the metadata *means*.

### Model server requirement

Image mode requires an external, locally-running vision server. The tool does
**not** download or install models, and it never will.

* Runtime: [llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server`,
  release `b9049` or newer (MiniCPM-V 4.6 support landed in PR #22529).
* Model: [MiniCPM-V 4.6](https://huggingface.co/openbmb/MiniCPM-V-4.6) — a
  ~1 B-parameter model (SigLIP2-400M vision encoder + Qwen3.5-0.8B LLM), not a
  large model. The Q4_K_M GGUF is ~529 MB plus the ~1.11 GB vision projector.
  Measured on this project's real test: ~1.9 GB peak working set
  (~3.1 GB committed) — see `chatgpt look at ONLY/10_MEMORY_TEST.md`.
* Files: download the language-model GGUF **and** the vision projector from
  [`openbmb/MiniCPM-V-4.6-gguf`](https://huggingface.co/openbmb/MiniCPM-V-4.6-gguf):
  - `MiniCPM-V-4_6-Q4_K_M.gguf` (529 MB)
  - `mmproj-model-f16.gguf` (vision projector, 1.11 GB; required)
* Endpoint: the OpenAI-compatible `/v1/chat/completions` route (used by default).

Start the server (run before extracting from images). **`--reasoning off` is
required** — the Instruct checkpoint's chat template enables "thinking" by
default in recent llama.cpp builds and produces broken output without it:

```bash
llama-server \
  -m MiniCPM-V-4_6-Q4_K_M.gguf \
  --mmproj mmproj-model-f16.gguf \
  --reasoning off \
  --host 127.0.0.1 --port 8080
```

The `--model` value the Go program sends is informational: `llama-server`
serves the single loaded model and ignores the `model` field, so the default
`MiniCPM-V-4.6` need not match the GGUF filename.

### Configuration

Defaults are sensible; override with environment variables or CLI flags
(flags win over environment). No machine-specific values are hard-coded.

| Environment variable | CLI flag | Default |
| --- | --- | --- |
| `VISION_BASE_URL` | `--base-url` | `http://127.0.0.1:8080` |
| `VISION_MODEL` | `--model` | `MiniCPM-V-4.6` |
| `VISION_TIMEOUT` | `--timeout` | `5m` |
| `VISION_MAX_IMAGE_BYTES` | `--max-image-mb` | `20971520` (20 MiB) |

`--raw-out <file>` writes the model's complete, unmodified response to a file
for debugging/audit. Image dimensions, format, and byte size are logged to
stderr; the image is never resized or re-encoded, and nothing is silently
downscaled.

`--max-image-mb` is expressed in MiB while `VISION_MAX_IMAGE_BYTES` is in
bytes; both set the same size limit.

### Automatic preprocessing

Image mode automatically prepares the screenshot before transcription. The
stage lives in `internal/preprocess` and is independent of the vision client:

1. **Detect** the source-code region: dark text strokes are separated from
   solid UI chrome (title bars, tab bars, terminal pane) with an Otsu
   threshold and a thin-run mask; the editor gutter divider marks the left
   edge (skipping a file-tree sidebar), and candidate vertical bands are
   scored on height, line count, spacing regularity and left alignment.
2. **Crop** tightly with a configurable padding margin, clamped to the image
   bounds so characters are never clipped.
3. **Upscale** (nearest-neighbour, crisp for code) so the code text occupies
   more of the vision model's input.

This is a cheap, deterministic computer-vision stage — not the model. If no
credible region is found (or the image is too small), the tool logs a
diagnostic and **falls back to the original image**, so preprocessing is an
optimisation, never a failure point.

The preprocessing flags (CLI-only, no environment variables):

| CLI flag | Default | Meaning |
| --- | --- | --- |
| `--no-crop` | off | send the original image unchanged |
| `--scale` | `2` | integer upscale factor, `1..4` (`1` = none) |
| `--pad` | `16` | padding pixels around the detected region |
| `--preprocess` | `none` | pixel enhancement: `none`, `gray`, `contrast`, `sharpen`, `threshold` |
| `--debug-crop` | *(unset)* | write the prepared image to a file for inspection |

The crop coordinates, padding, scale and output dimensions are logged to
stderr (e.g. `crop: x=331..734 y=39..651 (404x613) +16px x2 => 872x1290 png`),
and `--debug-crop` saves the exact bytes that were sent to the model so the
detection can be checked visually.

The A/B/C/D comparison used during evaluation is expressed with flags:

* A — original full screenshot: `--no-crop`
* B — crop, no upscale: `--scale 1`
* C — crop + 2× upscale (default): *(no flags)*
* D — crop + 4× upscale: `--scale 4`

### Failure modes

* missing/unreadable/unsupported image (PNG and JPEG are supported)
* `llama-server` not running or unreachable
* HTTP timeout (see `VISION_TIMEOUT`)
* malformed or empty model response
* a transcription containing `[UNCLEAR]` markers (reported as a warning;
  extraction proceeds with what could be read)

Each of these fails explicitly on stderr with a non-zero exit code rather than
producing a quietly empty result. On a successful transcription, the raw model
output can be saved with `--raw-out`.

> **Accuracy caveat (measured).** On this project's real screenshots,
> MiniCPM-V 4.6 Q4_K_M frequently drops or mangles the `#` in `#property`
> (e.g. `rproperty`) and hallucinates UI chrome, so transcription fidelity is
> poor for this task. The automatic crop-and-upscale stage (this phase)
> **materially improves `#property`** — image 1 went from `rproperty`/0 records
> to all three `#property` lines correct — but it does **not** fix `#include`
> path punctuation (`Trade/Trade.mqh` is still read with the `/` missing) or the
> model's run-to-run non-determinism. See `chatgpt look at ONLY/09_MODEL_ACCURACY.md`
> and `chatgpt look at ONLY/11_AUTOMATIC_PREPROCESSING.md`.

## Testing

```bash
go test -race -cover ./...
```

All exported functions in `internal/extract` have table-driven tests, including edge cases (CRLF input, comments, case-insensitivity, oversized lines).
