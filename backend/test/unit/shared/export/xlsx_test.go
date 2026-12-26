package export_test

import (
	"testing"

	"hrgo/backend/internal/shared/export"
)

func TestBuildAndParseXLSXRoundTrip(t *testing.T) {
	headers := []string{"employeeCode", "employeeName", "status", "formula"}
	rows := [][]string{
		{"EMP-001", "Aung Kyaw (အောင်ကျော်)", "PRESENT", "=SUM(A1)"},
		{"EMP-002", "Su Myat", "LATE", "Regular"},
	}

	raw, err := export.BuildXLSX("Attendance Export [2026]", headers, rows)
	if err != nil {
		t.Fatalf("BuildXLSX failed: %v", err)
	}

	parsed, err := export.ParseXLSXRows(raw)
	if err != nil {
		t.Fatalf("ParseXLSXRows failed: %v", err)
	}
	if len(parsed) != 3 {
		t.Fatalf("expected 3 rows (header + 2 data rows), got %d: %+v", len(parsed), parsed)
	}
	if parsed[0][0] != "employeeCode" || parsed[1][1] != "Aung Kyaw (အောင်ကျော်)" {
		t.Fatalf("unexpected unicode roundtrip values: %+v", parsed)
	}
	if parsed[1][3] != "'=SUM(A1)" {
		t.Fatalf("expected formula cell sanitization prefix, got %q", parsed[1][3])
	}
}
