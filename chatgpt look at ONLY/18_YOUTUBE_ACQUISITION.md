# 18 — YouTube Dataset Acquisition

A controlled, single-variable **data-acquisition** experiment. It is **not** an
OCR experiment: it adds a separate, minimal way to acquire real-world video for
future OCR testing, without touching the existing OCR pipeline.

Branch: `experiment/05-youtube-acquisition` (starts from `main` `5dbb282`).
No merge. `main` is untouched.

---

## 1. Objective

Prove that a public YouTube URL can be turned into:

```
public YouTube URL
    ↓
local video file  +  reproducible metadata.json
```

and nothing else. No frame extraction, no scene/duplicate detection, no OCR, no
MiniCPM. Those are later experiments. The only question this experiment answers
is whether the *first* hop — reliable local acquisition — works using mature,
free, local tooling.

---

## 2. Architecture

The acquisition layer is fully separated from the OCR pipeline:

```
OCR pipeline (unchanged)            Dataset acquisition (new)
    screenshot/image                    YouTube URL
      → crop + upscale                    → validate + extract video ID
      → MiniCPM-V 4.6                     → deterministic dataset dir
      → deterministic cleanup             → yt-dlp download
      → MQL5 parser                       → ffprobe resolution
                                          → metadata.json
```

New code (stdlib only, no third-party Go deps):

- `internal/dataset/` — pure data plumbing, no I/O to external tools:
  - `url.go` — `VideoID` (URL validation + ID extraction), `CanonicalURL`.
  - `path.go` — `Dir`, `SourceDir`, `MetadataPath` (deterministic layout).
  - `metadata.go` — `Metadata`, `WriteMetadata`, `LoadMetadata`.
  - `state.go` — `Status`, `IsVideoFile` (absent / incomplete / complete).
- `cmd/dataset/` — the CLI. `run()` is testable; `acquire()` is injected so
  tests never hit the network.

Video acquisition is treated as an **external operation**: the Go command
shells out to `yt-dlp` (download) and `ffprobe` (resolution) with arguments
passed as a safe argv slice — never a concatenated shell string. Nothing about
yt-dlp's internals is reproduced in Go; there is no scraper, no browser
automation, no downloader abstraction.

`cmd/extract`, `internal/extract`, `internal/preprocess`, and `internal/vision`
are **unchanged**.

---

## 3. Dependencies

| Tool | Version (this machine) | Why required |
| --- | --- | --- |
| `yt-dlp` | 2026.07.04 | Fetches video metadata and downloads the source video. |
| `ffmpeg` / `ffprobe` | 9.0 | `ffprobe` measures the *actual* downloaded resolution; yt-dlp uses `ffmpeg` to merge video+audio into a single `mp4`. |

Both are already installed (via Scoop shims). The command fails with a clear
message if either is missing from `PATH`. No Google Cloud, no YouTube Data API,
no API keys, no paid services, no cloud OCR/storage.

---

## 4. Input

The command accepts one positional argument, a public YouTube URL:

```
dataset <youtube-url>
dataset -out <dir> <youtube-url>     # -out default: datasets/youtube
```

Supported forms (host case-insensitive, `http` or `https`):

- `https://www.youtube.com/watch?v=<id>`
- `https://youtube.com/watch?v=<id>`
- `https://m.youtube.com/watch?v=<id>`
- `https://youtu.be/<id>`

Extra query parameters (including a shared-link `si=` token) and fragments are
ignored. The stored `url` is the canonical, tracking-free
`https://www.youtube.com/watch?v=<id>`, so the `si=` parameter never leaks into
dataset identity. Everything else (playlists, `/embed/`, `/shorts/`, non-YouTube
hosts, malformed IDs) is rejected as a usage error.

---

## 5. Output

```
datasets/
  youtube/
    <video-id>/                 # deterministic, from the validated video ID
      metadata.json
      source/
        video.<ext>             # e.g. video.mp4
```

The directory is keyed by the stable 11-character video ID — never the title —
so titles containing spaces/punctuation/Unicode/long strings cannot create
awkward paths. The whole `datasets/` tree is ignored by Git (`.gitignore`), so a
downloaded video can never be committed.

---

## 6. Metadata

Every successful acquisition writes `metadata.json`:

```json
{
  "video_id": "h8lZCEpiFOI",
  "url": "https://www.youtube.com/watch?v=h8lZCEpiFOI",
  "title": "Moving Average Crossover EA mql5 Programming",
  "duration_seconds": 2373,
  "source_filename": "video.mp4",
  "downloaded_at": "2026-08-20T05:09:02Z",
  "resolution": "640x360",
  "container": "mp4",
  "tool": "yt-dlp 2026.07.04"
}
```

Fields map directly to the reproducibility questions "where did this come from,
which video is it, when was it downloaded, how long is it, what
format/resolution did we receive". No database, no labelling, no extra fields.

---

## 7. Download behaviour

`yt-dlp` is invoked with:

```
-f "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best"
   --merge-output-format mp4
```

Rationale: prefer a merged H.264 video ≤1080p + audio; fall back to the best
combined stream ≤1080p, then best overall. 1080p keeps code readable while
bounding file size for later frame extraction; it never selects 4K merely
because it exists. `mp4` (H.264/AAC) is chosen for broad ffmpeg compatibility in
the future frame-extraction step.

---

## 8. Error handling

- **Invalid / unsupported URL** → exit 2 (usage error).
- **Missing `yt-dlp` or `ffprobe`** → exit 1, install hint.
- **Unavailable / private / deleted video, network failure** → exit 1; the
  underlying yt-dlp `ERROR:` line is surfaced (never hidden).
- **Download interruption / no video produced** → exit 1.
- **Repeat download (complete)** → reports `already downloaded` and exits 0;
  never re-downloads or overwrites.
- **Repeat download (incomplete)** → refuses and instructs the user to remove
  the directory; never destroys an existing dataset without warning.
- **Write/disk failure** → exit 1 with the wrapped OS error.

Exit codes match the repo convention: 0 ok, 1 runtime error, 2 usage error.
Data goes to stdout; diagnostics to stderr.

---

## 9. Testing

**Unit tests** (`internal/dataset`, `cmd/dataset`) cover URL validation and ID
extraction (valid/invalid forms, case, extra query/fragment, whitespace), dataset
path generation, metadata round-trip and invalid-JSON/missing-file cases, and
dataset state detection (absent / incomplete / complete / temp-file handling).
CLI tests cover usage errors, unsupported URLs, acquisition + summary output,
already-downloaded, incomplete-refusal, acquire errors, and help. The real
`acquire()` (yt-dlp + ffprobe) is injected as a fake in unit tests and proven by
the real integration test below.

**Project suite** — `./bash/dev.sh` is green (`-race` unavailable: this machine
has no C toolchain, so dev.sh falls back to plain `go test`, as documented):

```
==> format  (clean)
==> vet     (clean)
==> lint    0 issues.
==> test    ok  .../cmd/dataset          33.9% of statements
            ok  .../cmd/extract          88.0% of statements
            ok  .../internal/dataset     89.1% of statements
            ok  .../internal/extract     93.2% of statements
            ok  .../internal/preprocess  92.8% of statements
            ok  .../internal/vision      90.4% of statements
==> build   (clean)
==> tidy    (clean)
==> done ✔  all checks passed
```

`cmd/dataset` coverage is lower because `acquire()` is exercised by the real
download, not by mocks (the spec forbids tests that only test mocks).

**Integration test** — the designated public video, run through the actual
command (see §10).

---

## 10. Real download

Designated video: `https://youtu.be/h8lZCEpiFOI?si=X_NiJF9xItGhGteX`

| Field | Value |
| --- | --- |
| Video ID | `h8lZCEpiFOI` |
| Title | Moving Average Crossover EA mql5 Programming |
| Duration | 2373 s (~39.5 min) |
| Source resolution | 640x360 (H.264) |
| Container | mp4 |
| Downloaded file size | 65,530,050 bytes (~62.5 MiB) |
| Acquisition result | **success** |
| Metadata result | **success** (fields cross-checked via ffprobe) |
| Dataset directory | `datasets/youtube/h8lZCEpiFOI/` |

All eight integration checks pass: URL accepted, correct ID extracted, video
acquired locally, metadata generated and matching the file, correct dataset
directory, re-run reports `already downloaded` (no duplicate), and the OCR
pipeline is byte-for-byte untouched.

**Important finding.** On this machine/date, YouTube returns
`HTTP Error 403: Forbidden` for the **default** yt-dlp client's media URLs on
this (newer) video — the same request works for very old videos, which confirms
it is YouTube's current bot-protection, not a code defect. The acquisition above
succeeded through yt-dlp's external `android` player client (set via a temporary
`yt-dlp` config file, not hard-coded in the Go command), which YouTube currently
caps at 360p. Higher resolutions (720p/1080p) are gated behind a PO-token
provider (e.g. `yt-dlp-get-pot` / `bgutil-ytdlp-pot-provider`) or browser
cookies — additional tooling that is **not** part of this experiment.

The Go command deliberately does **not** hard-code any player client: it treats
yt-dlp as an external operation and lets yt-dlp's own (default) client selection
and configuration apply.

---

## 11. Limitations

- Only the four URL forms above; playlists, `/embed/`, `/shorts/`, live links
  and non-YouTube hosts are not supported.
- No frame extraction, sampling, dedup, hashing, crop detection, or OCR — by
  design.
- Resolution probe is best-effort (`ffprobe`); if it fails the download still
  succeeds and `resolution` is omitted.
- Unauthenticated high-resolution acquisition is currently blocked by YouTube's
  bot-protection (see §10); this is environmental, not a limitation of the
  command itself.

---

## 12. Conclusion

**INCONCLUSIVE.**

The acquisition *mechanism* is proven end-to-end: a public YouTube URL is
reliably turned into a local video + reproducible metadata, the dataset is
deterministic and idempotent, and the existing OCR pipeline is completely
unaffected. The command is small, boring, and dependency-free on the Go side.

What is *not* proven is "reliably acquire at OCR-usable quality": YouTube
currently serves the default client a 403 and only the `android` client works,
capped at 360p — below the readable-code threshold for future OCR. That is an
external, time-varying restriction, not a flaw in the approach.

The tool itself is sound and reusable as infrastructure. The open question
(whether to add a PO-token provider or cookie support to reach 1080p) is a
follow-up decision that should be measured in a later experiment, not folded in
here.

**Stop.** No frame extraction, no Experiment 06.
