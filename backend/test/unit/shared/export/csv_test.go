package export_test

import (
	"strings"
	"testing"

	"hrgo/backend/internal/shared/export"
)

func TestSanitizeCellPreventsFormulaInjection(t *testing.T) {
	cases := map[string]string{
		"=SUM(A1:A2)":  "'=SUM(A1:A2)",
		"+1+1":         "'+1+1",
		"-cmd":         "'-cmd",
		"@evil":        "'@evil",
		"  =1+1":       "'  =1+1",
		"Normal Value": "Normal Value",
	}
	for input, want := range cases {
		if got := export.SanitizeCell(input); got != want {
			t.Errorf("SanitizeCell(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestBuildCSVIncludesSanitizedRows(t *testing.T) {
	data, err := export.BuildCSV([]string{"Code", "Name"}, [][]string{
		{"EMP-001", "=HYPERLINK(\"http://evil\")"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, "'=HYPERLINK") {
		t.Fatalf("expected sanitized formula cell in CSV, got: %s", s)
	}
}
