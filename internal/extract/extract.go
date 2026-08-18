// Package extract provides minimal, dependency-free helpers for pulling
// structured metadata out of MQL5 source files (indicators, EAs, scripts).
//
// All parsing is bounded: lines longer than maxLineBytes are rejected, so a
// pathological input file cannot exhaust memory.
package extract

import (
	"bufio"
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

// maxLineBytes caps the length of a single line accepted by the scanner.
// MQL5 source lines are short; anything larger is treated as malformed input.
const maxLineBytes = 1 << 20 // 1 MiB

// Property is a single `#property` directive from an MQL5 source file,
// e.g. Key: "indicator_color1", Value: "clrDodgerBlue".
type Property struct {
	Key   string
	Value string
}

// Properties returns every `#property` directive in src, in source order.
// Matching is case-insensitive (MQL5 keywords are not case-sensitive), keys
// are lower-cased, and trailing `//` comments are stripped unless they appear
// inside a quoted string. Runs of whitespace inside values are collapsed.
func Properties(src []byte) ([]Property, error) {
	props := make([]Property, 0, 8)
	err := forEachLine(src, func(line []byte) error {
		rest, ok := cutDirective(line, "#property")
		if !ok {
			return nil
		}
		rest = stripLineComment(rest)
		rest = bytes.TrimSpace(rest)
		if len(rest) == 0 {
			return nil // bare `#property` — nothing to report
		}
		fields := bytes.Fields(rest)
		props = append(props, Property{
			Key:   strings.ToLower(string(fields[0])),
			Value: string(bytes.Join(fields[1:], []byte(" "))),
		})
		return nil
	})
	return props, err
}

// Include is a single `#include` directive from an MQL5 source file.
type Include struct {
	// Path is the resolved include path, without brackets or quotes.
	Path string
	// System is true for angle-bracket includes (`<...>`) and false for
	// quoted includes (`"..."`).
	System bool
}

var includeRe = regexp.MustCompile(`(?i)^\s*#include\s*([<"])([^>"]+)[>"]`)

// Includes returns every `#include` directive in src, in source order.
func Includes(src []byte) ([]Include, error) {
	incs := make([]Include, 0, 4)
	err := forEachLine(src, func(line []byte) error {
		m := includeRe.FindSubmatch(line)
		if m == nil {
			return nil
		}
		incs = append(incs, Include{
			Path:   string(m[2]),
			System: m[1][0] == '<',
		})
		return nil
	})
	return incs, err
}

// cutDirective reports whether line (after trimming) starts with the given
// MQL5 directive keyword, case-insensitively, and returns the remainder.
// A directive must be followed by whitespace or end of line so that names
// like `#propertyx` are not misread as `#property`.
func cutDirective(line []byte, keyword string) ([]byte, bool) {
	t := bytes.TrimSpace(line)
	if len(t) < len(keyword) || !bytes.EqualFold(t[:len(keyword)], []byte(keyword)) {
		return nil, false
	}
	rest := t[len(keyword):]
	if len(rest) == 0 {
		return rest, true
	}
	if rest[0] != ' ' && rest[0] != '\t' {
		return nil, false
	}
	return rest, true
}

// stripLineComment removes a trailing `//` comment, respecting double-quoted
// strings so `#property description "a // b"` keeps its value intact.
func stripLineComment(line []byte) []byte {
	inString := false
	for i, c := range line {
		switch {
		case c == '"':
			inString = !inString
		case c == '/' && i+1 < len(line) && line[i+1] == '/' && !inString:
			return line[:i]
		}
	}
	return line
}

// forEachLine calls fn for every line of src, splitting on '\n' and accepting
// CRLF input. Lines longer than maxLineBytes abort the scan with an error.
func forEachLine(src []byte, fn func([]byte) error) error {
	sc := bufio.NewScanner(bytes.NewReader(src))
	sc.Buffer(make([]byte, 64*1024), maxLineBytes)
	for sc.Scan() {
		if err := fn(sc.Bytes()); err != nil {
			return err
		}
	}
	if err := sc.Err(); err != nil {
		return fmt.Errorf("extract: read source: %w", err)
	}
	return nil
}
