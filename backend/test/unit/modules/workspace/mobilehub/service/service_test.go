package service_test

import (
	"context"
	"testing"
	"time"

	"hrgo/backend/internal/modules/workspace/mobilehub/models"
	"hrgo/backend/internal/modules/workspace/mobilehub/request"
	"hrgo/backend/internal/modules/workspace/mobilehub/service"
)

type fakeMobileHubRepo struct {
	hasPendingResign bool
	exits            []models.EmployeeExitRecord
}

func (f *fakeMobileHubRepo) GetEmployeeSummary(_ context.Context, _, _ string) (*models.MobileEmployeeSummary, error) {
	return &models.MobileEmployeeSummary{EmployeeID: "emp-1", EmployeeCode: "E-001", EmployeeName: "Su Su", EmploymentStatus: "ACTIVE"}, nil
}
func (f *fakeMobileHubRepo) GetTodayAttendance(_ context.Context, _, _, _ string) (*models.MobileTodayAttendance, error) {
	now := time.Now().UTC()
	return &models.MobileTodayAttendance{AttendanceDate: now, CheckIn: &now, AttendanceStatus: "PRESENT", WorkedMinutes: 120}, nil
}
func (f *fakeMobileHubRepo) GetAssignedShift(_ context.Context, _, _, _ string) (*models.MobileShiftSummary, error) {
	return &models.MobileShiftSummary{ShiftID: "sh-1", ShiftName: "Day Shift", StartTime: "09:00", EndTime: "18:00", BreakMinutes: 60}, nil
}
func (f *fakeMobileHubRepo) GetPendingCounts(_ context.Context, _, _ string) (models.PendingCounts, error) {
	return models.PendingCounts{PendingLeave: 1, PendingOvertime: 2, PendingCorrections: 1}, nil
}
func (f *fakeMobileHubRepo) GetLeaveBalances(_ context.Context, _, _ string, _ int) ([]models.MobileLeaveBalanceItem, error) {
	return []models.MobileLeaveBalanceItem{{LeaveTypeCode: "ANNUAL", LeaveTypeName: "Annual Leave", RemainingDays: 9}}, nil
}
func (f *fakeMobileHubRepo) GetUpcomingHolidays(_ context.Context, _ string, _ *string, _ string, _ int) ([]models.MobileHolidayItem, error) {
	return nil, nil
}
func (f *fakeMobileHubRepo) ListUnifiedRequests(_ context.Context, _, _ string, _ request.ListMobileUnifiedRequestsQuery) ([]models.UnifiedRequestRow, int64, error) {
	return nil, 0, nil
}
func (f *fakeMobileHubRepo) ListOwnExits(_ context.Context, _, _ string, _ request.ListMobileExitsQuery) ([]models.EmployeeExitRecord, int64, error) {
	return f.exits, int64(len(f.exits)), nil
}
func (f *fakeMobileHubRepo) HasPendingResignation(_ context.Context, _, _ string) (bool, error) {
	return f.hasPendingResign, nil
}
func (f *fakeMobileHubRepo) CreateExitRecord(_ context.Context, rec *models.EmployeeExitRecord) error {
	rec.ID = "exit-1"
	f.exits = append(f.exits, *rec)
	f.hasPendingResign = true
	return nil
}

func TestMobileDashboardAndResignationGuard(t *testing.T) {
	repo := &fakeMobileHubRepo{}
	svc := service.New(repo)

	dash, err := svc.GetDashboard(context.Background(), "org-1", "emp-1")
	if err != nil {
		t.Fatalf("unexpected dashboard error: %+v", err)
	}
	if dash.PendingRequests.Total != 4 || dash.AssignedShift == nil || dash.Profile == nil {
		t.Fatalf("unexpected dashboard output: %+v", dash)
	}

	resign, err := svc.SubmitResignation(context.Background(), "org-1", "emp-1", "acc-1", request.SubmitResignationRequest{
		EffectiveDate: "2026-12-31",
		Reason:        "Relocating",
	})
	if err != nil {
		t.Fatalf("unexpected resignation error: %+v", err)
	}
	if resign.ExitType != "RESIGNATION" || resign.DecisionStatus != "REQUESTED" {
		t.Fatalf("unexpected resignation record: %+v", resign)
	}

	// Duplicate resignation should fail with 409 Conflict
	_, dupErr := svc.SubmitResignation(context.Background(), "org-1", "emp-1", "acc-1", request.SubmitResignationRequest{
		EffectiveDate: "2027-01-15",
		Reason:        "Second request",
	})
	if dupErr == nil || dupErr.Status != 409 {
		t.Fatalf("expected 409 for duplicate resignation, got %+v", dupErr)
	}
}
