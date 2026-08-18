# 00 — Implementation Summary

## What was implemented

A new, self-contained `internal/vision` package plus an image mode for the
existing `extract` CLI, so the tool can transcribe a screenshot of MQL5 source
code using a **local** vision-language model and feed the result through the
existing deterministic parser.

- `internal/vision/` — new package (stdlib only):
  - `types.go` — `Config` (+ `DefaultConfig`, `ConfigFromEnv`), the
    `Transcriber` interface (the mock boundary), `Result`, and sentinel errors.
  - `image.go` — `Read(path, maxBytes)` reads and validates an image (PNG/JPEG),
    parses dimensions via `image.DecodeConfig`, and never resizes or re-encodes.
  - `prompt.go` — the single transcription prompt (strict "transcribe, don't
    generate" rules, with an `[UNCLEAR]` escape hatch).
  - `client.go` — `Client` talking to `llama-server` over HTTP
    (`/v1/chat/completions`), with timeout, connection/status/JSON/content
    validation, and string-or-array content parsing.
  - `clean.go` — `Clean` (strips Markdown fences/wrapper text, detects
    `[UNCLEAR]`) and `Transcribe` (orchestrates client → clean → `Result`,
    preserving the raw response).
- `cmd/extract/` — the CLI now accepts `--image <path>` plus configuration
  flags (`--base-url`, `--model`, `--timeout`, `--max-image-mb`, `--raw-out`).
  Image mode reuses the exact same `emit`/parser code as the `.mq5` mode.
- `README.md` — new "Image / Vision Extraction" section.
- Tests for the vision package and for the image CLI mode (mocked, deterministic).
- This transparency folder (`chatgpt look at ONLY/`).

## What was NOT implemented

- No model installation or downloading (by design; the runtime is external).
- No Python/PyTorch/Unsloth runtime, no Go ML framework.
- No image preprocessing/resizing (original bytes are preserved verbatim).
- No end-to-end verification against a real `llama-server` + MiniCPM-V 4.6
  (no model/server exists on this machine) — see `04_TEST_RESULTS.md`.
- No multi-image / batch input; one image per invocation.

## Major architectural changes

The existing `internal/extract` package is **untouched**. The vision path is a
new layer that produces MQL5 *text*, which is then handed to the same parser.
`cmd/extract/main.go` was refactored from a single `run()` into `runApp()`
(with an injected vision-client factory) plus `runSource`/`runImage`/`emit`
helpers; the original `.mq5` behaviour and output format are unchanged.

## Current status

- Compiles, vets, lints (golangci-lint 0 issues), and passes `go test -cover`.
- `-race` could not be run: `CGO_ENABLED=0` on this machine (see test results).
- Default model id is now `MiniCPM-V-4.6` (was lowercase); the field is
  informational (llama-server ignores it).
- **Real end-to-end test executed** (llama.cpp b10144 + MiniCPM-V 4.6 Q4_K_M,
  CPU, all four repository images): the pipeline works, but transcription
  accuracy is poor (`#property` → `rproperty`, hallucinated UI). See
  `08_END_TO_END_TEST.md` and `09_MODEL_ACCURACY.md`.

## Remaining work

- Improve transcription accuracy (not attempted here — see
  `09_MODEL_ACCURACY.md` §"Recommendation"): re-test at Q8_0/F16, on IDE-only
  higher-DPI crops, or with a different model.
- Optional: expose `max_tokens`/context-size tuning if the server truncates
  long files.
- Optional: multi-image or batch extraction.

---

# Phase 3 — Automatic source-region preprocessing

## What was implemented

A new stdlib-only `internal/preprocess` package that automatically locates the
MQL5 editor region of a screenshot, crops it, and upscales it (default 2×)
before the image reaches the vision model. It is wired into `cmd/extract`
image mode behind flags (`--no-crop`, `--scale`, `--pad`, `--preprocess`,
`--debug-crop`), with a safe fallback to the original image whenever detection
fails. The vision client and the deterministic parser are unchanged.

## What was NOT implemented / changed

- No model replacement; MiniCPM-V 4.6 is still the transcription engine.
- No changes to `internal/extract` (parser) or `internal/vision` (client).
- No hard-coded rectangles for the four screenshots; detection is generic.
- No third-party dependencies; the detector uses only `image/*` and math.

## Current status

- Detection validated on the four real screenshots (gutter found at x≈331 in
  all four; code region captured without clipping).
- Unit tests pass (`internal/preprocess` 92.7% coverage; `cmd/extract` 88.0%).
- Real cropped-image model re-run recorded under `end_to_end_crop/` — see
  `11_AUTOMATIC_PREPROCESSING.md`.

## Remaining work

- Judge whether crop+upscale materially improves transcription (see 11 §8–9).
- If not, the bottleneck is model capacity/quantisation, not resolution; the
  next step is a Q8_0/F16 (or larger model) re-test.
