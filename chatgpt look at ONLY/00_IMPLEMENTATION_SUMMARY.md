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

## Remaining work

- Verify against a real `llama-server` + MiniCPM-V 4.6 (NOT TESTED here).
- Optional: expose `max_tokens`/context-size tuning if the server truncates
  long files.
- Optional: multi-image or batch extraction.
