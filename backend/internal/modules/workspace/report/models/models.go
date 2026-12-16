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

// Projection rows for built-in organization reports

type EmployeeReportRow struct {
	EmployeeID       string     `gorm:"column:employee_id"`
	EmployeeCode     string     `gorm:"column:employee_code"`
	EmployeeName     string     `gorm:"column:employee_name"`
	Email            string     `gorm:"column:email"`
	Phone            string     `gorm:"column:phone"`
	BranchName       string     `gorm:"column:branch_name"`
	DepartmentName   string     `gorm:"column:department_name"`
	PositionName     string     `gorm:"column:position_name"`
	EmploymentStatus string     `gorm:"column:employment_status"`
	DateOfJoining    *time.Time `gorm:"column:date_of_joining"`
}

type AttendanceReportRow struct {
	RecordID          string     `gorm:"column:record_id"`
	EmployeeID        string     `gorm:"column:employee_id"`
	EmployeeCode      string     `gorm:"column:employee_code"`
	EmployeeName      string     `gorm:"column:employee_name"`
	BranchName        string     `gorm:"column:branch_name"`
	DepartmentName    string     `gorm:"column:department_name"`
	ShiftName         string     `gorm:"column:shift_name"`
	AttendanceDate    time.Time  `gorm:"column:attendance_date"`
	CheckIn           *time.Time `gorm:"column:check_in"`
	CheckOut          *time.Time `gorm:"column:check_out"`
	AttendanceStatus  string     `gorm:"column:attendance_status"`
	LateMinutes       int        `gorm:"column:late_minutes"`
	EarlyLeaveMinutes int        `gorm:"column:early_leave_minutes"`
	WorkedMinutes     int        `gorm:"column:worked_minutes"`
	Source            string     `gorm:"column:source"`
}

type OvertimeReportRow struct {
	RequestID        string    `gorm:"column:request_id"`
	EmployeeID       string    `gorm:"column:employee_id"`
	EmployeeCode     string    `gorm:"column:employee_code"`
	EmployeeName     string    `gorm:"column:employee_name"`
	BranchName       string    `gorm:"column:branch_name"`
	DepartmentName   string    `gorm:"column:department_name"`
	CategoryCode     string    `gorm:"column:category_code"`
	CategoryName     string    `gorm:"column:category_name"`
	WorkDate         time.Time `gorm:"column:work_date"`
	StartTime        string    `gorm:"column:start_time"`
	EndTime          string    `gorm:"column:end_time"`
	RequestedMinutes int       `gorm:"column:requested_minutes"`
	ApprovedMinutes  int       `gorm:"column:approved_minutes"`
	Multiplier       float64   `gorm:"column:multiplier"`
	RequestStatus    string    `gorm:"column:request_status"`
	RevisionCount    int       `gorm:"column:revision_count"`
}

type LeaveReportRow struct {
	RequestID      string    `gorm:"column:request_id"`
	EmployeeID     string    `gorm:"column:employee_id"`
	EmployeeCode   string    `gorm:"column:employee_code"`
	EmployeeName   string    `gorm:"column:employee_name"`
	BranchName     string    `gorm:"column:branch_name"`
	DepartmentName string    `gorm:"column:department_name"`
	LeaveTypeCode  string    `gorm:"column:leave_type_code"`
	LeaveTypeName  string    `gorm:"column:leave_type_name"`
	StartDate      time.Time `gorm:"column:start_date"`
	EndDate        time.Time `gorm:"column:end_date"`
	IsHalfDay      bool      `gorm:"column:is_half_day"`
	RequestedDays  float64   `gorm:"column:requested_days"`
	RequestStatus  string    `gorm:"column:request_status"`
	Source         string    `gorm:"column:source"`
	RevisionCount  int       `gorm:"column:revision_count"`
}

type ShiftReportRow struct {
	AssignmentID   string     `gorm:"column:assignment_id"`
	ShiftID        string     `gorm:"column:shift_id"`
	ShiftName      string     `gorm:"column:shift_name"`
	StartTime      string     `gorm:"column:start_time"`
	EndTime        string     `gorm:"column:end_time"`
	BreakMinutes   int        `gorm:"column:break_minutes"`
	BranchName     string     `gorm:"column:branch_name"`
	EmployeeID     string     `gorm:"column:employee_id"`
	EmployeeCode   string     `gorm:"column:employee_code"`
	EmployeeName   string     `gorm:"column:employee_name"`
	EffectiveFrom  time.Time  `gorm:"column:effective_from"`
	EffectiveTo    *time.Time `gorm:"column:effective_to"`
	AssignmentStat string     `gorm:"column:assignment_status"`
}

type HolidayReportRow struct {
	HolidayID   string    `gorm:"column:holiday_id"`
	HolidayName string    `gorm:"column:holiday_name"`
	BranchName  string    `gorm:"column:branch_name"`
	StartDate   time.Time `gorm:"column:start_date"`
	EndDate     time.Time `gorm:"column:end_date"`
	HolidayType string    `gorm:"column:holiday_type"`
	IsPaid      bool      `gorm:"column:is_paid"`
}

type BranchReportRow struct {
	BranchID      string `gorm:"column:branch_id"`
	BranchCode    string `gorm:"column:branch_code"`
	BranchName    string `gorm:"column:branch_name"`
	Address       string `gorm:"column:address"`
	Status        string `gorm:"column:status"`
	EmployeeCount int    `gorm:"column:employee_count"`
}

type DepartmentReportRow struct {
	DepartmentID   string `gorm:"column:department_id"`
	DepartmentCode string `gorm:"column:department_code"`
	DepartmentName string `gorm:"column:department_name"`
	BranchName     string `gorm:"column:branch_name"`
	Status         string `gorm:"column:status"`
	EmployeeCount  int    `gorm:"column:employee_count"`
}

type ExitReportRow struct {
	ExitID         string    `gorm:"column:exit_id"`
	EmployeeID     string    `gorm:"column:employee_id"`
	EmployeeCode   string    `gorm:"column:employee_code"`
	EmployeeName   string    `gorm:"column:employee_name"`
	BranchName     string    `gorm:"column:branch_name"`
	DepartmentName string    `gorm:"column:department_name"`
	ExitType       string    `gorm:"column:exit_type"`
	EffectiveDate  time.Time `gorm:"column:effective_date"`
	DecisionStatus string    `gorm:"column:decision_status"`
	Reason         string    `gorm:"column:reason"`
}

type KPIReportRow struct {
	KPIID          string    `gorm:"column:kpi_id"`
	EmployeeID     string    `gorm:"column:employee_id"`
	EmployeeCode   string    `gorm:"column:employee_code"`
	EmployeeName   string    `gorm:"column:employee_name"`
	BranchName     string    `gorm:"column:branch_name"`
	DepartmentName string    `gorm:"column:department_name"`
	KPIName        string    `gorm:"column:kpi_name"`
	Score          float64   `gorm:"column:score"`
	EvaluationDate time.Time `gorm:"column:evaluation_date"`
	Notes          string    `gorm:"column:notes"`
}

type MobileAttendanceTotals struct {
	TotalDays         int `gorm:"column:total_days"`
	PresentDays       int `gorm:"column:present_days"`
	LateDays          int `gorm:"column:late_days"`
	AbsentDays        int `gorm:"column:absent_days"`
	WorkedMinutes     int `gorm:"column:worked_minutes"`
	LateMinutes       int `gorm:"column:late_minutes"`
	EarlyLeaveMinutes int `gorm:"column:early_leave_minutes"`
}

type MobileOvertimeTotals struct {
	TotalRequests   int `gorm:"column:total_requests"`
	ApprovedCount   int `gorm:"column:approved_count"`
	PendingCount    int `gorm:"column:pending_count"`
	RejectedCount   int `gorm:"column:rejected_count"`
	ApprovedMinutes int `gorm:"column:approved_minutes"`
}

type MobileLeaveSummaryItem struct {
	LeaveTypeCode string  `gorm:"column:leave_type_code"`
	LeaveTypeName string  `gorm:"column:leave_type_name"`
	AllocatedDays float64 `gorm:"column:allocated_days"`
	UsedDays      float64 `gorm:"column:used_days"`
	PendingDays   float64 `gorm:"column:pending_days"`
	RemainingDays float64 `gorm:"column:remaining_days"`
}
