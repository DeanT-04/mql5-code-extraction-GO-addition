package vision

import (
	"context"
	"fmt"
	"strings"
)

// unclearMarker is the token the prompt instructs the model to emit wherever
// it cannot read a character or line. Its presence means transcription was
// incomplete, so it is surfaced rather than silently accepted.
const unclearMarker = "[UNCLEAR]"

// Transcribe runs the full vision pipeline over a single image: it calls t for
// the raw model response, cleans that response into MQL5 source text, and
// returns both so nothing is discarded. An empty transcription is an error
// (a successful-looking empty parse must never hide a model failure).
func Transcribe(ctx context.Context, t Transcriber, image []byte, mimeType string) (Result, error) {
	raw, err := t.Transcribe(ctx, image, mimeType)
	if err != nil {
		return Result{}, err
	}
	text, unclear, warnings := Clean(raw)
	if strings.TrimSpace(text) == "" {
		return Result{Raw: raw, Warnings: warnings}, fmt.Errorf("%w: transcription produced no source text", ErrEmptyResponse)
	}
	return Result{Raw: raw, Text: text, Unclear: unclear, Warnings: warnings}, nil
}

// Clean converts a raw model response into MQL5 source text. It strips
// Markdown fences and any non-code wrapper the model may have added despite
// the prompt, and reports whether [UNCLEAR] markers remain. It never edits the
// code itself — only the surrounding decoration is removed.
func Clean(raw string) (text string, unclear bool, warnings []string) {
	text, warnings = stripWrapper(raw)
	unclear = strings.Contains(strings.ToUpper(text), strings.ToUpper(unclearMarker))
	return text, unclear, warnings
}

// stripWrapper removes leading/trailing blank lines and, if present, the
// Markdown fences (with any wrapper text) the model might have emitted.
func stripWrapper(raw string) (string, []string) {
	lines := strings.Split(raw, "\n")

	// Drop surrounding blank lines.
	first := 0
	for first < len(lines) && strings.TrimSpace(lines[first]) == "" {
		first++
	}
	last := len(lines) - 1
	for last >= first && strings.TrimSpace(lines[last]) == "" {
		last--
	}
	if first > last {
		return "", nil
	}
	lines = lines[first : last+1]

	var warnings []string
	open, close := -1, -1
	for i, ln := range lines {
		if isFence(ln) {
			if open == -1 {
				open = i
			} else if close == -1 {
				close = i
			}
		}
	}

	switch {
	case open == 0 && close == len(lines)-1:
		// The whole response is one fenced block: keep the code inside.
		warnings = append(warnings, "stripped Markdown fences from the response")
		lines = lines[1 : len(lines)-1]
	case open >= 0 && close > open:
		// A fenced block sits among wrapper text: prefer the code inside.
		warnings = append(warnings, "stripped non-code wrapper text around a fenced code block")
		lines = lines[open+1 : close]
	}

	return strings.Join(lines, "\n"), warnings
}

// isFence reports whether line is a Markdown code fence (``` with an optional
// language tag such as ```mql5 or ```text).
func isFence(line string) bool {
	return strings.HasPrefix(strings.TrimSpace(line), "```")
}
