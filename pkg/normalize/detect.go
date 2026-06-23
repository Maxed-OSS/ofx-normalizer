package normalize

import "strings"

// Format identifies an input bank-export format.
type Format string

const (
	// FormatOFX is OFX or QFX (SGML or XML style).
	FormatOFX Format = "ofx"
	// FormatCSV is a delimited bank CSV export.
	FormatCSV Format = "csv"
	// FormatUnknown means the content could not be classified.
	FormatUnknown Format = "unknown"
)

// Detect classifies bank-export content as OFX/QFX or CSV by inspecting its
// shape. It is used when the caller does not specify a format explicitly. The
// filename, when known, breaks ties; pass "" when no name is available.
func Detect(content, filename string) Format {
	if f := byExtension(filename); f != FormatUnknown {
		return f
	}

	head := content
	if len(head) > 4096 {
		head = head[:4096]
	}
	upper := strings.ToUpper(head)

	if strings.Contains(upper, "OFXHEADER") ||
		strings.Contains(upper, "<OFX>") ||
		strings.Contains(upper, "<STMTTRN>") ||
		strings.Contains(upper, "<TRNAMT>") {
		return FormatOFX
	}

	// A first line with several comma-separated cells looks like CSV.
	firstLine := head
	if nl := strings.IndexAny(head, "\r\n"); nl != -1 {
		firstLine = head[:nl]
	}
	if strings.Count(firstLine, ",") >= 1 {
		return FormatCSV
	}
	return FormatUnknown
}

func byExtension(filename string) Format {
	lower := strings.ToLower(filename)
	switch {
	case strings.HasSuffix(lower, ".ofx"), strings.HasSuffix(lower, ".qfx"):
		return FormatOFX
	case strings.HasSuffix(lower, ".csv"):
		return FormatCSV
	default:
		return FormatUnknown
	}
}
