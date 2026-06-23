// Package normalize defines the single normalized transaction schema that every
// parser in this module emits, along with helpers for amounts and dates.
//
// One schema, one sign convention, one date format. Whether a transaction came
// from an OFX/QFX download or a CSV export, downstream code only ever sees a
// Transaction value with the same shape.
package normalize

import (
	"fmt"
	"strings"
	"time"
)

// SchemaVersion identifies the normalized schema. It is emitted on every
// Statement so consumers can detect the shape they are reading.
const SchemaVersion = "1.0"

// Direction is the side of the ledger a transaction moves money on. It is
// derived from the sign of the amount and is provided as an explicit,
// human-readable field so consumers do not have to re-derive it.
type Direction string

const (
	// Debit is money leaving the account (a negative amount).
	Debit Direction = "debit"
	// Credit is money entering the account (a positive amount).
	Credit Direction = "credit"
)

// Sign convention: Amount is signed. Money leaving the account is negative
// (a debit); money entering the account is positive (a credit). This matches
// the convention banks use in OFX TRNAMT and in signed-amount CSV columns, and
// it is applied uniformly so a debit always reads the same way regardless of
// source format.

// Transaction is one normalized line item.
type Transaction struct {
	// Date is the posting or transaction date, normalized to YYYY-MM-DD.
	Date string `json:"date"`
	// Amount is the signed amount as a decimal string with two or more
	// fraction digits (for example "-42.00"). It is kept as a string to avoid
	// binary floating point rounding in financial data.
	Amount string `json:"amount"`
	// Currency is the ISO 4217 currency code when the source provides one.
	Currency string `json:"currency,omitempty"`
	// Direction is "debit" or "credit", derived from the sign of Amount.
	Direction Direction `json:"direction"`
	// Description is the free-text memo or payee for the transaction.
	Description string `json:"description"`
	// Type is the source-provided transaction type when available (for OFX,
	// the TRNTYPE such as DEBIT, CREDIT, CHECK, POS).
	Type string `json:"type,omitempty"`
	// ID is a stable per-transaction identifier from the source when present
	// (for OFX, the FITID). It is the strongest dedup key available.
	ID string `json:"id,omitempty"`
	// CheckNumber is the check number when the source provides one.
	CheckNumber string `json:"check_number,omitempty"`
}

// Account describes the account a statement belongs to. Fields are populated
// only when the source format carries them (OFX does, plain CSV usually
// does not).
type Account struct {
	// ID is the account identifier (for OFX, ACCTID).
	ID string `json:"id,omitempty"`
	// Type is the account type (for OFX, ACCTTYPE such as CHECKING).
	Type string `json:"type,omitempty"`
	// RoutingNumber is the bank routing number when present (OFX BANKID).
	RoutingNumber string `json:"routing_number,omitempty"`
	// Institution is the financial institution name or org when present.
	Institution string `json:"institution,omitempty"`
}

// Statement is the top-level normalized document a parse produces.
type Statement struct {
	// SchemaVersion is the version of this normalized schema.
	SchemaVersion string `json:"schema_version"`
	// SourceFormat is the format the statement was parsed from
	// ("ofx" or "csv").
	SourceFormat string `json:"source_format"`
	// Account carries account metadata when the source provides it.
	Account Account `json:"account"`
	// Transactions is the normalized list of line items, in source order.
	Transactions []Transaction `json:"transactions"`
}

// NewStatement returns a Statement with the schema version and source format
// set and an initialized (non-nil) transaction slice.
func NewStatement(sourceFormat string) *Statement {
	return &Statement{
		SchemaVersion: SchemaVersion,
		SourceFormat:  sourceFormat,
		Transactions:  []Transaction{},
	}
}

// DirectionFor returns the Direction implied by a signed amount string. A
// leading minus sign means a debit; anything else is a credit. A zero amount
// is treated as a credit so the field is always populated deterministically.
func DirectionFor(amount string) Direction {
	if strings.HasPrefix(strings.TrimSpace(amount), "-") {
		return Debit
	}
	return Credit
}

// dateLayouts are the input date formats the parsers accept, tried in order.
// The first that parses cleanly wins.
var dateLayouts = []string{
	"2006-01-02",
	"01/02/2006",
	"1/2/2006",
	"01-02-2006",
	"02/01/2006",
	"2006/01/02",
	"01/02/06",
	"1/2/06",
	"02-Jan-2006",
	"Jan 2, 2006",
	"20060102",
	time.RFC3339,
}

// NormalizeDate parses a date in any of the accepted input layouts and returns
// it in canonical YYYY-MM-DD form. It returns an error if no layout matches.
func NormalizeDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("empty date")
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	return "", fmt.Errorf("unrecognized date format: %q", s)
}
