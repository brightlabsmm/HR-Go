package service

import (
	"context"
	"strings"
	"time"

	"hrgo/backend/internal/modules/workspace/mobilehub/models"
	"hrgo/backend/internal/modules/workspace/mobilehub/repository"
	"hrgo/backend/internal/modules/workspace/mobilehub/request"
	"hrgo/backend/internal/modules/workspace/mobilehub/response"
	apperrors "hrgo/backend/internal/shared/errors"
)

type Service interface {
	GetDashboard(ctx context.Context, orgID, employeeID string) (*response.MobileDashboardResponse, *apperrors.Error)
	ListUnifiedRequests(ctx context.Context, orgID, employeeID string, q request.ListMobileUnifiedRequestsQuery) ([]response.UnifiedRequestResponse, int64, *apperrors.Error)
	ListOwnExits(ctx context.Context, orgID, employeeID string, q request.ListMobileExitsQuery) ([]response.MobileExitRecordResponse, int64, *apperrors.Error)
	SubmitResignation(ctx context.Context, orgID, employeeID, actorAccountID string, req request.SubmitResignationRequest) (*response.MobileExitRecordResponse, *apperrors.Error)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) GetDashboard(ctx context.Context, orgID, employeeID string) (*response.MobileDashboardResponse, *apperrors.Error) {
	now := time.Now().UTC()
	today := now.Format("2006-01-02")

	emp, err := s.repo.GetEmployeeSummary(ctx, orgID, employeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}

	att, err := s.repo.GetTodayAttendance(ctx, orgID, employeeID, today)
	if err != nil {
		return nil, apperrors.Internal()
	}

	shift, err := s.repo.GetAssignedShift(ctx, orgID, employeeID, today)
	if err != nil {
		return nil, apperrors.Internal()
	}

	counts, err := s.repo.GetPendingCounts(ctx, orgID, employeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}

	balances, err := s.repo.GetLeaveBalances(ctx, orgID, employeeID, now.Year())
	if err != nil {
		return nil, apperrors.Internal()
	}

	var branchID *string
	var profResp *response.DashboardProfile
	if emp != nil {
		branchID = emp.BranchID
		profResp = &response.DashboardProfile{
			EmployeeID:       emp.EmployeeID,
			EmployeeCode:     emp.EmployeeCode,
			EmployeeName:     emp.EmployeeName,
			BranchName:       emp.BranchName,
			DepartmentName:   emp.DepartmentName,
			PositionName:     emp.PositionName,
			EmploymentStatus: emp.EmploymentStatus,
		}
	}

	holidays, err := s.repo.GetUpcomingHolidays(ctx, orgID, branchID, today, 5)
	if err != nil {
		return nil, apperrors.Internal()
	}

	todayResp := response.DashboardTodayAttendance{
		AttendanceDate: today,
		Status:         "NOT_CHECKED_IN",
	}
	if att != nil {
		todayResp.Status = att.AttendanceStatus
		todayResp.WorkedMinutes = att.WorkedMinutes
		todayResp.LateMinutes = att.LateMinutes
		if att.CheckIn != nil {
			s := att.CheckIn.Format(time.RFC3339)
			todayResp.CheckIn = &s
		}
		if att.CheckOut != nil {
			s := att.CheckOut.Format(time.RFC3339)
			todayResp.CheckOut = &s
		}
	}

	var shiftResp *response.DashboardShift
	if shift != nil {
		shiftResp = &response.DashboardShift{
			ShiftID:      shift.ShiftID,
			ShiftName:    shift.ShiftName,
			StartTime:    shift.StartTime,
			EndTime:      shift.EndTime,
			BreakMinutes: shift.BreakMinutes,
		}
	}

	balOut := make([]response.DashboardLeaveBalance, 0, len(balances))
	for _, b := range balances {
		balOut = append(balOut, response.DashboardLeaveBalance{
			LeaveTypeID:   b.LeaveTypeID,
			LeaveTypeCode: b.LeaveTypeCode,
			LeaveTypeName: b.LeaveTypeName,
			AllocatedDays: b.AllocatedDays,
			UsedDays:      b.UsedDays,
			PendingDays:   b.PendingDays,
			RemainingDays: b.RemainingDays,
		})
	}

	holOut := make([]response.DashboardHoliday, 0, len(holidays))
	for _, h := range holidays {
		holOut = append(holOut, response.DashboardHoliday{
			ID:          h.ID,
			HolidayName: h.HolidayName,
			StartDate:   h.StartDate.Format("2006-01-02"),
			EndDate:     h.EndDate.Format("2006-01-02"),
			HolidayType: h.HolidayType,
			IsPaid:      h.IsPaid,
		})
	}

	return &response.MobileDashboardResponse{
		Profile:         profResp,
		TodayAttendance: todayResp,
		AssignedShift:   shiftResp,
		PendingRequests: response.DashboardPendingRequests{
			Leave:       counts.PendingLeave,
			Overtime:    counts.PendingOvertime,
			Corrections: counts.PendingCorrections,
			Total:       counts.PendingLeave + counts.PendingOvertime + counts.PendingCorrections,
		},
		LeaveBalances:    balOut,
		UpcomingHolidays: holOut,
		GeneratedAt:      now,
	}, nil
}

func (s *svc) ListUnifiedRequests(ctx context.Context, orgID, employeeID string, q request.ListMobileUnifiedRequestsQuery) ([]response.UnifiedRequestResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListUnifiedRequests(ctx, orgID, employeeID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.UnifiedRequestResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, response.UnifiedRequestResponse{
			ID:            r.ID,
			ModuleType:    r.ModuleType,
			Title:         r.Title,
			StartDate:     r.StartDate.Format("2006-01-02"),
			EndDate:       r.EndDate.Format("2006-01-02"),
			Status:        r.Status,
			Summary:       r.Summary,
			Reason:        r.Reason,
			DecisionNotes: r.DecisionNotes,
			RevisionCount: r.RevisionCount,
			CreatedAt:     r.CreatedAt,
			UpdatedAt:     r.UpdatedAt,
		})
	}
	return out, total, nil
}

func (s *svc) ListOwnExits(ctx context.Context, orgID, employeeID string, q request.ListMobileExitsQuery) ([]response.MobileExitRecordResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.ListOwnExits(ctx, orgID, employeeID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.MobileExitRecordResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toExitResp(r))
	}
	return out, total, nil
}

func (s *svc) SubmitResignation(ctx context.Context, orgID, employeeID, actorAccountID string, req request.SubmitResignationRequest) (*response.MobileExitRecordResponse, *apperrors.Error) {
	effDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.EffectiveDate))
	if err != nil {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "effectiveDate", Message: "effectiveDate must be YYYY-MM-DD."}})
	}

	hasPending, err := s.repo.HasPendingResignation(ctx, orgID, employeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if hasPending {
		return nil, apperrors.Conflict("You already have a pending resignation request.")
	}

	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	reason := strings.TrimSpace(req.Reason)
	now := time.Now().UTC()
	rec := &models.EmployeeExitRecord{
		OrganizationID:      orgID,
		EmployeeID:          employeeID,
		RecordedByAccountID: actorPtr,
		ExitType:            "RESIGNATION",
		EffectiveDate:       effDate,
		Reason:              &reason,
		DecisionStatus:      "REQUESTED",
		RecordedAt:          now,
		CreatedAt:           now,
		UpdatedAt:           now,
	}
	if err := s.repo.CreateExitRecord(ctx, rec); err != nil {
		return nil, apperrors.Internal()
	}
	res := toExitResp(*rec)
	return &res, nil
}

func toExitResp(m models.EmployeeExitRecord) response.MobileExitRecordResponse {
	return response.MobileExitRecordResponse{
		ID:             m.ID,
		OrganizationID: m.OrganizationID,
		EmployeeID:     m.EmployeeID,
		ExitType:       m.ExitType,
		EffectiveDate:  m.EffectiveDate.Format("2006-01-02"),
		Reason:         m.Reason,
		DecisionStatus: m.DecisionStatus,
		RecordedAt:     m.RecordedAt,
		CreatedAt:      m.CreatedAt,
	}
}
