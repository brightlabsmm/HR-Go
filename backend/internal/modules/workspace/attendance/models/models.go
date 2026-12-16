package models

import "time"

type AttendanceDay struct {
	ID                string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrganizationID    string     `gorm:"column:organization_id;type:uuid;not null"`
	EmployeeID        string     `gorm:"column:employee_id;type:uuid;not null"`
	ShiftID           *string    `gorm:"column:shift_id;type:uuid"`
	WorkDate          time.Time  `gorm:"column:work_date;type:date;not null"`
	CheckIn           *time.Time `gorm:"column:check_in;type:timestamptz"`
	CheckOut          *time.Time `gorm:"column:check_out;type:timestamptz"`
	Status            string     `gorm:"column:status;type:varchar(30);not null;default:'PRESENT'"`
	ScheduledMinutes  int        `gorm:"column:scheduled_minutes;default:0"`
	WorkedMinutes     int        `gorm:"column:worked_minutes;default:0"`
	LateMinutes       int        `gorm:"column:late_minutes;default:0"`
	EarlyLeaveMinutes int        `gorm:"column:early_leave_minutes;default:0"`
	OvertimeMinutes   int        `gorm:"column:overtime_minutes;default:0"`
	Source            string     `gorm:"column:source;type:varchar(30);not null;default:'WEB'"`
	IsLocked          bool       `gorm:"column:is_locked;not null;default:false"`
	Remarks           *string    `gorm:"column:remarks;type:text"`
	LastCalculatedAt  time.Time  `gorm:"column:last_calculated_at;type:timestamptz;not null"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at"`

	// Read-only joined fields
	EmployeeCode   string  `gorm:"->;column:employee_code"`
	EmployeeName   string  `gorm:"->;column:employee_name"`
	BranchName     *string `gorm:"->;column:branch_name"`
	DepartmentName *string `gorm:"->;column:department_name"`
	ShiftName      *string `gorm:"->;column:shift_name"`
}

func (AttendanceDay) TableName() string {
	return "attendance_days"
}

type AttendancePunch struct {
	ID              string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrganizationID  string    `gorm:"column:organization_id;type:uuid;not null"`
	EmployeeID      string    `gorm:"column:employee_id;type:uuid;not null"`
	AttendanceDayID *string   `gorm:"column:attendance_day_id;type:uuid"`
	PunchType       string    `gorm:"column:punch_type;type:varchar(20);not null"`
	PunchTime       time.Time `gorm:"column:punch_time;type:timestamptz;not null"`
	WorkDate        time.Time `gorm:"column:work_date;type:date;not null"`
	Source          string    `gorm:"column:source;type:varchar(30);not null;default:'WEB'"`
	DeviceID        *string   `gorm:"column:device_id;type:uuid"`
	Latitude        *float64  `gorm:"column:latitude"`
	Longitude       *float64  `gorm:"column:longitude"`
	LocationName    *string   `gorm:"column:location_name;type:varchar(255)"`
	IsOffline       bool      `gorm:"column:is_offline;not null;default:false"`
	Notes           *string   `gorm:"column:notes;type:text"`
	CreatedBy       *string   `gorm:"column:created_by;type:uuid"`
	CreatedAt       time.Time `gorm:"column:created_at"`

	// Read-only joined fields
	EmployeeCode string `gorm:"->;column:employee_code"`
	EmployeeName string `gorm:"->;column:employee_name"`
}

func (AttendancePunch) TableName() string {
	return "attendance_punches"
}

type ApprovalRequest struct {
	ID                string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrganizationID    string     `gorm:"column:organization_id;type:uuid;not null"`
	WorkflowID        *string    `gorm:"column:workflow_id;type:uuid"`
	ModuleType        string     `gorm:"column:module_type;type:varchar(50);not null"`
	EntityID          string     `gorm:"column:entity_id;type:uuid;not null"`
	RequesterID       *string    `gorm:"column:requester_id;type:uuid"`
	Status            string     `gorm:"column:status;type:varchar(20);not null;default:'PENDING'"`
	CurrentStepOrder  int        `gorm:"column:current_step_order;not null;default:1"`
	TotalSteps        int        `gorm:"column:total_steps;not null;default:1"`
	CurrentApproverID *string    `gorm:"column:current_approver_id;type:uuid"`
	DecidedBy         *string    `gorm:"column:decided_by;type:uuid"`
	DecidedAt         *time.Time `gorm:"column:decided_at;type:timestamptz"`
	DecisionNotes     *string    `gorm:"column:decision_notes;type:text"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at"`
}

func (ApprovalRequest) TableName() string {
	return "approval_requests"
}

type AttendanceCorrection struct {
	ID                  string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrganizationID      string     `gorm:"column:organization_id;type:uuid;not null"`
	AttendanceDayID     *string    `gorm:"column:attendance_day_id;type:uuid"`
	ApprovalRequestID   *string    `gorm:"column:approval_request_id;type:uuid"`
	EmployeeID          string     `gorm:"column:employee_id;type:uuid;not null"`
	WorkDate            time.Time  `gorm:"column:work_date;type:date;not null"`
	OriginalCheckIn     *time.Time `gorm:"column:original_check_in;type:timestamptz"`
	OriginalCheckOut    *time.Time `gorm:"column:original_check_out;type:timestamptz"`
	RequestedCheckIn    *time.Time `gorm:"column:requested_check_in;type:timestamptz"`
	RequestedCheckOut   *time.Time `gorm:"column:requested_check_out;type:timestamptz"`
	RequestedStatus     *string    `gorm:"column:requested_status;type:varchar(30)"`
	Reason              string     `gorm:"column:reason;type:text;not null"`
	Status              string     `gorm:"column:status;type:varchar(20);not null;default:'PENDING'"`
	ReviewedByAccountID *string    `gorm:"column:reviewed_by_account_id;type:uuid"`
	ReviewedAt          *time.Time `gorm:"column:reviewed_at;type:timestamptz"`
	ReviewNotes         *string    `gorm:"column:review_notes;type:text"`
	CreatedAt           time.Time  `gorm:"column:created_at"`
	UpdatedAt           time.Time  `gorm:"column:updated_at"`

	// Read-only joined fields
	EmployeeCode     string  `gorm:"->;column:employee_code"`
	EmployeeName     string  `gorm:"->;column:employee_name"`
	ReviewerName     *string `gorm:"->;column:reviewer_name"`
	WorkflowID       *string `gorm:"->;column:workflow_id"`
	CurrentStepOrder int     `gorm:"->;column:current_step_order"`
	TotalSteps       int     `gorm:"->;column:total_steps"`
}

func (AttendanceCorrection) TableName() string {
	return "attendance_corrections"
}

type AttendanceLock struct {
	ID             string     `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	OrganizationID string     `gorm:"column:organization_id;type:uuid;not null"`
	BranchID       *string    `gorm:"column:branch_id;type:uuid"`
	FromDate       time.Time  `gorm:"column:from_date;type:date;not null"`
	ToDate         time.Time  `gorm:"column:to_date;type:date;not null"`
	Reason         *string    `gorm:"column:reason;type:text"`
	Status         string     `gorm:"column:status;type:varchar(20);not null;default:'LOCKED'"`
	LockedBy       *string    `gorm:"column:locked_by;type:uuid"`
	LockedAt       time.Time  `gorm:"column:locked_at;type:timestamptz;not null"`
	ReleasedBy     *string    `gorm:"column:released_by;type:uuid"`
	ReleasedAt     *time.Time `gorm:"column:released_at;type:timestamptz"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`

	// Read-only joined fields
	BranchName     *string `gorm:"->;column:branch_name"`
	LockedByName   *string `gorm:"->;column:locked_by_name"`
	ReleasedByName *string `gorm:"->;column:released_by_name"`
}

func (AttendanceLock) TableName() string {
	return "attendance_locks"
}
