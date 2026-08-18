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

## Phase 2 (real-images + integration verification) — this session

### Modified (production)

| File | Why | What |
| --- | --- | --- |
| `internal/vision/types.go` | Align default with the official model id; document the model field | `DefaultModel` `minicpm-v-4.6` → `MiniCPM-V-4.6`; comment clarifies llama-server ignores it |
| `README.md` | Correct the verified server command | Real GGUF/mmproj filenames, `--reasoning off`, llama.cpp `b9049+`, 1B-param/529 MB facts |

### Created (this transparency folder)

| File | Kind |
| --- | --- |
| `chatgpt look at ONLY/08_END_TO_END_TEST.md` | documentation (image inventory, REAL per-image results, memory, conclusion) |
| `chatgpt look at ONLY/09_MODEL_ACCURACY.md` | documentation (measured accuracy: poor; GROUND TRUTH UNAVAILABLE) |
| `chatgpt look at ONLY/10_MEMORY_TEST.md` | documentation (MEASURED: ~1.9 GB peak WS / ~3.06 GB private) |
| `chatgpt look at ONLY/end_to_end/` | test evidence (REAL `image_N_raw/parsed/stderr.txt` + `stub_fixtures/`) |

### Modified (this transparency folder)

| File | Why |
| --- | --- |
| `00_IMPLEMENTATION_SUMMARY.md` | status + remaining work |
| `05_MODEL_INTEGRATION.md` | corrected model facts, filenames, `--reasoning off` |
| `06_KNOWN_LIMITATIONS.md` | `--reasoning off`, escaped-newline, Windows 0600 caveat |
| `07_RAW_AI_OUTPUT.md` | appended this session's command output |

## Phase 3 (automatic source-region preprocessing) — this session

### Created (production)

| File | Why | What |
| --- | --- | --- |
| `internal/preprocess/types.go` | Config, enhance modes, region/meta types | `Config`, `Mode`, `Region`, `Meta`, `DefaultConfig` |
| `internal/preprocess/detect.go` | Scoring-based code-region detection | Otsu → thin-run mask → gutter divider → candidate bands → scored regions |
| `internal/preprocess/transform.go` | Crop / upscale / enhance / codec | `Decode`, `EncodePNG`, `Crop`, `Scale` (nearest), `Enhance` |
| `internal/preprocess/process.go` | Pipeline + fallback | `Process(img, cfg)` with fallback marker |

### Created (tests)

| File | Why |
| --- | --- |
| `internal/preprocess/preprocess_test.go` | detection, crop, scale, enhance, process, config (92.7% coverage) |
| `cmd/extract/preprocess_test.go` | CLI flags: auto-crop, `--no-crop`, fallback, `--debug-crop`, invalid flags |

### Modified

| File | Why |
| --- | --- |
| `cmd/extract/main.go` | add preprocessing flags + `prepare()` fallback wiring |
| `README.md` | "Automatic preprocessing" section, flags table, layout, caveat |

### Created (this transparency folder)

| File | Kind |
| --- | --- |
| `chatgpt look at ONLY/11_AUTOMATIC_PREPROCESSING.md` | documentation (architecture, detection, real results) |
| `chatgpt look at ONLY/end_to_end_crop/` | cropped-image run evidence |

### Untouched

- `internal/extract`, `internal/vision` (no logic changes) — the parser and model client are unchanged.
