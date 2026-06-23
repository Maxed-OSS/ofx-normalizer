package csvbank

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
		name      string
		fixture   string
		opts      Options
		wantCount int
		want      []normalize.Transaction
	}{
		{
			name:      "signed amount column",
			fixture:   "signed_amount.csv",
			wantCount: 3,
			want: []normalize.Transaction{
				{Date: "2024-01-05", Amount: "-42.00", Currency: "USD", Direction: normalize.Debit, Description: "Coffee Shop"},
				{Date: "2024-01-10", Amount: "1500.00", Currency: "USD", Direction: normalize.Credit, Description: "Payroll Deposit"},
				{Date: "2024-01-15", Amount: "-250.50", Currency: "USD", Direction: normalize.Debit, Description: "Rent Check"},
			},
		},
		{
			name:      "split debit credit columns",
			fixture:   "debit_credit.csv",
			wantCount: 3,
			want: []normalize.Transaction{
				{Date: "2024-02-05", Amount: "-58.20", Direction: normalize.Debit, Description: "Grocery Store"},
				{Date: "2024-02-07", Amount: "12.00", Direction: normalize.Credit, Description: "Refund"},
				{Date: "2024-02-09", Amount: "-134.99", Direction: normalize.Debit, Description: "Utility Bill Check", CheckNumber: "2051"},
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			stmt, err := Parse(readFixture(t, tc.fixture), tc.opts)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if stmt.SourceFormat != "csv" {
				t.Errorf("SourceFormat = %q, want csv", stmt.SourceFormat)
			}
			if len(stmt.Transactions) != tc.wantCount {
				t.Fatalf("got %d transactions, want %d", len(stmt.Transactions), tc.wantCount)
			}
			for i, want := range tc.want {
				if got := stmt.Transactions[i]; got != want {
					t.Errorf("txn[%d] = %+v\nwant %+v", i, got, want)
				}
			}
		})
	}
}

func TestInvertAmounts(t *testing.T) {
	stmt, err := Parse(readFixture(t, "signed_amount.csv"), Options{InvertAmounts: true})
	if err != nil {
		t.Fatal(err)
	}
	// First row was -42.00; inverted it becomes a positive credit.
	first := stmt.Transactions[0]
	if first.Amount != "42.00" || first.Direction != normalize.Credit {
		t.Errorf("inverted first = %q/%v, want 42.00/credit", first.Amount, first.Direction)
	}
}

func TestHeaderAliasMatching(t *testing.T) {
	content := "Transaction Date,Payee,Value,Currency Code\n" +
		"03/01/2024,Vendor X,-10.00,USD\n"
	stmt, err := Parse(content, Options{})
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(stmt.Transactions) != 1 {
		t.Fatalf("got %d, want 1", len(stmt.Transactions))
	}
	got := stmt.Transactions[0]
	want := normalize.Transaction{
		Date: "2024-03-01", Amount: "-10.00", Currency: "USD",
		Direction: normalize.Debit, Description: "Vendor X",
	}
	if got != want {
		t.Errorf("txn = %+v, want %+v", got, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"no date column", "Foo,Bar\n1,2\n"},
		{"no amount column", "Date,Description\n2024-01-01,x\n"},
		{"no data rows", "Date,Amount\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Parse(tc.in, Options{}); err == nil {
				t.Errorf("expected error for %q", tc.name)
			}
		})
	}
}

func TestBlankRowsSkipped(t *testing.T) {
	content := "Date,Amount\n2024-01-01,10.00\n\n2024-01-02,20.00\n"
	stmt, err := Parse(content, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(stmt.Transactions) != 2 {
		t.Errorf("got %d transactions, want 2", len(stmt.Transactions))
	}
}
