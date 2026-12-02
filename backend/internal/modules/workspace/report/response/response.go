package response

import (
	"encoding/json"
	"time"
)

type ReportFormFieldResponse struct {
	ID           string `json:"id"`
	FieldName    string `json:"fieldName"`
	FieldLabel   string `json:"fieldLabel"`
	DataType     string `json:"dataType"`
	DisplayOrder int    `json:"displayOrder"`
}

type ReportFormResponse struct {
	ID                 string                    `json:"id"`
	ReportDefinitionID string                    `json:"reportDefinitionId"`
	FormName           string                    `json:"formName"`
	Version            int                       `json:"version"`
	Status             string                    `json:"status"`
	Fields             []ReportFormFieldResponse `json:"fields"`
	CreatedAt          time.Time                 `json:"createdAt"`
	UpdatedAt          time.Time                 `json:"updatedAt"`
}

type ReportDefinitionResponse struct {
	ID              string               `json:"id"`
	OrganizationID  *string              `json:"organizationId,omitempty"`
	ReportCode      string               `json:"reportCode"`
	ReportName      string               `json:"reportName"`
	ReportType      string               `json:"reportType"`
	SourceType      string               `json:"sourceType"`
	IsSystemDefault bool                 `json:"isSystemDefault"`
	Status          string               `json:"status"`
	Forms           []ReportFormResponse `json:"forms,omitempty"`
	CreatedAt       time.Time            `json:"createdAt"`
	UpdatedAt       time.Time            `json:"updatedAt"`
}

type ReportPeriod struct {
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

type ReportColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

type GeneratedReportResponse struct {
	RunID          string           `json:"runId,omitempty"`
	ReportCode     string           `json:"reportCode"`
	ReportName     string           `json:"reportName"`
	SourceType     string           `json:"sourceType"`
	Period         ReportPeriod     `json:"period"`
	AppliedFilters map[string]any   `json:"appliedFilters"`
	GeneratedAt    time.Time        `json:"generatedAt"`
	Summary        map[string]any   `json:"summary"`
	Columns        []ReportColumn   `json:"columns"`
	Rows           []map[string]any `json:"rows"`
	TotalRows      int              `json:"totalRows"`
}

type ReportRunResponse struct {
	ID                 string          `json:"id"`
	OrganizationID     *string         `json:"organizationId,omitempty"`
	ReportDefinitionID string          `json:"reportDefinitionId"`
	ReportCode         string          `json:"reportCode,omitempty"`
	ReportName         string          `json:"reportName,omitempty"`
	SourceType         string          `json:"sourceType,omitempty"`
	RequestedByType    string          `json:"requestedByType"`
	RequestedByID      string          `json:"requestedById"`
	GeneratedAt        time.Time       `json:"generatedAt"`
	FilterJSON         json.RawMessage `json:"filters"`
	FileReference      *string         `json:"fileReference,omitempty"`
	Status             string          `json:"status"`
	RowCount           int             `json:"rowCount"`
	CreatedAt          time.Time       `json:"createdAt"`
}

type MobileReportSummaryResponse struct {
	EmployeeID  string           `json:"employeeId"`
	Period      ReportPeriod     `json:"period"`
	Year        int              `json:"year"`
	GeneratedAt time.Time        `json:"generatedAt"`
	Attendance  map[string]any   `json:"attendance"`
	Overtime    map[string]any   `json:"overtime"`
	Leave       []map[string]any `json:"leaveBalances"`
}
