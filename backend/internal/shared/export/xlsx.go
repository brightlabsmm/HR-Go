package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// IsSpreadsheetFormat returns true if format requests CSV or XLSX download.
func IsSpreadsheetFormat(format string) bool {
	f := strings.ToLower(strings.TrimSpace(format))
	return f == "csv" || f == "xlsx" || f == "excel"
}

// IsXLSXFormat returns true when the requested format is Excel (.xlsx).
func IsXLSXFormat(format string) bool {
	f := strings.ToLower(strings.TrimSpace(format))
	return f == "xlsx" || f == "excel"
}

// BuildXLSX encodes headers and rows into a standards-compliant .xlsx workbook byte slice.
func BuildXLSX(sheetName string, headers []string, rows [][]string) ([]byte, error) {
	cleanSheet := sanitizeSheetName(sheetName)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	entries := []struct {
		name string
		body string
	}{
		{
			name: "[Content_Types].xml",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
				`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>` +
				`<Default Extension="xml" ContentType="application/xml"/>` +
				`<Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>` +
				`<Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>` +
				`<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>` +
				`</Types>`,
		},
		{
			name: "_rels/.rels",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>` +
				`</Relationships>`,
		},
		{
			name: "xl/workbook.xml",
			body: fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`+
				`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships">`+
				`<sheets><sheet name="%s" sheetId="1" r:id="rId1"/></sheets>`+
				`</workbook>`, xmlEscape(cleanSheet)),
		},
		{
			name: "xl/_rels/workbook.xml.rels",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>` +
				`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
				`</Relationships>`,
		},
		{
			name: "xl/styles.xml",
			body: `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` +
				`<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` +
				`<fonts count="2"><font><sz val="11"/><name val="Calibri"/></font><font><b/><sz val="11"/><name val="Calibri"/></font></fonts>` +
				`<fills count="2"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill></fills>` +
				`<borders count="1"><border><left/><right/><top/><bottom/><diagonal/></border></borders>` +
				`<cellStyleXfs count="1"><xf numFmtId="0" fontId="0" fillId="0" borderId="0"/></cellStyleXfs>` +
				`<cellXfs count="2"><xf numFmtId="0" fontId="0" fillId="0" borderId="0" xfId="0"/><xf numFmtId="0" fontId="1" fillId="0" borderId="0" xfId="0" applyFont="1"/></cellXfs>` +
				`</styleSheet>`,
		},
		{
			name: "xl/worksheets/sheet1.xml",
			body: buildSheetXML(headers, rows),
		},
	}

	for _, e := range entries {
		fw, err := zw.Create(e.name)
		if err != nil {
			return nil, err
		}
		if _, err := fw.Write([]byte(e.body)); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// WriteXLSX streams an .xlsx download response over HTTP.
func WriteXLSX(c *gin.Context, filename, sheetName string, headers []string, rows [][]string) error {
	data, err := BuildXLSX(sheetName, headers, rows)
	if err != nil {
		return err
	}
	cleanName := strings.NewReplacer("\"", "", "\r", "", "\n", "", "/", "_", "\\", "_").Replace(filename)
	lower := strings.ToLower(cleanName)
	cleanName = strings.TrimSuffix(cleanName, ".csv")
	if !strings.HasSuffix(lower, ".xlsx") {
		cleanName += ".xlsx"
	}
	c.Header("Content-Type", xlsxContentType)
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, cleanName))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, xlsxContentType, data)
	return nil
}

// WriteTabular writes either CSV or XLSX depending on format ("xlsx"/"excel" vs CSV).
func WriteTabular(c *gin.Context, format, filename, sheetName string, headers []string, rows [][]string) error {
	if IsXLSXFormat(format) {
		return WriteXLSX(c, filename, sheetName, headers, rows)
	}
	return WriteCSV(c, filename, headers, rows)
}

// ParseXLSXRows parses the first worksheet of an .xlsx file into a slice of string rows.
func ParseXLSXRows(data []byte) ([][]string, error) {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("invalid xlsx archive: %w", err)
	}

	var sharedStrings []string
	var sheetFiles []*zip.File
	for _, f := range zr.File {
		switch {
		case f.Name == "xl/sharedStrings.xml":
			ss, err := readSharedStrings(f)
			if err != nil {
				return nil, err
			}
			sharedStrings = ss
		case strings.HasPrefix(f.Name, "xl/worksheets/") && strings.HasSuffix(f.Name, ".xml"):
			sheetFiles = append(sheetFiles, f)
		}
	}
	if len(sheetFiles) == 0 {
		return nil, fmt.Errorf("xlsx contains no worksheet")
	}
	sort.Slice(sheetFiles, func(i, j int) bool {
		return sheetFiles[i].Name < sheetFiles[j].Name
	})
	return readWorksheetRows(sheetFiles[0], sharedStrings)
}

func sanitizeSheetName(name string) string {
	clean := strings.Map(func(r rune) rune {
		switch r {
		case '[', ']', '*', '?', '/', '\\', ':':
			return ' '
		default:
			return r
		}
	}, strings.TrimSpace(name))
	if clean == "" {
		clean = "Sheet1"
	}
	runes := []rune(clean)
	if len(runes) > 31 {
		clean = string(runes[:31])
	}
	return clean
}

func colIndexToName(idx int) string {
	name := ""
	for n := idx + 1; n > 0; {
		n--
		name = string(rune('A'+(n%26))) + name
		n /= 26
	}
	return name
}

func cellRefToColIndex(ref string) int {
	col := 0
	found := false
	for i := 0; i < len(ref); i++ {
		ch := ref[i]
		if ch >= 'a' && ch <= 'z' {
			ch = ch - 'a' + 'A'
		}
		if ch < 'A' || ch > 'Z' {
			break
		}
		found = true
		col = col*26 + int(ch-'A'+1)
	}
	if !found {
		return -1
	}
	return col - 1
}

func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}

func buildSheetXML(headers []string, rows [][]string) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	b.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)

	writeRow := func(rowNum int, cells []string, style int) {
		fmt.Fprintf(&b, `<row r="%d">`, rowNum)
		for colIdx, val := range cells {
			ref := colIndexToName(colIdx) + strconv.Itoa(rowNum)
			safe := SanitizeCell(val)
			if style > 0 {
				fmt.Fprintf(&b, `<c r="%s" s="%d" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, style, xmlEscape(safe))
			} else {
				fmt.Fprintf(&b, `<c r="%s" t="inlineStr"><is><t xml:space="preserve">%s</t></is></c>`, ref, xmlEscape(safe))
			}
		}
		b.WriteString(`</row>`)
	}

	writeRow(1, headers, 1)
	for idx, row := range rows {
		writeRow(idx+2, row, 0)
	}
	b.WriteString(`</sheetData></worksheet>`)
	return b.String()
}

type xmlSharedStrings struct {
	Items []xmlSharedItem `xml:"si"`
}

type xmlSharedItem struct {
	Text *string      `xml:"t"`
	Runs []xmlRichRun `xml:"r"`
}

type xmlRichRun struct {
	Text string `xml:"t"`
}

func readSharedStrings(f *zip.File) ([]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	raw, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	var sst xmlSharedStrings
	if err := xml.Unmarshal(raw, &sst); err != nil {
		return nil, fmt.Errorf("parse sharedStrings: %w", err)
	}
	out := make([]string, 0, len(sst.Items))
	for _, it := range sst.Items {
		if it.Text != nil {
			out = append(out, *it.Text)
			continue
		}
		var sb strings.Builder
		for _, r := range it.Runs {
			sb.WriteString(r.Text)
		}
		out = append(out, sb.String())
	}
	return out, nil
}

type xmlWorksheet struct {
	SheetData struct {
		Rows []xmlSheetRow `xml:"row"`
	} `xml:"sheetData"`
}

type xmlSheetRow struct {
	Cells []xmlSheetCell `xml:"c"`
}

type xmlSheetCell struct {
	Ref   string        `xml:"r,attr"`
	Type  string        `xml:"t,attr"`
	Value string        `xml:"v"`
	IS    xmlSharedItem `xml:"is"`
}

func readWorksheetRows(f *zip.File, sharedStrings []string) ([][]string, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	raw, err := io.ReadAll(rc)
	if err != nil {
		return nil, err
	}
	var ws xmlWorksheet
	if err := xml.Unmarshal(raw, &ws); err != nil {
		return nil, fmt.Errorf("parse worksheet: %w", err)
	}

	out := make([][]string, 0, len(ws.SheetData.Rows))
	for _, r := range ws.SheetData.Rows {
		if len(r.Cells) == 0 {
			continue
		}
		maxCol := len(r.Cells) - 1
		for _, c := range r.Cells {
			if idx := cellRefToColIndex(c.Ref); idx > maxCol {
				maxCol = idx
			}
		}
		row := make([]string, maxCol+1)
		hasContent := false
		for seqIdx, c := range r.Cells {
			colIdx := cellRefToColIndex(c.Ref)
			if colIdx < 0 {
				colIdx = seqIdx
			}
			val := extractCellValue(c, sharedStrings)
			if strings.TrimSpace(val) != "" {
				hasContent = true
			}
			row[colIdx] = val
		}
		if hasContent {
			out = append(out, row)
		}
	}
	return out, nil
}

func extractCellValue(c xmlSheetCell, sharedStrings []string) string {
	switch c.Type {
	case "s":
		idx, err := strconv.Atoi(strings.TrimSpace(c.Value))
		if err == nil && idx >= 0 && idx < len(sharedStrings) {
			return sharedStrings[idx]
		}
		return ""
	case "inlineStr":
		if c.IS.Text != nil {
			return *c.IS.Text
		}
		var sb strings.Builder
		for _, r := range c.IS.Runs {
			sb.WriteString(r.Text)
		}
		return sb.String()
	default:
		return c.Value
	}
}
