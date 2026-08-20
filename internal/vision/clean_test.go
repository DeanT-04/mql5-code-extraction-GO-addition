package vision

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func TestCleanStripsFences(t *testing.T) {
	text, unclear, warnings := Clean("```mql5\n#property indicator_buffers 4\n#include <Trade/Trade.mqh>\n```\n")
	if text != "#property indicator_buffers 4\n#include <Trade/Trade.mqh>" {
		t.Errorf("Clean text = %q", text)
	}
	if unclear {
		t.Error("Clean: unexpected unclear=true")
	}
	if len(warnings) == 0 {
		t.Error("Clean: expected a warning about stripped fences")
	}
}

func TestCleanStripsWrapperText(t *testing.T) {
	raw := "Here is the code:\n```\nint OnInit() { return 0; }\n```\nHope this helps!\n"
	text, _, warnings := Clean(raw)
	if text != "int OnInit() { return 0; }" {
		t.Errorf("Clean text = %q", text)
	}
	if !slices.Contains(warnings, "stripped non-code wrapper text around a fenced code block") {
		t.Errorf("Clean warnings = %v, want wrapper-stripped note", warnings)
	}
}

func TestCleanLeavesPlainTextAlone(t *testing.T) {
	const src = "#property description \"hello\"\nint x;"
	text, unclear, warnings := Clean(src)
	if text != src {
		t.Errorf("Clean text = %q, want unchanged", text)
	}
	if unclear {
		t.Error("Clean: unexpected unclear=true")
	}
	if len(warnings) != 0 {
		t.Errorf("Clean warnings = %v, want none", warnings)
	}
}

func TestCleanDetectsUnclear(t *testing.T) {
	_, unclear, _ := Clean("#property indicator_color1 [UNCLEAR]\n")
	if !unclear {
		t.Error("Clean: expected unclear=true for [UNCLEAR]")
	}
}

func TestCleanDetectsUnclearCaseInsensitive(t *testing.T) {
	_, unclear, _ := Clean("int x = [unclear];\n")
	if !unclear {
		t.Error("Clean: expected unclear=true for lowercase [unclear]")
	}
}

func TestCleanEmpty(t *testing.T) {
	text, unclear, _ := Clean("   \n\n  ")
	if text != "" {
		t.Errorf("Clean text = %q, want empty", text)
	}
	if unclear {
		t.Error("Clean: unexpected unclear=true")
	}
}

func TestCleanPreservesIndentation(t *testing.T) {
	text, _, _ := Clean("void f() {\n    int x;\n}\n")
	if text != "void f() {\n    int x;\n}" {
		t.Errorf("Clean text = %q, want indentation preserved", text)
	}
}

func TestCleanStripsLineNumbers(t *testing.T) {
	const raw = "6 #property copyright \"Mr CapFree\"\n7 #property link \"https://x\"\n11#include <Trade/Trade.mqh>\n12 CTrade Trade;\n"
	text, _, warnings := Clean(raw)
	want := "#property copyright \"Mr CapFree\"\n#property link \"https://x\"\n#include <Trade/Trade.mqh>\nCTrade Trade;"
	if text != want {
		t.Errorf("Clean text = %q, want %q", text, want)
	}
	if !slices.Contains(warnings, "stripped line numbers from the response") {
		t.Errorf("Clean warnings = %v, want line-number-stripped note", warnings)
	}
}

func TestCleanLeavesBareNumbersAndIdentifiersAlone(t *testing.T) {
	// None of these lines has a "digits + whitespace" prefix, so none should
	// be mistaken for a gutter line number. (Clean trims the trailing newline.)
	const src = "123\n1.5f\nint x2 = 5;"
	text, _, warnings := Clean(src + "\n")
	if text != src {
		t.Errorf("Clean text = %q, want %q", text, src)
	}
	if len(warnings) != 0 {
		t.Errorf("Clean warnings = %v, want none", warnings)
	}
}

func TestCleanStripsPeriodLineNumbers(t *testing.T) {
	// The binarized gutter (observed under --preprocess threshold) made the
	// model emit a period after the line number: "6. #property ...". These
	// must be stripped exactly like the space-separated and glued forms. A
	// bare "5." fragment has no content to keep and is left alone (it could
	// equally be a stray gutter marker or a float literal).
	const raw = "5.\n6. #property copyright \"Mr CapFree\"\n11. #include <Trade/Trade.mqh>\n12. int OnInit() { return 0; }\n"
	text, _, warnings := Clean(raw)
	want := "5.\n#property copyright \"Mr CapFree\"\n#include <Trade/Trade.mqh>\nint OnInit() { return 0; }"
	if text != want {
		t.Errorf("Clean text = %q, want %q", text, want)
	}
	if !slices.Contains(warnings, "stripped line numbers from the response") {
		t.Errorf("Clean warnings = %v, want line-number-stripped note", warnings)
	}
}

func TestCleanPreservesNumericLiterals(t *testing.T) {
	// A leading digit run followed by a period that is part of a number must
	// never be mistaken for a gutter line number.
	const src = "3.14\n1.5\n10.0\n2.0\n1.5f\n0.5\n"
	text, _, warnings := Clean(src)
	if text != "3.14\n1.5\n10.0\n2.0\n1.5f\n0.5" {
		t.Errorf("Clean text = %q, want numeric literals unchanged", text)
	}
	if len(warnings) != 0 {
		t.Errorf("Clean warnings = %v, want none", warnings)
	}
}

func TestCleanPeriodBeforeCommentIsGutter(t *testing.T) {
	// "1. // comment" is the one genuinely ambiguous shape: it reads either as
	// the float literal "1." followed by a comment, or as gutter line "1."
	// before a commented line. It is treated as a gutter number, consistently
	// with the already-stripped "1 // comment" and the observed "6. #property".
	// A comment line produces no directive output, so this cannot change what
	// the parser extracts.
	text, _, _ := Clean("1. // comment\n")
	if text != "// comment" {
		t.Errorf("Clean text = %q, want gutter number stripped", text)
	}
}

// fakeTranscriber lets tests drive the vision pipeline without a model server.
type fakeTranscriber struct {
	out string
	err error
}

func (f fakeTranscriber) Transcribe(_ context.Context, _ []byte, _ string) (string, error) {
	return f.out, f.err
}

func TestTranscribePreservesRawAndCleans(t *testing.T) {
	const raw = "```\n#property indicator_buffers 2\n```\n"
	res, err := Transcribe(context.Background(), fakeTranscriber{out: raw}, []byte("png"), "image/png")
	if err != nil {
		t.Fatalf("Transcribe: %v", err)
	}
	if res.Raw != raw {
		t.Errorf("Raw = %q, want the unmodified response", res.Raw)
	}
	if res.Text != "#property indicator_buffers 2" {
		t.Errorf("Text = %q", res.Text)
	}
}

func TestTranscribeEmptyResponse(t *testing.T) {
	_, err := Transcribe(context.Background(), fakeTranscriber{out: "   \n"}, []byte("png"), "image/png")
	if !errors.Is(err, ErrEmptyResponse) {
		t.Errorf("Transcribe error = %v, want ErrEmptyResponse", err)
	}
}

func TestTranscribePropagatesClientError(t *testing.T) {
	sentinel := errors.New("boom")
	_, err := Transcribe(context.Background(), fakeTranscriber{err: sentinel}, []byte("png"), "image/png")
	if !errors.Is(err, sentinel) {
		t.Errorf("Transcribe error = %v, want the underlying error", err)
	}
}
