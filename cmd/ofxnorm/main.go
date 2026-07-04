// Command ofxnorm parses an OFX/QFX or CSV bank export and prints the
// normalized transaction schema as JSON.
//
// Usage:
//
//	ofxnorm [flags] [file]
//
// With no file (or "-"), it reads from standard input. The format is detected
// from the file extension and content, or forced with --format.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/maxed-oss/ofx-normalizer/pkg/csvbank"
	"github.com/maxed-oss/ofx-normalizer/pkg/normalize"
	"github.com/maxed-oss/ofx-normalizer/pkg/ofx"
)

const version = "1.0.0"

// Stable exit codes: 0 on success, 1 on a parse or input error, 2 on a
// flag/usage error (surfaced by the flag package). This contract is documented
// in the README so scripts and agents can branch on it.
const (
	exitOK    = 0
	exitError = 1
)

func main() {
	args := os.Args[1:]
	if err := run(args, os.Stdin, os.Stdout); err != nil {
		if wantJSONErrors(args) {
			env := map[string]any{
				"ok": false,
				"error": map[string]string{
					"type":    "parse_error",
					"message": err.Error(),
				},
			}
			b, _ := json.Marshal(env)
			fmt.Fprintln(os.Stderr, string(b))
		} else {
			fmt.Fprintln(os.Stderr, "ofxnorm:", err)
		}
		os.Exit(exitError)
	}
	os.Exit(exitOK)
}

// wantJSONErrors reports whether --json-errors (in any accepted spelling) was
// requested, so main can format the failure as a JSON envelope on stderr.
func wantJSONErrors(args []string) bool {
	for _, a := range args {
		switch a {
		case "--json-errors", "-json-errors", "--json-errors=true", "-json-errors=true":
			return true
		}
	}
	return false
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("ofxnorm", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	var (
		format        = fs.String("format", "auto", "input format: auto, ofx, or csv")
		pretty        = fs.Bool("pretty", true, "pretty-print the JSON output")
		invertAmounts = fs.Bool("invert-amounts", false, "flip the sign of the CSV signed-amount column")
		showVersion   = fs.Bool("version", false, "print version and exit")
	)
	// Registered so parsing accepts it; the failure envelope is emitted by main
	// (which sees the raw args), keeping run's error-returning contract intact.
	fs.Bool("json-errors", false, "on failure, print a JSON error envelope to stderr")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: ofxnorm [flags] [file]\n\n")
		fmt.Fprintf(os.Stderr, "Parse an OFX/QFX or CSV bank export into normalized transaction JSON.\n")
		fmt.Fprintf(os.Stderr, "Reads stdin when no file is given.\n\nFlags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Fprintln(stdout, version)
		return nil
	}

	filename := ""
	if fs.NArg() > 0 {
		filename = fs.Arg(0)
	}

	content, name, err := readInput(filename, stdin)
	if err != nil {
		return err
	}

	stmt, err := normalizeContent(content, name, *format, csvbank.Options{InvertAmounts: *invertAmounts})
	if err != nil {
		return err
	}

	enc := json.NewEncoder(stdout)
	if *pretty {
		enc.SetIndent("", "  ")
	}
	enc.SetEscapeHTML(false)
	return enc.Encode(stmt)
}

func readInput(filename string, stdin io.Reader) (content, name string, err error) {
	if filename == "" || filename == "-" {
		b, rerr := io.ReadAll(stdin)
		if rerr != nil {
			return "", "", fmt.Errorf("reading stdin: %w", rerr)
		}
		return string(b), "", nil
	}
	b, rerr := os.ReadFile(filename)
	if rerr != nil {
		return "", "", rerr
	}
	return string(b), filepath.Base(filename), nil
}

// normalizeContent dispatches to the right parser based on the requested
// format (or detection) and returns the normalized statement.
func normalizeContent(content, filename, format string, csvOpts csvbank.Options) (*normalize.Statement, error) {
	f := normalize.Format(format)
	if format == "auto" || format == "" {
		f = normalize.Detect(content, filename)
	}

	switch f {
	case normalize.FormatOFX:
		return ofx.Parse(content)
	case normalize.FormatCSV:
		return csvbank.Parse(content, csvOpts)
	default:
		return nil, fmt.Errorf("could not detect input format; pass --format ofx or --format csv")
	}
}
