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

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "ofxnorm:", err)
		os.Exit(1)
	}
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
