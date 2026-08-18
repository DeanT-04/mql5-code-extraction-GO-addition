# 05 — Model Integration

## Model expected

MiniCPM-V 4.6 (a multimodal vision-language model) in a GGUF quantization,
loaded by `llama-server` together with its `mmproj` multimodal projector.

## Runtime expected

[llama.cpp](https://github.com/ggml-org/llama.cpp) `llama-server`, started
locally, e.g.:

```bash
llama-server \
  -m minicpm-v-4.6-Q4_K_M.gguf \
  --mmproj mmproj-minicpm-v-4.6-f16.gguf \
  --host 127.0.0.1 --port 8080
```

## API endpoint

`<base-url>/v1/chat/completions` (OpenAI-compatible). Default base URL
`http://127.0.0.1:8080`.

## Request format

```json
{
  "model": "minicpm-v-4.6",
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
| `VISION_MODEL` | `--model` | `minicpm-v-4.6` |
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
  server's default context/response limit (UNCERTAIN — depends on the loaded
  model's context).
- Only one image per request (no multi-panel batch).
- Output fidelity depends entirely on the model's OCR quality.
