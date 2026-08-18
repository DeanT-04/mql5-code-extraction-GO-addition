# 06 — Known Limitations

Be brutally honest. These are the things that can go wrong or are not yet
verified.

## OCR / transcription uncertainty

- The model may misread characters, especially in dense text, small fonts, or
  low-contrast screenshots. There is no ground truth to validate against.
- `[UNCLEAR]` only appears if the model follows the prompt; it may silently
  hallucinate instead. We flag `[UNCLEAR]` when present, but we cannot detect a
  confident-but-wrong transcription.
- Transcription errors that still "look like" valid directives will be parsed
  as if correct — e.g. a misread `indicator_buffers` value. No validation
  layer exists to catch semantic errors (that is out of scope for extraction).

## Unreadable characters

- Handled only by the model writing `[UNCLEAR]`. If the model omits it, the
  error is invisible to us.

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

## Performance / memory

- Images are held in memory twice at peak (original bytes + base64 encoding +
  JSON body), roughly ~2.7x the image size for the request, plus the server's
  own copy. A 20 MiB image is ~54 MiB of transient memory in the client alone.
- Transcription of dense screenshots is slow (a VLM decoding tokens); the
  default timeout is 5 minutes for this reason.

## Not yet verified (NOT TESTED)

- The full path against a real `llama-server` + MiniCPM-V 4.6 (no model/server
  on this machine).
- Whether MiniCPM-V 4.6's `llama-server` integration returns content as a
  string or an array; both are handled in code, but only the mocked forms were
  tested.
- Behaviour with the actual `mmproj` projector and image token limits.
- Whether non-fenced prose wrappers (a model that adds plain-text preamble
  without Markdown fences) are stripped — they are NOT; only fenced blocks are
  unwrapped. If the model emits a plain-text sentence before the code and the
  code has no fence, that sentence will be treated as source text (and simply
  produce no directives, since it isn't a `#property`/`#include`).

## Other

- Single image per invocation; no batch mode.
- `--raw-out` path is written with mode `0600`, but no path-traversal checks
  are performed (it is a user-supplied CLI argument by design, same as the
  input file path).
