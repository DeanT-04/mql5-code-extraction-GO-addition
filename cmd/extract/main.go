// Command extract reads an MQL5 source file and prints its `#property` and
// `#include` directives as tab-separated records on stdout.
//
// Usage:
//
//	extract [flags] <file.mq5>
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/DeanT-04/mql5-code-extraction-GO-addition/internal/extract"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run holds the CLI logic so it is testable without spawning a process.
// Exit codes: 0 success, 1 runtime error, 2 usage error.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: extract <file.mq5>")
		_, _ = fmt.Fprintln(stderr, "Reads an MQL5 source file and prints its #property and #include directives.")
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

	src, err := os.ReadFile(fs.Arg(0))
	if err != nil {
		return writeError(stderr, err)
	}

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
