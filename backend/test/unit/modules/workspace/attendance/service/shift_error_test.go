package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	"hrgo/backend/internal/modules/workspace/attendance/service"
)

func TestAttendanceService_ShiftLookupFailureSavesNothing(t *testing.T) {
	ctx := context.Background()
	in := "2026-11-20T09:30:00Z"
	out := "2026-11-20T18:00:00Z"
	checkedIn := time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)

	repo := &mockAttendanceRepo{shiftErr: errors.New("db down")}
	if _, appErr := service.New(repo).CheckIn(ctx, "org-1", request.CheckInRequest{EmployeeID: "emp-1", CheckInTime: &in}); appErr == nil || len(repo.records) != 0 {
		t.Errorf("check-in: err=%v records=%+v", appErr, repo.records)
	}
	if _, appErr := service.New(repo).ManualEntry(ctx, "org-1", request.ManualAttendanceRequest{EmployeeID: "emp-1", AttendanceDate: "2026-11-20", CheckIn: &in}); appErr == nil || len(repo.records) != 0 {
		t.Errorf("manual entry: err=%v records=%+v", appErr, repo.records)
	}

	repo.records = []models.AttendanceRecord{{
		ID: "rec-1", EmployeeID: "emp-1", CheckIn: &checkedIn,
		AttendanceDate: time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC),
	}}
	if _, appErr := service.New(repo).CheckOut(ctx, "org-1", request.CheckOutRequest{EmployeeID: "emp-1", CheckOutTime: &out}); appErr == nil {
		t.Error("check-out: expected an error")
	}
}
