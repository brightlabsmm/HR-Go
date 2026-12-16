package mapper

import (
	"fmt"
	"time"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/response"
)

func formatTimePtr(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.UTC().Format(time.RFC3339)
	return &s
}

func ToAttendanceResponse(d models.AttendanceDay) response.AttendanceResponse {
	return response.AttendanceResponse{
		ID:                d.ID,
		OrganizationID:    d.OrganizationID,
		EmployeeID:        d.EmployeeID,
		EmployeeCode:      d.EmployeeCode,
		EmployeeName:      d.EmployeeName,
		BranchName:        d.BranchName,
		DepartmentName:    d.DepartmentName,
		ShiftID:           d.ShiftID,
		ShiftName:         d.ShiftName,
		AttendanceDate:    d.WorkDate.Format("2006-01-02"),
		CheckIn:           formatTimePtr(d.CheckIn),
		CheckOut:          formatTimePtr(d.CheckOut),
		AttendanceStatus:  d.Status,
		ScheduledMinutes:  d.ScheduledMinutes,
		LateMinutes:       d.LateMinutes,
		EarlyLeaveMinutes: d.EarlyLeaveMinutes,
		WorkedMinutes:     d.WorkedMinutes,
		OvertimeMinutes:   d.OvertimeMinutes,
		Source:            d.Source,
		IsLocked:          d.IsLocked,
		Remarks:           d.Remarks,
		LastCalculatedAt:  d.LastCalculatedAt,
		CreatedAt:         d.CreatedAt,
		UpdatedAt:         d.UpdatedAt,
	}
}

func ToPunchResponse(p models.AttendancePunch) response.AttendancePunchResponse {
	return response.AttendancePunchResponse{
		ID:              p.ID,
		OrganizationID:  p.OrganizationID,
		EmployeeID:      p.EmployeeID,
		EmployeeCode:    p.EmployeeCode,
		EmployeeName:    p.EmployeeName,
		AttendanceDayID: p.AttendanceDayID,
		PunchType:       p.PunchType,
		PunchTime:       p.PunchTime.UTC().Format(time.RFC3339),
		WorkDate:        p.WorkDate.Format("2006-01-02"),
		Source:          p.Source,
		DeviceID:        p.DeviceID,
		Latitude:        p.Latitude,
		Longitude:       p.Longitude,
		LocationName:    p.LocationName,
		IsOffline:       p.IsOffline,
		Notes:           p.Notes,
		CreatedAt:       p.CreatedAt,
	}
}

func ToCorrectionResponse(c models.AttendanceCorrection) response.CorrectionResponse {
	currentStep := c.CurrentStepOrder
	if currentStep <= 0 {
		currentStep = 1
	}
	totalSteps := c.TotalSteps
	if totalSteps <= 0 {
		totalSteps = 1
	}
	return response.CorrectionResponse{
		ID:                  c.ID,
		OrganizationID:      c.OrganizationID,
		AttendanceID:        c.AttendanceDayID,
		ApprovalRequestID:   c.ApprovalRequestID,
		WorkflowID:          c.WorkflowID,
		CurrentStepOrder:    currentStep,
		TotalSteps:          totalSteps,
		EmployeeID:          c.EmployeeID,
		EmployeeCode:        c.EmployeeCode,
		EmployeeName:        c.EmployeeName,
		AttendanceDate:      c.WorkDate.Format("2006-01-02"),
		OriginalCheckIn:     formatTimePtr(c.OriginalCheckIn),
		OriginalCheckOut:    formatTimePtr(c.OriginalCheckOut),
		RequestedCheckIn:    formatTimePtr(c.RequestedCheckIn),
		RequestedCheckOut:   formatTimePtr(c.RequestedCheckOut),
		RequestedStatus:     c.RequestedStatus,
		Reason:              c.Reason,
		RequestStatus:       c.Status,
		ReviewedByAccountID: c.ReviewedByAccountID,
		ReviewerName:        c.ReviewerName,
		ReviewedAt:          formatTimePtr(c.ReviewedAt),
		RejectionReason:     c.ReviewNotes,
		CreatedAt:           c.CreatedAt,
		UpdatedAt:           c.UpdatedAt,
	}
}

func ToLockResponse(l models.AttendanceLock) response.AttendanceLockResponse {
	return response.AttendanceLockResponse{
		ID:             l.ID,
		OrganizationID: l.OrganizationID,
		BranchID:       l.BranchID,
		BranchName:     l.BranchName,
		FromDate:       l.FromDate.Format("2006-01-02"),
		ToDate:         l.ToDate.Format("2006-01-02"),
		Reason:         l.Reason,
		Status:         l.Status,
		LockedBy:       l.LockedBy,
		LockedByName:   l.LockedByName,
		LockedAt:       l.LockedAt.UTC().Format(time.RFC3339),
		ReleasedBy:     l.ReleasedBy,
		ReleasedByName: l.ReleasedByName,
		ReleasedAt:     formatTimePtr(l.ReleasedAt),
		CreatedAt:      l.CreatedAt,
		UpdatedAt:      l.UpdatedAt,
	}
}

func ParseDateTime(raw *string, loc *time.Location) (*time.Time, error) {
	if raw == nil || *raw == "" {
		return nil, nil
	}
	if t, err := time.Parse(time.RFC3339, *raw); err == nil {
		return &t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", *raw, loc); err == nil {
		return &t, nil
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04:05", *raw, loc); err == nil {
		return &t, nil
	}
	return nil, fmt.Errorf("invalid datetime format %q (expected ISO 8601)", *raw)
}

func ParseDate(raw string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date format %q (expected YYYY-MM-DD)", raw)
	}
	return t, nil
}
