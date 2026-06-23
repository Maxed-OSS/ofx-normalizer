// Package csvbank parses bank-exported CSV statements into the normalized
// schema.
//
// Real-world CSV exports vary: some give a single signed Amount column, others
// split Debit and Credit into two columns. Header names differ across banks
// (Date vs "Posting Date" vs "Transaction Date"; Description vs Memo vs
// Payee). This parser detects the relevant columns by matching headers against
// a broad alias table, so the common exports from major banks parse without
// per-bank configuration.
package csvbank

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"github.com/maxed-oss/ofx-normalizer/pkg/normalize"
)

// Options tunes parsing for exports that do not self-describe.
type Options struct {
	// InvertAmounts flips the sign of the signed-amount column. Some banks
	// export spending as a positive number; set this to make spending
	// negative (a debit) to match the normalized convention.
	InvertAmounts bool
}

// columnAliases maps a logical field to the header strings that identify it.
// Matching is case-insensitive and ignores surrounding whitespace.
var columnAliases = map[string][]string{
	"date": {
		"date", "transaction date", "trans date", "posting date",
		"posted date", "post date", "date posted", "effective date",
	},
	"amount": {
		"amount", "transaction amount", "amount (usd)", "value",
	},
	"debit": {
		"debit", "withdrawal", "withdrawals", "withdrawal amount",
		"money out", "paid out", "debit amount",
	},
	"credit": {
		"credit", "deposit", "deposits", "deposit amount",
		"money in", "paid in", "credit amount",
	},
	"description": {
		"description", "memo", "payee", "name", "narrative",
		"details", "transaction", "merchant", "note",
	},
	"currency": {
		"currency", "currency code", "ccy",
	},
	"type": {
		"type", "transaction type", "trans type", "category",
	},
	"checknum": {
		"check number", "check #", "check no", "cheque number", "ref",
		"reference",
	},
}

// Parse reads CSV content and returns a normalized Statement.
func Parse(content string, opts Options) (*normalize.Statement, error) {
	r := csv.NewReader(strings.NewReader(content))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true

	header, err := r.Read()
	if err == io.EOF {
		return nil, fmt.Errorf("csv: empty input")
	}
	if err != nil {
		return nil, fmt.Errorf("csv: reading header: %w", err)
	}

	idx := mapColumns(header)
	if _, ok := idx["date"]; !ok {
		return nil, fmt.Errorf("csv: could not find a date column in header %v", header)
	}
	_, hasAmount := idx["amount"]
	_, hasDebit := idx["debit"]
	_, hasCredit := idx["credit"]
	if !hasAmount && !hasDebit && !hasCredit {
		return nil, fmt.Errorf("csv: could not find an amount, debit, or credit column in header %v", header)
	}

	stmt := normalize.NewStatement("csv")

	row := 1
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("csv: row %d: %w", row+1, err)
		}
		row++
		if isBlank(rec) {
			continue
		}

		txn, err := rowToTxn(rec, idx, opts)
		if err != nil {
			return nil, fmt.Errorf("csv: row %d: %w", row, err)
		}
		if txn == nil {
			continue
		}
		stmt.Transactions = append(stmt.Transactions, *txn)
	}

	if len(stmt.Transactions) == 0 {
		return nil, fmt.Errorf("csv: no data rows found")
	}
	return stmt, nil
}

func rowToTxn(rec []string, idx map[string]int, opts Options) (*normalize.Transaction, error) {
	get := func(field string) string {
		if i, ok := idx[field]; ok && i < len(rec) {
			return strings.TrimSpace(rec[i])
		}
		return ""
	}

	date, err := normalize.NormalizeDate(get("date"))
	if err != nil {
		return nil, err
	}

	amount, err := resolveAmount(get, opts)
	if err != nil {
		return nil, err
	}
	if amount == "" {
		// A row with no amount in either column is not a transaction.
		return nil, nil
	}

	txn := &normalize.Transaction{
		Date:        date,
		Amount:      amount,
		Direction:   normalize.DirectionFor(amount),
		Description: get("description"),
		Currency:    get("currency"),
		Type:        get("type"),
		CheckNumber: get("checknum"),
	}
	return txn, nil
}

// resolveAmount produces the signed normalized amount from either a single
// signed column or a debit/credit pair.
func resolveAmount(get func(string) string, opts Options) (string, error) {
	if raw := get("amount"); raw != "" {
		amt, err := normalize.NormalizeAmount(raw)
		if err != nil {
			return "", err
		}
		if opts.InvertAmounts {
			amt = flipSign(amt)
		}
		return amt, nil
	}

	debit := get("debit")
	credit := get("credit")
	switch {
	case debit != "":
		amt, err := normalize.NormalizeAmount(debit)
		if err != nil {
			return "", err
		}
		return ensureNegative(amt), nil
	case credit != "":
		amt, err := normalize.NormalizeAmount(credit)
		if err != nil {
			return "", err
		}
		return ensurePositive(amt), nil
	default:
		return "", nil
	}
}

// mapColumns matches header cells to logical fields using the alias table.
// The first column that matches a field wins, so leftmost wins on ties.
func mapColumns(header []string) map[string]int {
	idx := make(map[string]int)
	for col, raw := range header {
		h := strings.ToLower(strings.TrimSpace(raw))
		for field, aliases := range columnAliases {
			if _, taken := idx[field]; taken {
				continue
			}
			for _, a := range aliases {
				if h == a {
					idx[field] = col
					break
				}
			}
		}
	}
	return idx
}

func ensureNegative(amt string) string {
	if strings.HasPrefix(amt, "-") || amt == "0.00" {
		return amt
	}
	return "-" + amt
}

func ensurePositive(amt string) string {
	return strings.TrimPrefix(amt, "-")
}

func flipSign(amt string) string {
	if strings.HasPrefix(amt, "-") {
		return strings.TrimPrefix(amt, "-")
	}
	if amt == "0.00" {
		return amt
	}
	return "-" + amt
}

func isBlank(rec []string) bool {
	for _, c := range rec {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
