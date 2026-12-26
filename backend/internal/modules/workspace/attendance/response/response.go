package response

import "time"

type AttendanceResponse struct {
	ID                string    `json:"id"`
	OrganizationID    string    `json:"organizationId"`
	EmployeeID        string    `json:"employeeId"`
	EmployeeCode      string    `json:"employeeCode"`
	EmployeeName      string    `json:"employeeName"`
	ShiftID           *string   `json:"shiftId,omitempty"`
	ShiftName         *string   `json:"shiftName,omitempty"`
	BranchName        *string   `json:"branchName,omitempty"`
	DepartmentName    *string   `json:"departmentName,omitempty"`
	AttendanceDate    string    `json:"attendanceDate"`
	CheckIn           *string   `json:"checkIn,omitempty"`
	CheckOut          *string   `json:"checkOut,omitempty"`
	AttendanceStatus  string    `json:"attendanceStatus"`
	ScheduledMinutes  int       `json:"scheduledMinutes"`
	LateMinutes       int       `json:"lateMinutes"`
	EarlyLeaveMinutes int       `json:"earlyLeaveMinutes"`
	WorkedMinutes     int       `json:"workedMinutes"`
	OvertimeMinutes   int       `json:"overtimeMinutes"`
	Source            string    `json:"source"`
	IsLocked          bool      `json:"isLocked"`
	Remarks           *string   `json:"remarks,omitempty"`
	LastCalculatedAt  time.Time `json:"lastCalculatedAt"`
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

type AttendanceListResponse struct {
	Items      []AttendanceResponse `json:"items"`
	Pagination PaginationMeta       `json:"pagination"`
}

type AttendancePunchResponse struct {
	ID              string    `json:"id"`
	OrganizationID  string    `json:"organizationId"`
	EmployeeID      string    `json:"employeeId"`
	EmployeeCode    string    `json:"employeeCode,omitempty"`
	EmployeeName    string    `json:"employeeName,omitempty"`
	AttendanceDayID *string   `json:"attendanceDayId,omitempty"`
	PunchType       string    `json:"punchType"`
	PunchTime       string    `json:"punchTime"`
	WorkDate        string    `json:"workDate"`
	Source          string    `json:"source"`
	DeviceID        *string   `json:"deviceId,omitempty"`
	Latitude        *float64  `json:"latitude,omitempty"`
	Longitude       *float64  `json:"longitude,omitempty"`
	LocationName    *string   `json:"locationName,omitempty"`
	IsOffline       bool      `json:"isOffline"`
	Notes           *string   `json:"notes,omitempty"`
	CreatedAt       time.Time `json:"createdAt"`
}

type AttendancePunchListResponse struct {
	Items      []AttendancePunchResponse `json:"items"`
	Pagination PaginationMeta            `json:"pagination"`
}

type AttendanceSummaryResponse struct {
	From               string `json:"from"`
	To                 string `json:"to"`
	TotalDays          int    `json:"totalDays"`
	PresentDays        int    `json:"presentDays"`
	LateDays           int    `json:"lateDays"`
	AbsentDays         int    `json:"absentDays"`
	HalfDays           int    `json:"halfDays"`
	OnLeaveDays        int    `json:"onLeaveDays"`
	HolidayDays        int    `json:"holidayDays"`
	TotalWorkedMinutes int    `json:"totalWorkedMinutes"`
	TotalLateMinutes   int    `json:"totalLateMinutes"`
}

type CorrectionResponse struct {
	ID                  string    `json:"id"`
	OrganizationID      string    `json:"organizationId"`
	AttendanceID        *string   `json:"attendanceId,omitempty"`
	ApprovalRequestID   *string   `json:"approvalRequestId,omitempty"`
	WorkflowID          *string   `json:"workflowId,omitempty"`
	CurrentStepOrder    int       `json:"currentStepOrder"`
	TotalSteps          int       `json:"totalSteps"`
	EmployeeID          string    `json:"employeeId"`
	EmployeeCode        string    `json:"employeeCode"`
	EmployeeName        string    `json:"employeeName"`
	AttendanceDate      string    `json:"attendanceDate"`
	OriginalCheckIn     *string   `json:"originalCheckIn,omitempty"`
	OriginalCheckOut    *string   `json:"originalCheckOut,omitempty"`
	RequestedCheckIn    *string   `json:"requestedCheckIn,omitempty"`
	RequestedCheckOut   *string   `json:"requestedCheckOut,omitempty"`
	RequestedStatus     *string   `json:"requestedStatus,omitempty"`
	Reason              string    `json:"reason"`
	RequestStatus       string    `json:"requestStatus"`
	ReviewedByAccountID *string   `json:"reviewedByAccountId,omitempty"`
	ReviewerName        *string   `json:"reviewerName,omitempty"`
	ReviewedAt          *string   `json:"reviewedAt,omitempty"`
	RejectionReason     *string   `json:"rejectionReason,omitempty"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

type CorrectionListResponse struct {
	Items      []CorrectionResponse `json:"items"`
	Pagination PaginationMeta       `json:"pagination"`
}

type AttendanceLockResponse struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organizationId"`
	BranchID       *string   `json:"branchId,omitempty"`
	BranchName     *string   `json:"branchName,omitempty"`
	FromDate       string    `json:"fromDate"`
	ToDate         string    `json:"toDate"`
	Reason         *string   `json:"reason,omitempty"`
	Status         string    `json:"status"`
	LockedBy       *string   `json:"lockedBy,omitempty"`
	LockedByName   *string   `json:"lockedByName,omitempty"`
	LockedAt       string    `json:"lockedAt"`
	ReleasedBy     *string   `json:"releasedBy,omitempty"`
	ReleasedByName *string   `json:"releasedByName,omitempty"`
	ReleasedAt     *string   `json:"releasedAt,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

type AttendanceLockListResponse struct {
	Items      []AttendanceLockResponse `json:"items"`
	Pagination PaginationMeta           `json:"pagination"`
}

type RecalculateAttendanceResponse struct {
	FromDate         string `json:"fromDate"`
	ToDate           string `json:"toDate"`
	RecalculatedDays int    `json:"recalculatedDays"`
	SkippedLocked    int    `json:"skippedLocked"`
}

type PaginationMeta struct {
	Total       int64 `json:"total"`
	Page        int   `json:"page"`
	PageSize    int   `json:"pageSize"`
	TotalPages  int   `json:"totalPages"`
	HasNextPage bool  `json:"hasNextPage"`
	HasPrevPage bool  `json:"hasPrevPage"`
}
