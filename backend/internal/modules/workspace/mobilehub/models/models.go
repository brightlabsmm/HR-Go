package models

import "time"

type MobileEmployeeSummary struct {
	EmployeeID       string  `gorm:"column:employee_id"`
	EmployeeCode     string  `gorm:"column:employee_code"`
	EmployeeName     string  `gorm:"column:employee_name"`
	BranchID         *string `gorm:"column:branch_id"`
	BranchName       string  `gorm:"column:branch_name"`
	DepartmentName   string  `gorm:"column:department_name"`
	PositionName     string  `gorm:"column:position_name"`
	EmploymentStatus string  `gorm:"column:employment_status"`
}

type MobileTodayAttendance struct {
	AttendanceDate   time.Time  `gorm:"column:attendance_date"`
	CheckIn          *time.Time `gorm:"column:check_in"`
	CheckOut         *time.Time `gorm:"column:check_out"`
	AttendanceStatus string     `gorm:"column:attendance_status"`
	WorkedMinutes    int        `gorm:"column:worked_minutes"`
	LateMinutes      int        `gorm:"column:late_minutes"`
}

type MobileShiftSummary struct {
	ShiftID      string `gorm:"column:shift_id"`
	ShiftName    string `gorm:"column:shift_name"`
	StartTime    string `gorm:"column:start_time"`
	EndTime      string `gorm:"column:end_time"`
	BreakMinutes int    `gorm:"column:break_minutes"`
}

type MobileLeaveBalanceItem struct {
	LeaveTypeID   string  `gorm:"column:leave_type_id"`
	LeaveTypeCode string  `gorm:"column:leave_type_code"`
	LeaveTypeName string  `gorm:"column:leave_type_name"`
	AllocatedDays float64 `gorm:"column:allocated_days"`
	UsedDays      float64 `gorm:"column:used_days"`
	PendingDays   float64 `gorm:"column:pending_days"`
	RemainingDays float64 `gorm:"column:remaining_days"`
}

type MobileHolidayItem struct {
	ID          string    `gorm:"column:id"`
	HolidayName string    `gorm:"column:holiday_name"`
	StartDate   time.Time `gorm:"column:start_date"`
	EndDate     time.Time `gorm:"column:end_date"`
	HolidayType string    `gorm:"column:holiday_type"`
	IsPaid      bool      `gorm:"column:is_paid"`
}

type PendingCounts struct {
	PendingLeave       int64
	PendingOvertime    int64
	PendingCorrections int64
}

type UnifiedRequestRow struct {
	ID            string    `gorm:"column:id"`
	ModuleType    string    `gorm:"column:module_type"`
	Title         string    `gorm:"column:title"`
	StartDate     time.Time `gorm:"column:start_date"`
	EndDate       time.Time `gorm:"column:end_date"`
	Status        string    `gorm:"column:status"`
	Summary       string    `gorm:"column:summary"`
	Reason        string    `gorm:"column:reason"`
	DecisionNotes *string   `gorm:"column:decision_notes"`
	RevisionCount int       `gorm:"column:revision_count"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

type EmployeeExitRecord struct {
	ID                  string    `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
	OrganizationID      string    `gorm:"column:organization_id"`
	EmployeeID          string    `gorm:"column:employee_id"`
	RecordedByAccountID *string   `gorm:"column:recorded_by_account_id"`
	ExitType            string    `gorm:"column:exit_type"`
	EffectiveDate       time.Time `gorm:"column:effective_date;type:date"`
	Reason              *string   `gorm:"column:reason"`
	DecisionStatus      string    `gorm:"column:decision_status"`
	RecordedAt          time.Time `gorm:"column:recorded_at"`
	CreatedAt           time.Time `gorm:"column:created_at"`
	UpdatedAt           time.Time `gorm:"column:updated_at"`
}

func (EmployeeExitRecord) TableName() string { return "employee_exit_records" }
