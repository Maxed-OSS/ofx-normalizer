package normalize

import (
	"fmt"
	"strings"
)

// NormalizeAmount parses a raw amount token from a bank export and returns a
// canonical signed decimal string with at least two fraction digits.
//
// It accepts the shapes banks actually emit:
//   - a plain signed decimal ("1234.5", "-42")
//   - currency symbols and codes ("$1,234.56", "USD 42.00")
//   - thousands separators ("1,234,567.89")
//   - accounting-style parentheses for negatives ("(42.00)")
//   - a trailing minus sign ("42.00-")
//
// The returned value is never localized: the decimal separator is always a dot
// and there are no grouping separators, so it round-trips cleanly through any
// decimal library downstream. Parsing is deterministic and does not depend on
// machine locale.
func NormalizeAmount(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty amount")
	}

	negative := false

	// Accounting parentheses denote a negative value.
	if strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")") {
		negative = true
		s = strings.TrimSuffix(strings.TrimPrefix(s, "("), ")")
		s = strings.TrimSpace(s)
	}

	// Trailing minus (some exports put the sign after the number).
	if strings.HasSuffix(s, "-") {
		negative = true
		s = strings.TrimSpace(strings.TrimSuffix(s, "-"))
	}
	// Leading minus or explicit plus.
	if strings.HasPrefix(s, "-") {
		negative = !negative
		s = strings.TrimSpace(strings.TrimPrefix(s, "-"))
	} else if strings.HasPrefix(s, "+") {
		s = strings.TrimSpace(strings.TrimPrefix(s, "+"))
	}

	// Strip everything that is not a digit, dot, or comma. This removes
	// currency symbols ("$", "EUR ") and stray spaces.
	var digits strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9', r == '.', r == ',':
			digits.WriteRune(r)
		}
	}
	cleaned := digits.String()
	if cleaned == "" {
		return "", fmt.Errorf("no numeric content in amount: %q", raw)
	}

	cleaned = stripGrouping(cleaned)

	whole, frac, err := splitDecimal(cleaned)
	if err != nil {
		return "", fmt.Errorf("amount %q: %w", raw, err)
	}

	// Pad fraction to at least two digits for a stable money representation.
	for len(frac) < 2 {
		frac += "0"
	}

	if whole == "" {
		whole = "0"
	}
	whole = strings.TrimLeft(whole, "0")
	if whole == "" {
		whole = "0"
	}

	out := whole + "." + frac
	if negative && !isZero(whole, frac) {
		out = "-" + out
	}
	return out, nil
}

// stripGrouping removes thousands separators while keeping the decimal point.
// It supports both "1,234.56" (comma group, dot decimal) and "1.234,56"
// (dot group, comma decimal) by inspecting which separator appears last.
func stripGrouping(s string) string {
	lastComma := strings.LastIndex(s, ",")
	lastDot := strings.LastIndex(s, ".")

	switch {
	case lastComma == -1 && lastDot == -1:
		return s
	case lastComma == -1:
		// Only dots present. If there is more than one dot they are grouping
		// separators; the last dot is the decimal point only if it is unique.
		if strings.Count(s, ".") > 1 {
			return strings.ReplaceAll(s, ".", "")
		}
		return s
	case lastDot == -1:
		// Only commas present. A single comma is the decimal separator;
		// multiple commas are grouping.
		if strings.Count(s, ",") > 1 {
			return strings.ReplaceAll(s, ",", "")
		}
		return strings.Replace(s, ",", ".", 1)
	case lastDot > lastComma:
		// Dot is the decimal separator; commas are grouping.
		return strings.ReplaceAll(s, ",", "")
	default:
		// Comma is the decimal separator; dots are grouping.
		noDots := strings.ReplaceAll(s, ".", "")
		return strings.Replace(noDots, ",", ".", 1)
	}
}

// splitDecimal splits a cleaned numeric string (dot decimal, no grouping) into
// whole and fraction parts.
func splitDecimal(s string) (whole, frac string, err error) {
	parts := strings.Split(s, ".")
	switch len(parts) {
	case 1:
		whole = parts[0]
	case 2:
		whole, frac = parts[0], parts[1]
	default:
		return "", "", fmt.Errorf("malformed decimal %q", s)
	}
	for _, r := range whole + frac {
		if r < '0' || r > '9' {
			return "", "", fmt.Errorf("non-numeric digit in %q", s)
		}
	}
	return whole, frac, nil
}

func isZero(whole, frac string) bool {
	return strings.Trim(whole, "0") == "" && strings.Trim(frac, "0") == ""
}
