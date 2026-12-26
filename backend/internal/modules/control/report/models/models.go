package models

import (
	"encoding/json"
	"time"
)

type ReportDefinition struct {
	ID              string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID  *string    `gorm:"column:organization_id"`
	ReportCode      string     `gorm:"column:report_code"`
	ReportName      string     `gorm:"column:report_name"`
	ReportType      string     `gorm:"column:report_type"`
	SourceType      string     `gorm:"column:source_type"`
	IsSystemDefault bool       `gorm:"column:is_system_default"`
	Status          string     `gorm:"column:status"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at"`
}

func (ReportDefinition) TableName() string { return "report_definitions" }

type ReportForm struct {
	ID                 string     `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ReportDefinitionID string     `gorm:"column:report_definition_id"`
	FormName           string     `gorm:"column:form_name"`
	Version            int        `gorm:"column:version"`
	Status             string     `gorm:"column:status"`
	CreatedAt          time.Time  `gorm:"column:created_at"`
	UpdatedAt          time.Time  `gorm:"column:updated_at"`
	DeletedAt          *time.Time `gorm:"column:deleted_at"`
}

func (ReportForm) TableName() string { return "report_forms" }

type ReportFormField struct {
	ID           string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	ReportFormID string    `gorm:"column:report_form_id"`
	FieldName    string    `gorm:"column:field_name"`
	FieldLabel   string    `gorm:"column:field_label"`
	DataType     string    `gorm:"column:data_type"`
	DisplayOrder int       `gorm:"column:display_order"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at"`
}

func (ReportFormField) TableName() string { return "report_form_fields" }

type ReportRun struct {
	ID                 string          `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID     *string         `gorm:"column:organization_id"`
	ReportDefinitionID string          `gorm:"column:report_definition_id"`
	RequestedByType    string          `gorm:"column:requested_by_type"`
	RequestedByID      string          `gorm:"column:requested_by_id"`
	GeneratedAt        time.Time       `gorm:"column:generated_at"`
	FilterJSON         json.RawMessage `gorm:"column:filter_json;type:jsonb"`
	FileReference      *string         `gorm:"column:file_reference"`
	Status             string          `gorm:"column:status"`
	RowCount           int             `gorm:"column:row_count"`
	CreatedAt          time.Time       `gorm:"column:created_at"`

	ReportCode string `gorm:"->;column:report_code"`
	ReportName string `gorm:"->;column:report_name"`
	SourceType string `gorm:"->;column:source_type"`
}

func (ReportRun) TableName() string { return "report_runs" }

type OrganizationOverviewRow struct {
	OrganizationID     string    `gorm:"column:organization_id"`
	Code               string    `gorm:"column:code"`
	DisplayName        string    `gorm:"column:display_name"`
	LegalName          string    `gorm:"column:legal_name"`
	Country            string    `gorm:"column:country"`
	Status             string    `gorm:"column:status"`
	EmployeeCount      int       `gorm:"column:employee_count"`
	ActiveAccountCount int       `gorm:"column:active_account_count"`
	CreatedAt          time.Time `gorm:"column:created_at"`
}

type PlatformEmployeeReportRow struct {
	EmployeeID       string     `gorm:"column:employee_id"`
	OrganizationID   string     `gorm:"column:organization_id"`
	OrganizationCode string     `gorm:"column:organization_code"`
	OrganizationName string     `gorm:"column:organization_name"`
	EmployeeCode     string     `gorm:"column:employee_code"`
	EmployeeName     string     `gorm:"column:employee_name"`
	Email            string     `gorm:"column:email"`
	BranchName       string     `gorm:"column:branch_name"`
	DepartmentName   string     `gorm:"column:department_name"`
	PositionName     string     `gorm:"column:position_name"`
	EmploymentStatus string     `gorm:"column:employment_status"`
	DateOfJoining    *time.Time `gorm:"column:date_of_joining"`
}
