// Command dataset downloads a public YouTube video into a local dataset
// directory and writes a reproducibility metadata.json alongside it.
//
// It is deliberately separate from the OCR pipeline (cmd/extract): this
// command only turns "YouTube URL" into "local video + metadata". It does not
// extract frames, and it never touches the vision/parser code.
//
// Video acquisition is an external operation performed with yt-dlp (download)
// and ffprobe (resolution probe). This command does not reimplement YouTube's
// protocol; it shells out to mature tooling with arguments passed as a safe
// argv slice (never a concatenated shell string), and treats the URL as
// untrusted input.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/dataset"
)

// defaultRoot is where downloaded datasets live, relative to the working
// directory. It is ignored by Git (see .gitignore).
const defaultRoot = "datasets/youtube"

// formatSelector prefers a merged H.264 video stream of at most 1080p plus
// audio, falling back to the best combined stream of at most 1080p, then the
// best stream overall. 1080p keeps code readable while bounding file size for
// later frame extraction; it never selects 4K merely because it exists.
const formatSelector = "bestvideo[height<=1080]+bestaudio/best[height<=1080]/best"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, acquire))
}

// acquireFunc downloads a public YouTube video into dir and returns metadata.
// It is a function value so tests can substitute a fake and avoid the network.
type acquireFunc func(ctx context.Context, rawURL, dir string, stderr io.Writer) (*dataset.Metadata, error)

// run holds the CLI logic so it is testable without spawning a process or
// touching the network. Exit codes: 0 success, 1 runtime error, 2 usage error.
func run(args []string, stdout, stderr io.Writer, acq acquireFunc) int {
	fs := flag.NewFlagSet("dataset", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out", defaultRoot, "root `directory` for downloaded datasets")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage:")
		_, _ = fmt.Fprintln(stderr, "  dataset <youtube-url>")
		_, _ = fmt.Fprintln(stderr, "  dataset -out <dir> <youtube-url>")
		_, _ = fmt.Fprintln(stderr, "Downloads a public YouTube video into a deterministic dataset directory")
		_, _ = fmt.Fprintln(stderr, "and writes metadata.json beside it. Nothing else.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	rawURL := fs.Arg(0)

	id, err := dataset.VideoID(rawURL)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "dataset: %v\n", err)
		return 2
	}
	dir := dataset.Dir(*outDir, id)

	// Repeat-download handling: never silently overwrite or duplicate.
	switch st, serr := dataset.Status(dir); {
	case serr != nil:
		_, _ = fmt.Fprintf(stderr, "dataset: inspect existing dataset: %v\n", serr)
		return 1
	case st == dataset.StateComplete:
		_, _ = fmt.Fprintf(stdout, "already downloaded: %s\n", dir)
		return 0
	case st == dataset.StateIncomplete:
		_, _ = fmt.Fprintf(stderr, "dataset: an incomplete dataset already exists at %s\n", dir)
		_, _ = fmt.Fprintln(stderr, "dataset: refusing to overwrite it; remove the directory and retry")
		return 1
	}

	meta, err := acq(context.Background(), rawURL, dir, stderr)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "dataset: %v\n", err)
		return 1
	}

	_, _ = fmt.Fprintf(stdout, "video_id\t%s\n", meta.VideoID)
	_, _ = fmt.Fprintf(stdout, "dataset\t%s\n", dir)
	if meta.Title != "" {
		_, _ = fmt.Fprintf(stdout, "title\t%s\n", meta.Title)
	}
	if meta.Duration > 0 {
		_, _ = fmt.Fprintf(stdout, "duration_seconds\t%g\n", meta.Duration)
	}
	if meta.Resolution != "" {
		_, _ = fmt.Fprintf(stdout, "resolution\t%s\n", meta.Resolution)
	}
	if meta.SourceFilename != "" {
		_, _ = fmt.Fprintf(stdout, "source_filename\t%s\n", meta.SourceFilename)
	}
	return 0
}

// ytInfo is the subset of yt-dlp's --dump-single-json output we record.
type ytInfo struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Duration float64 `json:"duration"`
	Version  struct {
		Version string `json:"version"`
	} `json:"_version"`
}

// acquire downloads rawURL into dir and writes metadata.json. It is the real
// implementation behind run; unit tests inject a fake instead.
func acquire(ctx context.Context, rawURL, dir string, stderr io.Writer) (*dataset.Metadata, error) {
	id, err := dataset.VideoID(rawURL)
	if err != nil {
		return nil, err
	}
	if err := requireTool("yt-dlp"); err != nil {
		return nil, err
	}
	if err := requireTool("ffprobe"); err != nil {
		return nil, err
	}

	// 1. Query metadata; this also proves the video is available and public.
	info, err := queryInfo(ctx, rawURL)
	if err != nil {
		return nil, err
	}

	// 2. Download into dir/source/.
	sourceDir := dataset.SourceDir(dir)
	if err := os.MkdirAll(sourceDir, 0o750); err != nil {
		return nil, fmt.Errorf("create dataset directory: %w", err)
	}
	videoFile, err := download(ctx, rawURL, sourceDir, stderr)
	if err != nil {
		return nil, err
	}

	// 3. Probe the downloaded file for its actual resolution (non-fatal:
	// resolution is recorded "if available").
	width, height, perr := probe(ctx, videoFile)
	if perr != nil {
		_, _ = fmt.Fprintf(stderr, "dataset: warning: could not probe resolution: %v\n", perr)
	}

	meta := dataset.Metadata{
		VideoID:        id,
		URL:            dataset.CanonicalURL(id),
		Title:          info.Title,
		Duration:       info.Duration,
		SourceFilename: filepath.Base(videoFile),
		DownloadedAt:   time.Now().UTC().Format(time.RFC3339),
		Container:      strings.TrimPrefix(filepath.Ext(videoFile), "."),
		Tool:           "yt-dlp " + info.Version.Version,
	}
	if width > 0 && height > 0 {
		meta.Resolution = fmt.Sprintf("%dx%d", width, height)
	}

	if err := dataset.WriteMetadata(dataset.MetadataPath(dir), meta); err != nil {
		return nil, err
	}
	return &meta, nil
}

// requireTool returns a clear error when name is not on PATH.
func requireTool(name string) error {
	if _, err := exec.LookPath(name); err != nil {
		hint := ""
		if name == "yt-dlp" {
			hint = " (install from https://github.com/yt-dlp/yt-dlp)"
		} else {
			hint = " (part of FFmpeg; install from https://ffmpeg.org)"
		}
		return fmt.Errorf("%s not found in PATH%s", name, hint)
	}
	return nil
}

// queryInfo fetches yt-dlp's single-JSON metadata for rawURL. A non-zero exit
// covers unavailable, private, deleted, and network failures uniformly.
func queryInfo(ctx context.Context, rawURL string) (ytInfo, error) {
	var out, errOut bytes.Buffer
	// #nosec G204 -- fixed binary name; the URL is passed as a single argv
	// element (no shell), so there is no command-injection surface.
	cmd := exec.CommandContext(ctx, "yt-dlp", "-J", "--no-warnings", rawURL)
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		return ytInfo{}, ytdlpErr(err, errOut.String())
	}
	var info ytInfo
	if err := json.Unmarshal(out.Bytes(), &info); err != nil {
		return ytInfo{}, fmt.Errorf("parse yt-dlp metadata: %w", err)
	}
	return info, nil
}

// download runs yt-dlp to fetch rawURL into sourceDir and returns the final
// video file path. The URL is passed as a single argv element (no shell), and
// the output template is fixed to "video.<ext>", so the result is the single
// file recognised by dataset.IsVideoFile.
func download(ctx context.Context, rawURL, sourceDir string, stderr io.Writer) (string, error) {
	outTmpl := filepath.Join(sourceDir, "video.%(ext)s")
	var errOut bytes.Buffer
	// #nosec G204 -- fixed binary name; the URL is passed as a single argv
	// element (no shell), so there is no command-injection surface.
	cmd := exec.CommandContext(ctx, "yt-dlp",
		"-f", formatSelector,
		"--merge-output-format", "mp4",
		"--no-progress",
		"--no-warnings",
		"-o", outTmpl,
		rawURL,
	)
	cmd.Stdout = io.Discard
	cmd.Stderr = &errOut
	if err := cmd.Run(); err != nil {
		_, _ = stderr.Write(errOut.Bytes())
		return "", ytdlpErr(err, errOut.String())
	}

	video, err := findVideo(sourceDir)
	if err != nil {
		return "", err
	}
	return video, nil
}

// findVideo locates the completed video file in sourceDir, ignoring yt-dlp's
// intermediate and partial files.
func findVideo(sourceDir string) (string, error) {
	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return "", fmt.Errorf("read dataset directory: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !dataset.IsVideoFile(e.Name()) {
			continue
		}
		return filepath.Join(sourceDir, e.Name()), nil
	}
	return "", errors.New("yt-dlp finished but produced no video file")
}

// probe returns the width and height of the first video stream of a file.
func probe(ctx context.Context, videoFile string) (int, int, error) {
	var out bytes.Buffer
	// #nosec G204 -- fixed binary name; videoFile is a path we created
	// ourselves, passed as an argv element (no shell).
	cmd := exec.CommandContext(ctx, "ffprobe",
		"-v", "error",
		"-select_streams", "v:0",
		"-show_entries", "stream=width,height",
		"-of", "json",
		videoFile,
	)
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return 0, 0, fmt.Errorf("ffprobe: %w", err)
	}
	var res struct {
		Streams []struct {
			Width  int `json:"width"`
			Height int `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(out.Bytes(), &res); err != nil {
		return 0, 0, fmt.Errorf("parse ffprobe output: %w", err)
	}
	if len(res.Streams) == 0 {
		return 0, 0, errors.New("no video stream found")
	}
	return res.Streams[0].Width, res.Streams[0].Height, nil
}

// ytdlpErr prefers yt-dlp's own concise "ERROR: ..." line, falling back to the
// underlying exec error so the reason for failure is never hidden.
func ytdlpErr(err error, stderr string) error {
	for _, line := range strings.Split(strings.TrimSpace(stderr), "\n") {
		line = strings.TrimSpace(line)
		if rest, ok := strings.CutPrefix(line, "ERROR:"); ok {
			if msg := strings.TrimSpace(rest); msg != "" {
				return errors.New(msg)
			}
		}
	}
	return err
}
