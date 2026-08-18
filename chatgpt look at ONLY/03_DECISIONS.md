# 03 — Decisions

## Why HTTP (rather than an embedded runtime)

The Go application talks to `llama-server` over HTTP so the model/runtime stays
externally replaceable and no ML runtime is embedded in the Go binary. HTTP is
the interface `llama-server` already exposes (`/v1/chat/completions`), so no
extra moving parts are needed. Rejected: embedding Python/PyTorch/Unsloth, or a
large Go ML framework — all contradict the "small, boring, stdlib-only" goal.

## Why llama.cpp / llama-server

`llama.cpp` is the de-facto standard for running GGUF-quantized multimodal
models (MiniCPM-V 4.6) locally with no GPU requirement, and it ships an
OpenAI-compatible HTTP server. It keeps inference external and swappable.
Rejected: Ollama and other servers were considered but llama-server matches the
"no model installation, user-provided runtime" requirement with the least
coupling.

## Why vision is isolated from `internal/extract`

`internal/vision` produces *text*; `internal/extract` parses *text*. Keeping
them separate means the deterministic parser has zero knowledge of the model,
and the vision package has zero MQL5 parsing logic — so neither can leak into
the other, and the existing parser is not rewritten.

## Why the model only transcribes

Parsing is deterministic and testable; OCR is the only thing the model is good
for here. Letting the model "helpfully" fix or restructure code would make
results non-deterministic and hide errors. The prompt therefore forbids
correction, inference, and guessing, and provides `[UNCLEAR]` for unreadable
content.

## Why model output is preserved

The raw response is the only ground truth for debugging a bad transcription. A
`Result` carries `Raw` (unmodified) alongside the cleaned `Text`, and the CLI
can dump `Raw` with `--raw-out`. Nothing is silently discarded.

## Why no Go ML framework was added

Standard library (HTTP, `encoding/json`, `encoding/base64`, `image/*`,
`bufio`/`io`) covers the entire job. A dependency was rejected on the
"stdlib can handle it cleanly" test.

## Why tests mock the vision backend

Unit tests must be deterministic and must not require a running model. The
`Transcriber` interface is the seam; `httptest.Server` drives the HTTP client
tests, and a stub drives the CLI tests.

## Why the request uses temperature 0 and `stream: false`

Deterministic transcription and a single JSON response to parse — no SSE
streaming to handle.

## Rejected alternatives that materially shaped the design

- **Embedding the model**: rejected — gigabytes of weights in the binary, plus
  a runtime dependency, violate "no automatic model installation".
- **A generic "AI framework" package**: rejected — over-engineering; this is a
  thin bridge, not a framework.
- **Resizing images to save tokens**: rejected — the spec requires preserving
  quality; the code never resizes and only enforces a maximum byte size.
- **Parsing MQL5 inside `internal/vision`**: rejected — would duplicate
  `internal/extract`.

## Post-review hardening (why)

- **Build the endpoint from `url.URL` rather than string concatenation**: a
  base URL carrying a query/fragment/path would otherwise pass scheme
  validation yet produce a malformed request URL.
- **Error on oversized responses instead of silently truncating**: a truncated
  JSON body would surface as a confusing `ErrMalformedResponse`; detecting the
  cut makes the failure explicit.
- **Reject negative/overflowing `--max-image-mb`**: the byte conversion could
  overflow and silently fall back to the default cap, hiding a user mistake.
