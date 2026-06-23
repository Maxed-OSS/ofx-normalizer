package normalize

import "testing"

func TestNormalizeAmount(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{"plain positive", "42", "42.00", false},
		{"one fraction digit", "1234.5", "1234.50", false},
		{"already two digits", "-42.00", "-42.00", false},
		{"currency symbol", "$1,234.56", "1234.56", false},
		{"currency code prefix", "USD 42.00", "42.00", false},
		{"thousands grouping", "1,234,567.89", "1234567.89", false},
		{"accounting parens", "(42.00)", "-42.00", false},
		{"trailing minus", "42.00-", "-42.00", false},
		{"leading plus", "+19.99", "19.99", false},
		{"euro decimal comma", "1.234,56", "1234.56", false},
		{"single comma decimal", "42,00", "42.00", false},
		{"leading zeros", "0042.00", "42.00", false},
		{"zero stays unsigned", "(0.00)", "0.00", false},
		{"empty", "", "", true},
		{"no digits", "$", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NormalizeAmount(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tc.in, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("NormalizeAmount(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestNormalizeDate(t *testing.T) {
	tests := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"2024-01-05", "2024-01-05", false},
		{"01/05/2024", "2024-01-05", false},
		{"1/5/2024", "2024-01-05", false},
		{"20240105", "2024-01-05", false},
		{"Jan 5, 2024", "2024-01-05", false},
		{"05-Jan-2024", "2024-01-05", false},
		{"", "", true},
		{"not a date", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			got, err := NormalizeDate(tc.in)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q", tc.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.in, err)
			}
			if got != tc.want {
				t.Errorf("NormalizeDate(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDirectionFor(t *testing.T) {
	tests := []struct {
		in   string
		want Direction
	}{
		{"-42.00", Debit},
		{"42.00", Credit},
		{"0.00", Credit},
		{"  -1.00", Debit},
	}
	for _, tc := range tests {
		if got := DirectionFor(tc.in); got != tc.want {
			t.Errorf("DirectionFor(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
