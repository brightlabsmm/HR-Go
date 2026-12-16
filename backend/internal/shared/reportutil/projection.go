package reportutil

import "strings"

// Column describes a report output column key and display label.
type Column struct {
	Key   string
	Label string
}

// FormField describes a custom ReportFormField projection mapping.
type FormField struct {
	FieldName  string
	FieldLabel string
}

// ApplyFormProjection narrows and reorders report columns (and row keys) to the selected form fields.
// Returns the original columns and rows when fields is empty.
func ApplyFormProjection(
	cols []Column,
	rows []map[string]any,
	fields []FormField,
) ([]Column, []map[string]any) {
	if len(fields) == 0 {
		return cols, rows
	}

	known := make(map[string]Column, len(cols))
	for _, c := range cols {
		known[strings.ToLower(c.Key)] = c
	}

	projectedCols := make([]Column, 0, len(fields))
	for _, f := range fields {
		key := strings.TrimSpace(f.FieldName)
		if key == "" {
			continue
		}
		if canonical, ok := known[strings.ToLower(key)]; ok {
			key = canonical.Key
		}
		label := strings.TrimSpace(f.FieldLabel)
		if label == "" {
			label = key
		}
		projectedCols = append(projectedCols, Column{Key: key, Label: label})
	}
	if len(projectedCols) == 0 {
		return cols, rows
	}

	projectedRows := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		projected := make(map[string]any, len(projectedCols))
		for _, c := range projectedCols {
			if val, ok := row[c.Key]; ok {
				projected[c.Key] = val
			} else {
				projected[c.Key] = ""
			}
		}
		projectedRows = append(projectedRows, projected)
	}
	return projectedCols, projectedRows
}
