package normalize

import "testing"

func TestDetect(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		filename string
		want     Format
	}{
		{"ofx by extension", "anything", "stmt.ofx", FormatOFX},
		{"qfx by extension", "anything", "stmt.qfx", FormatOFX},
		{"csv by extension", "anything", "stmt.csv", FormatCSV},
		{"ofx header sniff", "OFXHEADER:100\nDATA:OFXSGML\n<OFX>", "", FormatOFX},
		{"ofx xml sniff", "<?OFX?><OFX><STMTTRN>", "", FormatOFX},
		{"csv sniff", "Date,Amount\n2024-01-01,10.00", "", FormatCSV},
		{"unknown", "just some prose without commas", "", FormatUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Detect(tc.content, tc.filename); got != tc.want {
				t.Errorf("Detect(%q, %q) = %v, want %v", tc.content, tc.filename, got, tc.want)
			}
		})
	}
}
