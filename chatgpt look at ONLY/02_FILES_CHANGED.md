# 02 — Files Changed

## Created (production)

| File | Why | What | Kind |
| --- | --- | --- | --- |
| `internal/vision/types.go` | Config, the `Transcriber` mock boundary, `Result`, sentinel errors | New package skeleton | production |
| `internal/vision/image.go` | Image loading/validation/dimensions without resizing | `Read(path, maxBytes)` using `image.DecodeConfig`; PNG/JPEG only | production |
| `internal/vision/prompt.go` | Keep the transcription prompt in one place | `Prompt()` returns the strict transcription rules | production |
| `internal/vision/client.go` | HTTP client for llama-server | `Client`, `NewClient`, `Transcribe`; OpenAI-compatible request/response; string-or-array content parsing; timeouts | production |
| `internal/vision/clean.go` | Turn raw model output into clean MQL5 text | `Clean` (fences/wrapper/[UNCLEAR]) and `Transcribe` (preserve raw + clean) | production |

## Created (tests)

| File | Why | What | Kind |
| --- | --- | --- | --- |
| `internal/vision/image_test.go` | Cover image validation | PNG/JPEG happy path, missing/invalid/empty/oversized | test |
| `internal/vision/client_test.go` | Cover HTTP client without a real server | `httptest` for success (string+array content), empty, malformed JSON, missing choices, API error, HTTP status, connection-refused, timeout | test |
| `internal/vision/clean_test.go` | Cover cleaning + pipeline | fences, wrapper text, plain text, [UNCLEAR] (case-insensitive), empty, indentation; `Transcribe` raw preservation, empty, error propagation | test |
| `internal/vision/types_test.go` | Cover config | defaults, env overrides, invalid env values ignored | test |
| `cmd/extract/image_test.go` | Cover CLI image mode | mock transcription→parser, `--raw-out`, `[UNCLEAR]` warning, missing file, invalid image, arg conflict, missing server | test |

## Modified

| File | Why | What | Kind |
| --- | --- | --- | --- |
| `cmd/extract/main.go` | Add image mode without breaking `.mq5` mode | `run` → `runApp` (injected client factory) + `runSource`/`runImage`/`emit`; new flags; image validation + raw-out + warnings | production |
| `README.md` | Document the new mode | Intro line, Layout tree, "Image / Vision Extraction" section | documentation |

## Created (this transparency folder)

| File | Kind |
| --- | --- |
| `chatgpt look at ONLY/00_IMPLEMENTATION_SUMMARY.md` … `07_RAW_AI_OUTPUT.md` | documentation (audit trail) |

## Untouched

- `internal/extract/extract.go` and `internal/extract/extract_test.go` — no changes.
- `bash/`, `.golangci.yml`, `.gitattributes`, `.gitignore`, `go.mod`, `go.sum` — no changes (no new dependencies, so `go.mod` is unchanged).
