package extract

import (
	"bytes"
	"slices"
	"testing"
)

func TestProperties(t *testing.T) {
	src := `
#property indicator_chart_window
#property indicator_buffers 4
#property indicator_color1 clrDodgerBlue
#property description "Custom indicator // with slash"
#PROPERTY indicator_width1 2
`
	got, err := Properties([]byte(src))
	if err != nil {
		t.Fatalf("Properties: %v", err)
	}
	want := []Property{
		{Key: "indicator_chart_window", Value: ""},
		{Key: "indicator_buffers", Value: "4"},
		{Key: "indicator_color1", Value: "clrDodgerBlue"},
		{Key: "description", Value: `"Custom indicator // with slash"`},
		{Key: "indicator_width1", Value: "2"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Properties:\n got %#v\nwant %#v", got, want)
	}
}

func TestPropertiesCRLFAndComments(t *testing.T) {
	src := "#property indicator_color1 clrRed // trailing comment\r\n#property indicator_minimum 0\r\n"
	got, err := Properties([]byte(src))
	if err != nil {
		t.Fatalf("Properties: %v", err)
	}
	want := []Property{
		{Key: "indicator_color1", Value: "clrRed"},
		{Key: "indicator_minimum", Value: "0"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Properties:\n got %#v\nwant %#v", got, want)
	}
}

func TestPropertiesIgnoresNonDirectives(t *testing.T) {
	src := []byte("// #property commented out\n#propertyx fake\nint OnInit() { return 0; }\n#property indicator_buffers 2\n")
	got, err := Properties(src)
	if err != nil {
		t.Fatalf("Properties: %v", err)
	}
	want := []Property{{Key: "indicator_buffers", Value: "2"}}
	if !slices.Equal(got, want) {
		t.Errorf("Properties:\n got %#v\nwant %#v", got, want)
	}
}

func TestPropertiesEmptyInput(t *testing.T) {
	got, err := Properties(nil)
	if err != nil {
		t.Fatalf("Properties: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Properties(nil) = %#v, want empty", got)
	}
}

func TestPropertiesOversizedLine(t *testing.T) {
	huge := bytes.Repeat([]byte{'a'}, maxLineBytes+1)
	src := append(huge, []byte("\n#property indicator_buffers 2")...)
	if _, err := Properties(src); err == nil {
		t.Fatal("Properties: expected error for oversized line")
	}
}

func TestIncludes(t *testing.T) {
	src := []byte(`
#include <Trade/Trade.mqh>
#include "MyHeader.mqh"
#INCLUDE <Arrays/ArrayDouble.mqh>
// #include <commented.mqh>
int OnInit() { return 0; }
`)
	got, err := Includes(src)
	if err != nil {
		t.Fatalf("Includes: %v", err)
	}
	want := []Include{
		{Path: "Trade/Trade.mqh", System: true},
		{Path: "MyHeader.mqh", System: false},
		{Path: "Arrays/ArrayDouble.mqh", System: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Includes:\n got %#v\nwant %#v", got, want)
	}
}

func TestIncludesEmptyInput(t *testing.T) {
	got, err := Includes(nil)
	if err != nil {
		t.Fatalf("Includes: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("Includes(nil) = %#v, want empty", got)
	}
}
