# 06 — Known Limitations

Be brutally honest. These are the things that can go wrong or are not yet
verified.

## OCR / transcription uncertainty

- The model misreads characters, especially in dense text, small fonts, or
  low-contrast screenshots. **Confirmed on the real test**: `#property` was
  read as `rproperty` / `property` (the `#` dropped), identifiers were mangled,
  and UI chrome was hallucinated. See `09_MODEL_ACCURACY.md`.
- `[UNCLEAR]` only appears if the model follows the prompt; **confirmed** it
  does not — the real run produced `[UNCLEAR]` zero times while still making
  many confident-but-wrong characters. We flag `[UNCLEAR]` when present, but we
  cannot detect a confident-but-wrong transcription.
- Transcription errors that still "look like" valid directives will be parsed
  as if correct — e.g. a misread `indicator_buffers` value. No validation
  layer exists to catch semantic errors (that is out of scope for extraction).

## Unreadable characters

- Handled only by the model writing `[UNCLEAR]`. If the model omits it, the
  error is invisible to us.

## Escaped newlines

- The MiniCPM-V 4.6 model card documents that the model sometimes outputs
  literal `\n` (backslash-n) sequences instead of real newlines. `Clean` does
  **not** convert these, so a transcription with literal `\n` would arrive at
  the parser as fewer logical lines than intended. **Not observed** in the real
  run (the model emitted real newlines); kept here as a residual risk.

## Image-size limitations

- Images larger than the configured cap (default 20 MiB) are rejected outright.
- We do **not** downscale; a very large screenshot may exceed the model's
  vision context or the server's memory, and transcription may degrade or fail.
- Only PNG and JPEG are accepted. GIF/BMP/WEBP and other formats are rejected.

## Model hallucination risk

- The model may add, remove, or "fix" lines despite the prompt. The cleaning
  step only strips fences/wrapper text; it cannot undo code-level
  hallucination.

## llama-server dependency

- Image mode fails hard if no server is running (intentional). There is no
  retry, no queueing, and no automatic server startup.
- The server must be started with `--reasoning off` for the MiniCPM-V 4.6
  Instruct checkpoint (see 05). If it is omitted, recent llama.cpp builds
  enable "thinking" from the chat template and the transcription is broken.
  This is a server-side setting; the Go client cannot force it.

## Performance / memory

- Images are held in memory twice at peak (original bytes + base64 encoding +
  JSON body), roughly ~2.7x the image size for the request, plus the server's
  own copy. A 20 MiB image is ~54 MiB of transient memory in the client alone.
- Transcription of dense screenshots is slow (a VLM decoding tokens); the
  default timeout is 5 minutes for this reason.

## Verified in the real run (was "not yet verified")

- The full path against a real `llama-server` + MiniCPM-V 4.6 was **executed**
  (llama.cpp b10144, Q4_K_M, CPU, all four repository images) — see
  `08_END_TO_END_TEST.md`. The pipeline works; transcription accuracy is poor.
- MiniCPM-V 4.6's `llama-server` integration returns content as a **plain
  string** (confirmed); the array form is still handled but was not exercised.
- The actual `mmproj` projector produced ~862 vision tokens per ~1920×1080
  image; `truncated = 0` on every request.

## Still unverified

- Whether non-fenced prose wrappers (a model that adds plain-text preamble
  without Markdown fences) are stripped — they are NOT; only fenced blocks are
  unwrapped. The real model emitted both fenced and plain-text preamble; the
  plain-text preamble (e.g. a title line, `Time …` log lines) is treated as
  source text and simply produces no directives, which can mask the model's
  wrapper text.
- Whether a higher quantization (Q8_0/F16), a cropped/higher-DPI image, or a
  different model transcribes `#` reliably.

## Other

- Single image per invocation; no batch mode.
- `--raw-out` path is written with mode `0600`, but no path-traversal checks
  are performed (it is a user-supplied CLI argument by design, same as the
  input file path).
- On Windows, the `0600` write mode is not honored by the NTFS filesystem
  (POSIX mode bits are ignored; the file inherits the default ACL). The `0600`
  restriction only takes effect on POSIX filesystems.
