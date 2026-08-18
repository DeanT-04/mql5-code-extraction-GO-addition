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
		fmt.Fprintln(stderr, "Usage: extract <file.mq5>")
		fmt.Fprintln(stderr, "Reads an MQL5 source file and prints its #property and #include directives.")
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
		fmt.Fprintf(stderr, "extract: %v\n", err)
		return 1
	}

	props, err := extract.Properties(src)
	if err != nil {
		fmt.Fprintf(stderr, "extract: %v\n", err)
		return 1
	}
	for _, p := range props {
		fmt.Fprintf(stdout, "property\t%s\t%s\n", p.Key, p.Value)
	}

	incs, err := extract.Includes(src)
	if err != nil {
		fmt.Fprintf(stderr, "extract: %v\n", err)
		return 1
	}
	for _, in := range incs {
		kind := "local"
		if in.System {
			kind = "system"
		}
		fmt.Fprintf(stdout, "include\t%s\t%s\n", kind, in.Path)
	}
	return 0
}
