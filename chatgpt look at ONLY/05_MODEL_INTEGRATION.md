# 05 — Model Integration

## Model expected

MiniCPM-V 4.6 (Instruct) — a multimodal vision-language model of ~1 B params
(SigLIP2-400M vision encoder + Qwen3.5-0.8B LLM). It is deliberately small
("pocket-sized"), not a large model.

GGUF files (from `openbmb/MiniCPM-V-4.6-gguf`, verified via the HF file listing):

- `MiniCPM-V-4_6-Q4_K_M.gguf` — 529,101,504 bytes (language model, Q4_K_M)
- `mmproj-model-f16.gguf` — 1,108,746,944 bytes (vision projector, F16; required)

## Runtime expected

[llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server`, release
`b9049` or newer (MiniCPM-V 4.6 support merged in PR #22529). Started locally:

```bash
llama-server \
  -m MiniCPM-V-4_6-Q4_K_M.gguf \
  --mmproj mmproj-model-f16.gguf \
  --reasoning off \
  --host 127.0.0.1 --port 8080
```

`--reasoning off` is **mandatory** for the Instruct checkpoint: recent llama.cpp
builds default `--reasoning` to `auto`, and the v4.6 Instruct chat template
enables thinking by default, which produces broken output unless explicitly
disabled. (The separate `MiniCPM-V-4.6-Thinking` checkpoint is not used here.)
Source: the [official MiniCPM-V CookBook llama.cpp guide](https://github.com/OpenSQZ/MiniCPM-V-CookBook/blob/main/deployment/llama.cpp/minicpm-v4_6_llamacpp.md),
which states "Always pass `--reasoning off` explicitly on Instruct inference
commands" (verified against llama.cpp PR #20606, not executed on this machine).

## API endpoint

`<base-url>/v1/chat/completions` (OpenAI-compatible). Default base URL
`http://127.0.0.1:8080`.

## Request format

```json
{
  "model": "MiniCPM-V-4.6",
  "messages": [
    {
      "role": "user",
      "content": [
        { "type": "text", "text": "<transcription prompt>" },
        { "type": "image_url", "image_url": { "url": "data:image/png;base64,..." } }
      ]
    }
  ],
  "temperature": 0,
  "stream": false
}
```

The prompt is defined in `internal/vision/prompt.go`. The image is sent as a
base64 data URL; the original bytes are not resized or re-encoded.

The `model` field is informational: `llama-server` serves a single loaded model
and ignores it (it is echoed back in the response), so `MiniCPM-V-4.6` need not
match the GGUF filename.

## Response handling

The client accepts the assistant text in either of two shapes:

- string: `{"choices":[{"message":{"content":"#property ..."}}]}`
- array of parts: `{"choices":[{"message":{"content":[{"type":"text","text":"..."}]}}]}`

Text parts are concatenated. Empty content → `ErrEmptyResponse`; missing
`choices` or a non-string/non-array content → `ErrMalformedResponse`; a
non-200 status or an `{"error":{...}}` body is surfaced as an explicit error.

## Image handling

`internal/vision.Read` reads the file with a byte cap (default 20 MiB), decodes
the header via `image.DecodeConfig` to get format + dimensions, and accepts
only PNG and JPEG. Dimensions, format, and byte size are logged to stderr.

## Configuration

| Env var | CLI flag | Default |
| --- | --- | --- |
| `VISION_BASE_URL` | `--base-url` | `http://127.0.0.1:8080` |
| `VISION_MODEL` | `--model` | `MiniCPM-V-4.6` |
| `VISION_TIMEOUT` | `--timeout` | `5m` |
| `VISION_MAX_IMAGE_BYTES` | `--max-image-mb` | 20971520 (20 MiB) |

`--raw-out <file>` writes the complete, unmodified model response.

## Timeout behaviour

`VISION_TIMEOUT`/`--timeout` bounds the whole HTTP round trip via
`context.WithTimeout`. A timeout is reported as
`vision: request timed out after <d>` and wraps `context.DeadlineExceeded` so
callers can detect it with `errors.Is`.

## Limitations

- No `max_tokens` is sent, so a very long source file may be truncated by the
  server's default context/response limit (not observed: every real request
  returned `truncated = 0`).
- Only one image per request (no multi-panel batch).
- Output fidelity depends entirely on the model's OCR quality — **measured to
  be poor** for this task (see `09_MODEL_ACCURACY.md`): MiniCPM-V 4.6 Q4_K_M
  drops/mangles `#` in `#property` and hallucinates UI chrome on real MetaTrader
  screenshots.
