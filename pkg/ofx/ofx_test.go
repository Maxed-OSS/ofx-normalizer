package ofx

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/maxed-oss/ofx-normalizer/pkg/normalize"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	if err != nil {
		t.Fatalf("reading fixture %s: %v", name, err)
	}
	return string(b)
}

func TestParseFixtures(t *testing.T) {
	tests := []struct {
		name         string
		fixture      string
		wantCurrency string
		wantAcctID   string
		wantCount    int
		wantFirst    normalize.Transaction
	}{
		{
			name:         "ofx 1.x sgml",
			fixture:      "sample_ofx1.ofx",
			wantCurrency: "USD",
			wantAcctID:   "0000123456789",
			wantCount:    3,
			wantFirst: normalize.Transaction{
				Date:        "2024-01-05",
				Amount:      "-42.00",
				Currency:    "USD",
				Direction:   normalize.Debit,
				Description: "COFFEE SHOP - CARD PURCHASE",
				Type:        "DEBIT",
				ID:          "202401050001",
			},
		},
		{
			name:         "ofx 2.x xml qfx",
			fixture:      "sample_ofx2.qfx",
			wantCurrency: "EUR",
			wantAcctID:   "NL12RABO0123456789",
			wantCount:    2,
			wantFirst: normalize.Transaction{
				Date:        "2024-02-03",
				Amount:      "-19.99",
				Currency:    "EUR",
				Direction:   normalize.Debit,
				Description: "BAKERY & CAFE",
				Type:        "POS",
				ID:          "X1",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, err := Parse(readFixture(t, tc.fixture))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if stmt.SourceFormat != "ofx" {
				t.Errorf("SourceFormat = %q, want ofx", stmt.SourceFormat)
			}
			if stmt.Account.ID != tc.wantAcctID {
				t.Errorf("Account.ID = %q, want %q", stmt.Account.ID, tc.wantAcctID)
			}
			if len(stmt.Transactions) != tc.wantCount {
				t.Fatalf("got %d transactions, want %d", len(stmt.Transactions), tc.wantCount)
			}
			got := stmt.Transactions[0]
			if got != tc.wantFirst {
				t.Errorf("first txn = %+v\nwant %+v", got, tc.wantFirst)
			}
			if got.Currency != tc.wantCurrency {
				t.Errorf("currency = %q, want %q", got.Currency, tc.wantCurrency)
			}
		})
	}
}

func TestParseCheckNumber(t *testing.T) {
	stmt, err := Parse(readFixture(t, "sample_ofx1.ofx"))
	if err != nil {
		t.Fatal(err)
	}
	last := stmt.Transactions[2]
	if last.CheckNumber != "1042" {
		t.Errorf("CheckNumber = %q, want 1042", last.CheckNumber)
	}
	if last.Direction != normalize.Debit {
		t.Errorf("Direction = %v, want debit", last.Direction)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"no transactions", "<OFX><CURDEF>USD</CURDEF></OFX>"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse(tc.in); err == nil {
				t.Errorf("expected error for %q", tc.name)
			}
		})
	}
}
