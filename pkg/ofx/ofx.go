// Package ofx parses OFX and QFX bank downloads into the normalized schema.
//
// It understands both export styles banks ship:
//
//   - OFX 1.x SGML, where tags are often unclosed (<TRNAMT>-42.00 on its own
//     line), preceded by a colon-delimited header block.
//   - OFX 2.x XML, which is well-formed XML with an <?OFX ...?> declaration.
//
// Both styles are read by a single tag tokenizer, so there is no external OFX
// dependency and the binary stays self-contained.
package ofx

import (
	"fmt"
	"strings"

	"github.com/maxed-oss/ofx-normalizer/pkg/normalize"
)

// Parse reads OFX or QFX content and returns a normalized Statement.
func Parse(content string) (*normalize.Statement, error) {
	body := stripHeader(content)
	tokens := tokenize(body)
	if len(tokens) == 0 {
		return nil, fmt.Errorf("ofx: no tags found")
	}

	stmt := normalize.NewStatement("ofx")

	var (
		cur     normalize.Transaction
		inTxn   bool
		currDef string
	)

	flush := func() {
		if inTxn {
			stmt.Transactions = append(stmt.Transactions, cur)
		}
		cur = normalize.Transaction{}
		inTxn = false
	}

	for _, tk := range tokens {
		name := strings.ToUpper(tk.name)
		switch {
		case tk.closing:
			switch name {
			case "STMTTRN":
				flush()
			}
			continue
		case name == "STMTTRN":
			// Opening a new transaction; flush any in progress defensively.
			flush()
			inTxn = true
			continue
		}

		val := strings.TrimSpace(tk.value)
		switch name {
		case "CURDEF":
			currDef = val
		case "ACCTID":
			stmt.Account.ID = val
		case "ACCTTYPE":
			stmt.Account.Type = val
		case "BANKID":
			stmt.Account.RoutingNumber = val
		case "ORG":
			if stmt.Account.Institution == "" {
				stmt.Account.Institution = val
			}
		case "FID":
			// keep ORG as the human label; FID is numeric, ignore for label
		}

		if !inTxn || val == "" {
			continue
		}

		switch name {
		case "TRNTYPE":
			cur.Type = val
		case "DTPOSTED", "DTUSER":
			if cur.Date == "" {
				if d, err := normalize.NormalizeDate(ofxDate(val)); err == nil {
					cur.Date = d
				}
			}
		case "TRNAMT":
			if amt, err := normalize.NormalizeAmount(val); err == nil {
				cur.Amount = amt
				cur.Direction = normalize.DirectionFor(amt)
			}
		case "FITID":
			cur.ID = val
		case "CHECKNUM":
			cur.CheckNumber = val
		case "NAME":
			if cur.Description == "" {
				cur.Description = val
			}
		case "MEMO":
			if cur.Description == "" {
				cur.Description = val
			} else if cur.Description != val {
				cur.Description = cur.Description + " - " + val
			}
		case "PAYEE":
			if cur.Description == "" {
				cur.Description = val
			}
		}
	}
	flush()

	if currDef != "" {
		for i := range stmt.Transactions {
			if stmt.Transactions[i].Currency == "" {
				stmt.Transactions[i].Currency = currDef
			}
		}
	}

	if len(stmt.Transactions) == 0 {
		return nil, fmt.Errorf("ofx: no STMTTRN transactions found")
	}
	return stmt, nil
}

// stripHeader removes the OFX 1.x colon-delimited header block (everything up
// to the first SGML/XML tag) and the OFX 2.x <?...?> processing instructions.
func stripHeader(s string) string {
	idx := strings.Index(s, "<")
	if idx > 0 {
		s = s[idx:]
	}
	// Drop any processing instructions like <?xml ...?> and <?OFX ...?>.
	for {
		start := strings.Index(s, "<?")
		if start == -1 {
			break
		}
		end := strings.Index(s[start:], "?>")
		if end == -1 {
			break
		}
		s = s[:start] + s[start+end+2:]
	}
	return s
}

// token is one parsed SGML/XML tag plus any inline value that followed it on
// the same logical line (OFX 1.x style).
type token struct {
	name    string
	value   string
	closing bool
}

// tokenize walks the OFX body and yields tokens. For each opening tag it
// captures the text that follows up to the next "<". Closing tags ("</X>") are
// flagged. This single pass handles both the unclosed SGML style and the
// well-formed XML style.
func tokenize(s string) []token {
	var tokens []token
	i := 0
	n := len(s)
	for i < n {
		lt := strings.IndexByte(s[i:], '<')
		if lt == -1 {
			break
		}
		i += lt
		gt := strings.IndexByte(s[i:], '>')
		if gt == -1 {
			break
		}
		tag := s[i+1 : i+gt]
		i += gt + 1

		tag = strings.TrimSpace(tag)
		if tag == "" {
			continue
		}
		closing := false
		if strings.HasPrefix(tag, "/") {
			closing = true
			tag = strings.TrimPrefix(tag, "/")
		}
		// Strip any attributes from the tag name.
		if sp := strings.IndexByte(tag, ' '); sp != -1 {
			tag = tag[:sp]
		}
		// Self-closing XML tag.
		tag = strings.TrimSuffix(tag, "/")
		if tag == "" {
			continue
		}

		// Capture inline value: text between this tag and the next "<".
		val := ""
		if next := strings.IndexByte(s[i:], '<'); next != -1 {
			val = s[i : i+next]
		} else {
			val = s[i:]
		}
		tokens = append(tokens, token{
			name:    tag,
			value:   unescapeXML(val),
			closing: closing,
		})
	}
	return tokens
}

// ofxDate trims an OFX datetime to its date portion. OFX dates look like
// "20240115" or "20240115120000.000[-5:EST]"; only the leading YYYYMMDD is the
// posting date.
func ofxDate(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 8 {
		return s[:8]
	}
	return s
}

var xmlReplacer = strings.NewReplacer(
	"&amp;", "&",
	"&lt;", "<",
	"&gt;", ">",
	"&quot;", `"`,
	"&apos;", "'",
	"&#38;", "&",
)

func unescapeXML(s string) string {
	if !strings.ContainsRune(s, '&') {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(xmlReplacer.Replace(s))
}
