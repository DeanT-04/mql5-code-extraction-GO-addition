# 19 — YouTube Source Quality

A controlled, single-variable **acquisition-quality** experiment. It is **not** an
OCR experiment, **not** a frame-extraction experiment, and **not** a
dataset-processing experiment. It answers exactly one question:

> Can we obtain an OCR-usable source resolution from the designated YouTube
> video using a **free, local** method — no Google Cloud, no paid service, no
> YouTube API key?

Branch: `experiment/06-youtube-source-quality` (starts from `main` `5dbb282`).
No merge. `main` is untouched. The OCR pipeline is untouched.

---

## 1. Objective

Establish whether the project can acquire the designated video at a
sufficiently high resolution (720p or better, since the source max is 1080p)
using only free, local tooling — and, if so, at what engineering cost.

Experiment 05 proved the *mechanism* (`YouTube URL → local video + metadata`)
but only reached 360p. Experiment 06 measures the *quality* ceiling.

---

## 2. Baseline

Experiment 05 (`18_YOUTUBE_ACQUISITION.md`) successfully acquired the video
end-to-end, but only at:

**640 × 360 (360p)** — H.264, mp4, 65,530,050 bytes (~62.5 MiB), 2372.6 s
(~39.5 min), 25 fps, via yt-dlp's `android` player client. This is the previous
best verified result and the baseline for this experiment.

The same download is the `datasets/youtube/h8lZCEpiFOI/source/video.mp4` file
still on disk; it was re-verified with ffprobe during this experiment
(`width=640, height=360`).

The designated test video is:

- URL: `https://youtu.be/h8lZCEpiFOI?si=X_NiJF9xItGhGteX`
- Stable ID: `h8lZCEpiFOI` (the `si=` token is never used as identity)
- Title: "Moving Average Crossover EA mql5 Programming"
- **Maximum source resolution advertised by YouTube: 1920×1080 (1080p).**
  No 1440p/2160p formats exist for this video.

---

## 3. Methods Investigated

Environment: Windows, `yt-dlp 2026.07.04` (official `win_exe` via Scoop),
`ffmpeg/ffprobe 9.0`, Node.js v25.9.0, Chrome + Edge installed. Every method
below was actually executed against `h8lZCEpiFOI`; nothing is theoretical.

### 3.1 yt-dlp default client (no auth, no PO token)

`-f "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best"`

Result: **FAIL**. yt-dlp selects 1080p format `399` + audio, then the media
download fails with `HTTP Error 403: Forbidden`. (Format *listing* works — only
the actual stream is blocked.)

### 3.2 yt-dlp alternate player clients (no auth, no PO token)

| Client | Result |
| --- | --- |
| `android` | **360p only** (the exp-05 baseline) |
| `android_vr` | 403 (picks 1080p `399`) |
| `tv_embedded` | 403 |
| `tv` | `The page needs to be reloaded` (bot check) |
| `ios` | `Requested format is not available` |
| `mweb` (no PO token) | `Requested format is not available` |
| `web_embedded` | `Requested format is not available` |
| `web_safari` | `Requested format is not available` |

Net: unauthenticated, the reliable ceiling is **360p**; higher clients either
403 or expose no downloadable video formats.

### 3.3 Browser cookies

- `--cookies-from-browser chrome`:
  - Chrome **open** → `Could not copy Chrome cookie database` (file lock).
  - Chrome **closed** → `Failed to decrypt with DPAPI` (yt-dlp issue #10927) —
    Chrome's **App-Bound Encryption** (Chrome ≥ 127) means yt-dlp cannot decrypt
    the cookies even with Chrome shut.
- `--cookies-from-browser edge`: `Failed to decrypt with DPAPI` (no usable
  Edge profile/cookies on this machine).

Result: **FAIL / blocked**. The built-in cookie reader is unusable here on both
installed browsers. No cookies were extracted, copied, logged, or stored; the
failure is purely a decryption limitation.

The documented workaround (export `cookies.txt` via the "Get cookies.txt
LOCALLY" extension, then `--cookies <file>`) was offered but the export was not
completed during the experiment, so it remains **untested**. It is the one
free/local path not exercised, and it requires the user's own YouTube login.

### 3.4 PO-token provider (bgutil) + EJS challenge solver

Set up the yt-dlp-maintainer-recommended stack:

1. `bgutil-ytdlp-pot-provider` 1.3.1 plugin (zip placed in
   `%APPDATA%\yt-dlp\plugins\`).
2. Local provider: cloned `Brainicism/bgutil-ytdlp-pot-provider` @ 1.3.1,
   `npm ci` (319 packages) + `npx tsc` → `server/build/generate_once.js`.
3. JS runtime for the separate EJS "n"-challenge solver: Node via
   `--js-runtimes node` (Deno, the default runtime, is not installed).

With `mweb` client (`--extractor-args "youtube:player_client=mweb"`):

- PO token generation: **WORKS** — `Retrieved a gvs PO Token for mweb client`.
- EJS n-challenge: **WORKS** — `Solving JS challenges using node`; the full
  format table (up to 1080p: `137` avc1 / `248` vp9 / `399` av01) is decoded.
- Actual download of **720p** (`136`) and **1080p** (`137`): **FAIL** — both
  return `HTTP Error 403: Forbidden`.

Result: **PARTIAL**. The complete, current, recommended free/local stack gets
the format *listing* fully decoded but still cannot download 720p/1080p media
on this machine/IP.

---

## 4. Results Table

| Method | Result | Resolution | Size | Notes |
| --- | --- | --- | --- | --- |
| yt-dlp `android` client (exp 05) | ✅ success | 360p (640×360) | 62.5 MiB | baseline |
| yt-dlp default client | ❌ 403 | — | — | picks 1080p `399` |
| yt-dlp `android_vr` / `tv_embedded` | ❌ 403 | — | — | |
| yt-dlp `tv` | ❌ bot check | — | — | "page needs reload" |
| yt-dlp `ios`/`mweb`/`web_embedded`/`web_safari` | ❌ no formats | — | — | |
| Chrome cookies (`--cookies-from-browser`) | ❌ blocked | — | — | App-Bound Encryption |
| Edge cookies | ❌ blocked | — | — | DPAPI decrypt fail |
| cookies.txt export (extension) | ⚠️ untested | — | — | needs user login |
| PO-token (bgutil) + EJS (node) + `mweb` | ⚠️ partial | — | — | token + formats OK, 720p/1080p download 403 |

---

## 5. Best Verified Result

**360p (640×360)** — the same result as Experiment 05. No method actually
downloaded and verified anything higher. 720p and 1080p are *advertised* and
*listed*, and their format URLs decode under the full PO-token+EJS stack, but
the media bytes themselves are never delivered (HTTP 403).

---

## 6. Limitations

- **YouTube bot-protection / PO-token enforcement** is the root cause: GVS
  media URLs for 720p/1080p are gated, and even a valid PO token + solved
  n-challenge does not currently open them from this machine/IP.
- **Chrome App-Bound Encryption** makes `--cookies-from-browser` unusable on
  Windows; cookies would have to be exported via an extension (account login
  required, plus YouTube's stated account-ban risk when used with yt-dlp).
- **Tooling restriction:** the recommended JS runtime for the EJS solver is
  Deno (enabled by default in yt-dlp), which is not installed here; Node works
  but must be explicitly enabled with `--js-runtimes node`.
- **No PO-token provider is bundled:** it must be installed (plugin zip) and
  built (`git clone` + `npm ci` + `npx tsc`), and it runs a local Node process.
- **Rate limiting:** repeated probe requests triggered YouTube's
  `Sign in to confirm you're not a bot` wall and HTTP 429 on the shared IP
  during testing, which may have contributed to the final 403s. This is itself
  a real-world reproducibility risk of automated acquisition.
- This is a time-varying external restriction; results are a point-in-time
  measurement, not a permanent property of the tool.

---

## 7. Complexity Assessment

| Goal | Engineering cost |
| --- | --- |
| 360p (verified) | **Trivial** — one config line (`player_client=android`). |
| Cookies | **Small** in principle (one flag), but on this machine **blocked** by App-Bound Encryption → requires a browser-extension export + the user's account, with ban risk. |
| PO-token + EJS | **Significant infrastructure** — a plugin, a Node provider built from source, and a second JS runtime for the EJS solver — and it **still 403s** on 720p/1080p here. |

High-resolution acquisition is not a "small additional dependency". It requires
PO-token + JS-challenge infrastructure that is fragile, time-varying, and, on
this machine, not sufficient by itself.

---

## 8. Recommendation

**INCONCLUSIVE.**

Free, local, anonymous acquisition tops out at **360p**. Every path to
720p/1080p that was actually exercised (default/alternate clients, Chrome/Edge
cookies, and the full PO-token + EJS stack) failed or was blocked. The only
untested route — exporting account cookies via a browser extension — involves
the user's own login and carries YouTube's documented account-ban risk, so it
is not a "free/anonymous" method in the spirit the project needs and cannot be
claimed as a success without testing.

What *is* proven: the acquisition mechanism (yt-dlp) remains sound and reusable
at 360p; the quality ceiling is imposed by YouTube, not by the project's code.

---

## 9. Next Step

Do **not** proceed to `YouTube → frame extraction` on the assumption that
high-resolution video is available — it is not established.

Missing evidence: a single successful, verified 720p/1080p download via an
authenticated session (account cookies). Until that exists, the project's
practical options are:

1. Proceed with the **360p** source and rely on the existing OCR pipeline's
   2× upscale (the pipeline was designed around exactly this: crop + upscale
   before transcription).
2. Revisit high-res later, when either YouTube relaxes PO-token enforcement or
   the tooling matures — and then decide whether the added infrastructure
   (PO-token provider + EJS runtime + account cookies) is justified by a
   measured OCR accuracy gain.

The decision to invest in high-res acquisition should be deferred until an OCR
experiment shows 360p+upscale is genuinely the bottleneck.

**Stop.** No frame extraction, no OCR, no Experiment 07.
