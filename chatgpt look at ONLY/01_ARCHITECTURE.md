# 01 — Architecture

## Implemented architecture

```
CLI (cmd/extract)
 |
 +-- .mq5 file ----------------> internal/extract ----------------> records
 |                                                                  (stdout)
 +-- image file (--image)
        |
        v
   internal/vision.Read          validate + dimensions (PNG/JPEG, size cap)
        |
        v
   internal/vision.Transcribe    Transcriber interface
        |                             |
        |                             v
        |                        vision.Client (HTTP)
        |                             |
        |                             v
        |                        llama-server (local)
        |                             |
        |                             v
        |                        VLM output (raw transcription)
        |                             |
        v                             v
   internal/vision.Clean         strip fences/wrapper, detect [UNCLEAR]
        |
        v
   MQL5 source text ([]byte)
        |
        v
   internal/extract.Properties / .Includes   (SAME parser as .mq5 mode)
        |
        v
   tab-separated records (stdout)
```

Key point: the vision model is a **transcription engine only**. It turns an
image into MQL5 text; it never interprets or restructures metadata. The
deterministic parser in `internal/extract` is reused unchanged for both modes.

## Package boundaries

- `internal/vision` does **not** import `internal/extract` and contains no MQL5
  parsing logic. It produces text.
- `cmd/extract` is the only place that wires vision output into the parser,
  through a shared `emit()` helper.

## Dependency direction

```
cmd/extract  -->  internal/extract
             -->  internal/vision
internal/vision  -->  (stdlib only; no project-internal deps)
```

## Replaceability

`vision.Transcriber` is an interface with one method:

```go
Transcribe(ctx context.Context, image []byte, mimeType string) (string, error)
```

`cmd/extract.runApp` takes a `func(vision.Config) vision.Transcriber` factory,
so swapping the HTTP client for a mock (tests) or a different backend is a
one-line change. The API types (`chatRequest`, `chatResponse`, etc.) are
unexported and confined to `client.go`, so no vendor type leaks into the rest
of the project.
