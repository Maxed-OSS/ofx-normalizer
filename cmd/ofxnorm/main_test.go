package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/maxed-oss/ofx-normalizer/pkg/normalize"
)

func TestRunCSVFromStdin(t *testing.T) {
	in := strings.NewReader("Date,Description,Amount\n01/05/2024,Coffee,-42.00\n")
	var out bytes.Buffer
	if err := run([]string{"--format", "csv"}, in, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	var stmt normalize.Statement
	if err := json.Unmarshal(out.Bytes(), &stmt); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if stmt.SourceFormat != "csv" || len(stmt.Transactions) != 1 {
		t.Fatalf("unexpected statement: %+v", stmt)
	}
	if stmt.Transactions[0].Amount != "-42.00" {
		t.Errorf("amount = %q, want -42.00", stmt.Transactions[0].Amount)
	}
}

func TestRunAutoDetectOFX(t *testing.T) {
	ofx := "OFXHEADER:100\n<OFX><BANKTRANLIST><STMTTRN><DTPOSTED>20240101" +
		"<TRNAMT>-5.00<FITID>A1<NAME>X</STMTTRN></BANKTRANLIST></OFX>"
	in := strings.NewReader(ofx)
	var out bytes.Buffer
	if err := run([]string{}, in, &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), `"source_format": "ofx"`) {
		t.Errorf("expected ofx source_format, got: %s", out.String())
	}
}

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--version"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("run: %v", err)
	}
	if strings.TrimSpace(out.String()) != version {
		t.Errorf("version output = %q, want %q", out.String(), version)
	}
}

func TestRunUnknownFormat(t *testing.T) {
	in := strings.NewReader("just prose no structure")
	var out bytes.Buffer
	if err := run([]string{}, in, &out); err == nil {
		t.Error("expected error for undetectable input")
	}
}
