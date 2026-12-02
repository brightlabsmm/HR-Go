package response

import "time"

type DashboardProfile struct {
	EmployeeID       string `json:"employeeId"`
	EmployeeCode     string `json:"employeeCode"`
	EmployeeName     string `json:"employeeName"`
	BranchName       string `json:"branchName,omitempty"`
	DepartmentName   string `json:"departmentName,omitempty"`
	PositionName     string `json:"positionName,omitempty"`
	EmploymentStatus string `json:"employmentStatus"`
}

type DashboardTodayAttendance struct {
	AttendanceDate string  `json:"attendanceDate"`
	Status         string  `json:"status"`
	CheckIn        *string `json:"checkIn,omitempty"`
	CheckOut       *string `json:"checkOut,omitempty"`
	WorkedMinutes  int     `json:"workedMinutes"`
	LateMinutes    int     `json:"lateMinutes"`
}

type DashboardShift struct {
	ShiftID      string `json:"shiftId"`
	ShiftName    string `json:"shiftName"`
	StartTime    string `json:"startTime"`
	EndTime      string `json:"endTime"`
	BreakMinutes int    `json:"breakMinutes"`
}

type DashboardPendingRequests struct {
	Leave       int64 `json:"leave"`
	Overtime    int64 `json:"overtime"`
	Corrections int64 `json:"corrections"`
	Total       int64 `json:"total"`
}

type DashboardLeaveBalance struct {
	LeaveTypeID   string  `json:"leaveTypeId"`
	LeaveTypeCode string  `json:"leaveTypeCode"`
	LeaveTypeName string  `json:"leaveTypeName"`
	AllocatedDays float64 `json:"allocatedDays"`
	UsedDays      float64 `json:"usedDays"`
	PendingDays   float64 `json:"pendingDays"`
	RemainingDays float64 `json:"remainingDays"`
}

type DashboardHoliday struct {
	ID          string `json:"id"`
	HolidayName string `json:"holidayName"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
	HolidayType string `json:"holidayType"`
	IsPaid      bool   `json:"isPaid"`
}

type MobileDashboardResponse struct {
	Profile          *DashboardProfile        `json:"profile,omitempty"`
	TodayAttendance  DashboardTodayAttendance `json:"todayAttendance"`
	AssignedShift    *DashboardShift          `json:"assignedShift,omitempty"`
	PendingRequests  DashboardPendingRequests `json:"pendingRequests"`
	LeaveBalances    []DashboardLeaveBalance  `json:"leaveBalances"`
	UpcomingHolidays []DashboardHoliday       `json:"upcomingHolidays"`
	GeneratedAt      time.Time                `json:"generatedAt"`
}

type UnifiedRequestResponse struct {
	ID            string    `json:"id"`
	ModuleType    string    `json:"moduleType"`
	Title         string    `json:"title"`
	StartDate     string    `json:"startDate"`
	EndDate       string    `json:"endDate"`
	Status        string    `json:"status"`
	Summary       string    `json:"summary"`
	Reason        string    `json:"reason"`
	DecisionNotes *string   `json:"decisionNotes,omitempty"`
	RevisionCount int       `json:"revisionCount"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

type MobileExitRecordResponse struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organizationId"`
	EmployeeID     string    `json:"employeeId"`
	ExitType       string    `json:"exitType"`
	EffectiveDate  string    `json:"effectiveDate"`
	Reason         *string   `json:"reason,omitempty"`
	DecisionStatus string    `json:"decisionStatus"`
	RecordedAt     time.Time `json:"recordedAt"`
	CreatedAt      time.Time `json:"createdAt"`
}
