package export

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// SanitizeCell neutralizes spreadsheet formula injection (CSV injection)
// by prefixing values that start with formula control characters with a single quote.
func SanitizeCell(value string) string {
	trimmed := strings.TrimLeft(value, " ")
	if len(trimmed) > 0 {
		switch trimmed[0] {
		case '=', '+', '-', '@', '\t', '\r':
			return "'" + value
		}
	}
	return value
}

// BuildCSV encodes headers and rows into a UTF-8 CSV byte slice with formula sanitization.
func BuildCSV(headers []string, rows [][]string) ([]byte, error) {
	var buf bytes.Buffer
	// Write UTF-8 BOM so Excel opens Unicode text cleanly.
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	w := csv.NewWriter(&buf)
	safeHeaders := make([]string, len(headers))
	for i, h := range headers {
		safeHeaders[i] = SanitizeCell(h)
	}
	if err := w.Write(safeHeaders); err != nil {
		return nil, err
	}
	for _, row := range rows {
		safeRow := make([]string, len(row))
		for i, cell := range row {
			safeRow[i] = SanitizeCell(cell)
		}
		if err := w.Write(safeRow); err != nil {
			return nil, err
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteCSV streams a sanitized CSV file response over HTTP.
func WriteCSV(c *gin.Context, filename string, headers []string, rows [][]string) error {
	data, err := BuildCSV(headers, rows)
	if err != nil {
		return err
	}
	cleanName := strings.NewReplacer("\"", "", "\r", "", "\n", "", "/", "_", "\\", "_").Replace(filename)
	if !strings.HasSuffix(strings.ToLower(cleanName), ".csv") {
		cleanName += ".csv"
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, cleanName))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
	return nil
}
