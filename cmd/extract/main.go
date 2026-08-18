// Command extract prints the `#property` and `#include` directives of an MQL5
// source file as tab-separated records on stdout.
//
// It has two modes:
//
//	extract <file.mq5>                    read a source file directly
//	extract --image <screenshot.png>      transcribe an image via a local
//	                                       vision model, then parse the result
//
// In image mode the model is only a transcription engine: it turns the image
// into MQL5 source text, and the same deterministic parser handles both modes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/extract"
	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/vision"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// maxImageMiB is the largest --max-image-mb value whose byte conversion still
// fits in an int64 (1<<43 - 1 MiB). Anything above it is rejected as a usage
// error rather than silently overflowing back to the default cap.
const maxImageMiB = (1<<63 - 1) >> 20

// run holds the CLI logic so it is testable without spawning a process.
// Exit codes: 0 success, 1 runtime error, 2 usage error.
func run(args []string, stdout, stderr io.Writer) int {
	return runApp(args, stdout, stderr, func(cfg vision.Config) vision.Transcriber {
		return vision.NewClient(cfg)
	})
}

// runApp is run with the vision client factory injected, so image-mode tests
// can substitute a mock and never require a running model server.
func runApp(args []string, stdout, stderr io.Writer, newClient func(vision.Config) vision.Transcriber) int {
	cfg := vision.ConfigFromEnv()

	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var (
		imagePath = fs.String("image", "", "transcribe `path` (a screenshot/image) instead of reading an .mq5 file")
		baseURL   = fs.String("base-url", "", "llama-server base URL (default $VISION_BASE_URL)")
		model     = fs.String("model", "", "model name to request (default $VISION_MODEL)")
		timeout   = fs.Duration("timeout", 0, "vision request timeout (default $VISION_TIMEOUT)")
		maxImgMB  = fs.Int64("max-image-mb", 0, "maximum image size in MiB (default $VISION_MAX_IMAGE_BYTES)")
		rawOut    = fs.String("raw-out", "", "write the raw model response to `file` (optional, for debugging)")
	)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage:")
		_, _ = fmt.Fprintln(stderr, "  extract <file.mq5>")
		_, _ = fmt.Fprintln(stderr, "  extract --image <screenshot.png> [vision flags]")
		_, _ = fmt.Fprintln(stderr, "Reads MQL5 source (or transcribes it from an image via a local vision model)")
		_, _ = fmt.Fprintln(stderr, "and prints its #property and #include directives.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	// Flags override the environment; the environment overrides defaults.
	if *baseURL != "" {
		cfg.BaseURL = *baseURL
	}
	if *model != "" {
		cfg.Model = *model
	}
	if *timeout != 0 {
		cfg.Timeout = *timeout
	}
	if *maxImgMB < 0 {
		_, _ = fmt.Fprintln(stderr, "extract: --max-image-mb must not be negative")
		return 2
	}
	if *maxImgMB > 0 {
		if *maxImgMB > maxImageMiB {
			_, _ = fmt.Fprintln(stderr, "extract: --max-image-mb is too large")
			return 2
		}
		cfg.MaxImageBytes = *maxImgMB * (1 << 20)
	}

	if *imagePath != "" {
		if fs.NArg() != 0 {
			_, _ = fmt.Fprintln(stderr, "extract: --image and a positional file argument are mutually exclusive")
			return 2
		}
		return runImage(*imagePath, cfg, newClient(cfg), *rawOut, stdout, stderr)
	}

	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	return runSource(fs.Arg(0), stdout, stderr)
}

// runSource handles the plain `.mq5` file mode: read the source and emit its
// directives. This is the original behaviour, unchanged.
func runSource(path string, stdout, stderr io.Writer) int {
	src, err := os.ReadFile(path) // #nosec G304 -- user-specified file path by design
	if err != nil {
		return writeError(stderr, err)
	}
	return emit(src, stdout, stderr)
}

// runImage handles image mode: validate the image, transcribe it, preserve the
// raw response, then hand the cleaned text to the same deterministic parser.
func runImage(path string, cfg vision.Config, t vision.Transcriber, rawOut string, stdout, stderr io.Writer) int {
	img, err := vision.Read(path, cfg.MaxImageBytes)
	if err != nil {
		return writeError(stderr, err)
	}
	// Document the original image on stderr (dimensions, format, size) so the
	// data channel on stdout stays clean and quality is never silently changed.
	_, _ = fmt.Fprintf(stderr, "image: %s %dx%d, %d bytes\n", img.Format, img.Width, img.Height, len(img.Data))

	res, err := vision.Transcribe(context.Background(), t, img.Data, img.MIMEType)
	if err != nil {
		return writeError(stderr, err)
	}

	if rawOut != "" {
		if err := os.WriteFile(rawOut, []byte(res.Raw), 0o600); err != nil {
			return writeError(stderr, fmt.Errorf("write raw output: %w", err))
		}
	}

	for _, w := range res.Warnings {
		_, _ = fmt.Fprintf(stderr, "extract: warning: %s\n", w)
	}
	if res.Unclear {
		_, _ = fmt.Fprintln(stderr, "extract: warning: transcription contains [UNCLEAR] markers; results may be incomplete")
	}

	return emit([]byte(res.Text), stdout, stderr)
}

// emit parses MQL5 source text and prints every #property and #include
// directive, mirroring the original CLI output format.
func emit(src []byte, stdout, stderr io.Writer) int {
	props, err := extract.Properties(src)
	if err != nil {
		return writeError(stderr, err)
	}
	for _, p := range props {
		if _, err := fmt.Fprintf(stdout, "property\t%s\t%s\n", p.Key, p.Value); err != nil {
			return writeError(stderr, err)
		}
	}

	incs, err := extract.Includes(src)
	if err != nil {
		return writeError(stderr, err)
	}
	for _, in := range incs {
		kind := "local"
		if in.System {
			kind = "system"
		}
		if _, err := fmt.Fprintf(stdout, "include\t%s\t%s\n", kind, in.Path); err != nil {
			return writeError(stderr, err)
		}
	}
	return 0
}

// writeError reports err on stderr (best effort — there is nothing sensible
// to do if writing the error message itself fails) and returns exit code 1.
func writeError(stderr io.Writer, err error) int {
	_, _ = fmt.Fprintf(stderr, "extract: %v\n", err)
	return 1
}
