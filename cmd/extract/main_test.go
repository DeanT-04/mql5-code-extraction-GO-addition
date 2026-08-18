package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunOutputsDirectives(t *testing.T) {
	src := "#property indicator_buffers 4\n#include <Trade/Trade.mqh>\n"
	path := filepath.Join(t.TempDir(), "demo.mq5")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	var out, errOut bytes.Buffer
	if code := run([]string{path}, &out, &errOut); code != 0 {
		t.Fatalf("run: exit %d, stderr: %s", code, errOut.String())
	}
	got := out.String()
	for _, want := range []string{
		"property\tindicator_buffers\t4\n",
		"include\tsystem\tTrade/Trade.mqh\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q; got:\n%s", want, got)
		}
	}
}

func TestRunMissingFile(t *testing.T) {
	var out, errOut bytes.Buffer
	path := filepath.Join(t.TempDir(), "nope.mq5")
	if code := run([]string{path}, &out, &errOut); code != 1 {
		t.Errorf("run: exit = %d, want 1", code)
	}
	if errOut.Len() == 0 {
		t.Error("run: expected an error message on stderr")
	}
}

func TestRunUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Errorf("run: exit = %d, want 2", code)
	}
}

func TestRunHelpExitsZero(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"-h"}, &out, &errOut); code != 0 {
		t.Errorf("run -h: exit = %d, want 0", code)
	}
}
