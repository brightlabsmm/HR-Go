package service_test

import (
	"context"
	"testing"
	"time"

	"hrgo/backend/internal/modules/workspace/leave/models"
	"hrgo/backend/internal/modules/workspace/leave/repository"
	"hrgo/backend/internal/modules/workspace/leave/request"
	"hrgo/backend/internal/modules/workspace/leave/service"
)

type fakeLeaveRepo struct {
	empValid    bool
	wfValid     bool
	wfStepCount int
	stepActors  map[int]string
	lt          models.LeaveType
	rule        *models.LeaveRule
	bal         models.LeaveBalance
	req         *models.LeaveRequest
	approvals   []models.LeaveApproval
	reviewed    bool
	reviewStat  string
}

func (f *fakeLeaveRepo) ValidateEmployee(_ context.Context, _, _ string) (bool, error) {
	return f.empValid, nil
}
func (f *fakeLeaveRepo) ValidateWorkflow(_ context.Context, _, _ string) (bool, error) {
	return f.wfValid, nil
}
func (f *fakeLeaveRepo) WorkflowStepCount(_ context.Context, _, _ string) (int, error) {
	return f.wfStepCount, nil
}
func (f *fakeLeaveRepo) CanActorApproveStep(_ context.Context, _, _, actorAccountID string, stepOrder int) (bool, string, error) {
	if len(f.stepActors) == 0 {
		return true, "", nil
	}
	expected, ok := f.stepActors[stepOrder]
	if !ok || expected == "" {
		return true, "", nil
	}
	return actorAccountID == expected, "Step Approver", nil
}
func (f *fakeLeaveRepo) ListLeaveTypes(_ context.Context, _ string, _ request.ListLeaveTypesQuery, _ bool) ([]models.LeaveType, int64, error) {
	return []models.LeaveType{f.lt}, 1, nil
}
func (f *fakeLeaveRepo) FindLeaveTypeByID(_ context.Context, _, _ string) (*models.LeaveType, error) {
	return &f.lt, nil
}
func (f *fakeLeaveRepo) FindLeaveRuleByType(_ context.Context, _ string) (*models.LeaveRule, error) {
	return f.rule, nil
}
func (f *fakeLeaveRepo) ListLeaveRules(_ context.Context, _ string, _ request.ListLeaveRulesQuery) ([]models.LeaveRule, int64, error) {
	if f.rule == nil {
		return nil, 0, nil
	}
	return []models.LeaveRule{*f.rule}, 1, nil
}
func (f *fakeLeaveRepo) CreateLeaveTypeWithRule(_ context.Context, lt *models.LeaveType, rule *models.LeaveRule) error {
	lt.ID = "lt-1"
	f.rule = rule
	return nil
}
func (f *fakeLeaveRepo) SeedDefaultLeaveTypes(_ context.Context, _ string) (int, error) {
	return 4, nil
}
func (f *fakeLeaveRepo) UpdateLeaveType(_ context.Context, _ *models.LeaveType) error { return nil }
func (f *fakeLeaveRepo) SoftDeleteLeaveType(_ context.Context, _, _ string) error     { return nil }
func (f *fakeLeaveRepo) UpsertLeaveRule(_ context.Context, rule *models.LeaveRule) error {
	f.rule = rule
	return nil
}
func (f *fakeLeaveRepo) EnsureEmployeeBalancesForYear(_ context.Context, _, _ string, _ int) error {
	return nil
}
func (f *fakeLeaveRepo) AllocateBalancesForYear(_ context.Context, _ string, _ int, _, _ *string, _ *float64) (int, int, error) {
	return 1, 1, nil
}
func (f *fakeLeaveRepo) ListBalances(_ context.Context, _ string, _ request.ListLeaveBalancesQuery) ([]models.LeaveBalance, int64, error) {
	return []models.LeaveBalance{f.bal}, 1, nil
}
func (f *fakeLeaveRepo) FindBalance(_ context.Context, _, _, _ string, _ int) (*models.LeaveBalance, error) {
	return &f.bal, nil
}
func (f *fakeLeaveRepo) ApplyBalanceAdjustment(_ context.Context, _, _, _ string, _ int, days float64, _ string, _ *string) (*models.LeaveBalance, error) {
	f.bal.AllocatedDays += days
	f.bal.RemainingDays += days
	return &f.bal, nil
}
func (f *fakeLeaveRepo) ListAdjustments(_ context.Context, _ string, _ request.ListLeaveAdjustmentsQuery) ([]models.LeaveAdjustment, int64, error) {
	return nil, 0, nil
}
func (f *fakeLeaveRepo) ListRequests(_ context.Context, _ string, _ request.ListLeaveRequestsQuery) ([]models.LeaveRequest, int64, error) {
	if f.req == nil {
		return nil, 0, nil
	}
	return []models.LeaveRequest{*f.req}, 1, nil
}
func (f *fakeLeaveRepo) FindRequestByID(_ context.Context, _, _ string) (*models.LeaveRequest, error) {
	return f.req, nil
}
func (f *fakeLeaveRepo) ListRequestApprovals(_ context.Context, _, _ string) ([]models.LeaveApproval, error) {
	return f.approvals, nil
}
func (f *fakeLeaveRepo) CreateRequestWithReserve(_ context.Context, req *models.LeaveRequest, _ *string) error {
	req.ID = "lr-1"
	f.bal.PendingDays += req.RequestedDays
	f.bal.RemainingDays -= req.RequestedDays
	f.req = req
	return nil
}
func (f *fakeLeaveRepo) CreateManualApprovedRequestTx(_ context.Context, _ string, lr *models.LeaveRequest, approval *models.LeaveApproval, _ int, requiresBalance bool) error {
	lr.ID = "lr-manual-1"
	f.req = lr
	if approval != nil {
		f.approvals = append(f.approvals, *approval)
	}
	if requiresBalance {
		f.bal.UsedDays += lr.RequestedDays
		f.bal.RemainingDays -= lr.RequestedDays
	}
	return nil
}
func (f *fakeLeaveRepo) UpdateRejectedRequestTx(_ context.Context, _ string, lr *models.LeaveRequest, reserveBalanceID *string) error {
	if reserveBalanceID != nil {
		f.bal.PendingDays += lr.RequestedDays
		f.bal.RemainingDays -= lr.RequestedDays
	}
	f.req = lr
	return nil
}
func (f *fakeLeaveRepo) ReviewRequestTx(_ context.Context, _ string, lr *models.LeaveRequest, approval *models.LeaveApproval, _ int, requiresBalance bool) error {
	f.reviewed = true
	f.reviewStat = lr.RequestStatus
	f.req = lr
	if approval != nil {
		f.approvals = append(f.approvals, *approval)
	}
	if requiresBalance && (lr.RequestStatus == "APPROVED" || lr.RequestStatus == "REJECTED") {
		f.bal.PendingDays -= lr.RequestedDays
		if lr.RequestStatus == "APPROVED" {
			f.bal.UsedDays += lr.RequestedDays
		} else {
			f.bal.RemainingDays += lr.RequestedDays
		}
	}
	return nil
}
func (f *fakeLeaveRepo) CancelRequestTx(_ context.Context, _ string, _ *models.LeaveRequest, _ int, _ bool) error {
	return nil
}

var _ repository.Repository = (*fakeLeaveRepo)(nil)

func TestLeaveRequestReserveAndApproveFlow(t *testing.T) {
	repo := &fakeLeaveRepo{
		empValid: true,
		lt: models.LeaveType{
			ID: "lt-1", Code: "ANNUAL", Name: "Annual Leave",
			RequiresBalance: true, AnnualAllowance: 10, Status: "ACTIVE",
		},
		rule: &models.LeaveRule{AllowHalfDay: true},
		bal: models.LeaveBalance{
			ID: "bal-1", AllocatedDays: 10, RemainingDays: 10, BalanceYear: 2026,
		},
	}
	svc := service.New(repo)

	created, appErr := svc.CreateRequest(context.Background(), "org-1", "emp-1", request.CreateLeaveRequest{
		LeaveTypeID: "lt-1",
		StartDate:   "2026-12-10",
		EndDate:     "2026-12-11",
		IsHalfDay:   true,
		Reason:      "Family trip",
	})
	if appErr != nil {
		t.Fatalf("unexpected error creating leave request: %+v", appErr)
	}
	if created.RequestedDays != 1.5 || repo.bal.PendingDays != 1.5 || repo.bal.RemainingDays != 8.5 {
		t.Fatalf("expected 1.5 reserved days, got days=%v bal=%+v", created.RequestedDays, repo.bal)
	}

	// Reject insufficient balance
	_, appErr = svc.CreateRequest(context.Background(), "org-1", "emp-1", request.CreateLeaveRequest{
		LeaveTypeID: "lt-1",
		StartDate:   "2026-12-01",
		EndDate:     "2026-12-20",
		Reason:      "Long holiday",
	})
	if appErr == nil || appErr.Status != 409 {
		t.Fatalf("expected 409 insufficient balance, got %+v", appErr)
	}

	// AT-010: Editing PENDING request must fail with 409
	_, editErr := svc.EditRejectedRequest(context.Background(), "org-1", "lr-1", "emp-1", true, request.EditLeaveRequest{
		StartDate: "2026-12-10",
		EndDate:   "2026-12-10",
		Reason:    "Trying to edit pending",
	})
	if editErr == nil || editErr.Status != 409 {
		t.Fatalf("expected 409 editing PENDING leave request, got %+v", editErr)
	}

	// Reject first request -> releases pending balance
	repo.req.StartDate = time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	_, appErr = svc.ReviewRequest(context.Background(), "org-1", "lr-1", "acc-1", request.ReviewLeaveRequest{Decision: "REJECTED"})
	if appErr != nil {
		t.Fatalf("unexpected reject error: %+v", appErr)
	}
	if repo.bal.PendingDays != 0 || repo.bal.RemainingDays != 10 {
		t.Fatalf("expected released balance after reject, got %+v", repo.bal)
	}

	// AT-010: Editing REJECTED request succeeds, re-reserves 1.0 day, increments revisionCount
	edited, editErr := svc.EditRejectedRequest(context.Background(), "org-1", "lr-1", "emp-1", true, request.EditLeaveRequest{
		StartDate: "2026-12-10",
		EndDate:   "2026-12-10",
		Reason:    "Shortened to 1 day",
	})
	if editErr != nil {
		t.Fatalf("expected REJECTED leave edit to succeed, got %+v", editErr)
	}
	if edited.RequestStatus != "PENDING" || edited.RevisionCount != 1 || repo.bal.PendingDays != 1 || repo.bal.RemainingDays != 9 {
		t.Fatalf("unexpected state after resubmit: req=%+v bal=%+v", edited, repo.bal)
	}

	// Approve resubmitted request
	rev, appErr := svc.ReviewRequest(context.Background(), "org-1", "lr-1", "acc-1", request.ReviewLeaveRequest{Decision: "APPROVED"})
	if appErr != nil {
		t.Fatalf("unexpected review error: %+v", appErr)
	}
	if rev.RequestStatus != "APPROVED" || repo.bal.UsedDays != 1 || repo.bal.PendingDays != 0 {
		t.Fatalf("unexpected post-approval balance: %+v", repo.bal)
	}

	// ORG-FR-092: Manual HR leave entry immediately approves and deducts used days
	manual, mErr := svc.CreateManualRequest(context.Background(), "org-1", "hr-1", request.CreateManualLeaveRequest{
		EmployeeID:  "emp-1",
		LeaveTypeID: "lt-1",
		StartDate:   "2026-12-15",
		EndDate:     "2026-12-16",
		Reason:      "HR recorded emergency leave",
	})
	if mErr != nil {
		t.Fatalf("unexpected manual leave error: %+v", mErr)
	}
	if manual.Source != "HR_MANUAL" || manual.RequestStatus != "APPROVED" || repo.bal.UsedDays != 3 || repo.bal.RemainingDays != 7 {
		t.Fatalf("unexpected manual leave result: req=%+v bal=%+v", manual, repo.bal)
	}
}

func TestLeaveWorkflowStepRoleEnforcement(t *testing.T) {
	wfID := "wf-leave-1"
	repo := &fakeLeaveRepo{
		empValid:    true,
		wfValid:     true,
		wfStepCount: 2,
		stepActors:  map[int]string{1: "mgr-1", 2: "hr-1"},
		lt: models.LeaveType{
			ID: "lt-1", Code: "ANNUAL", Name: "Annual Leave",
			RequiresBalance: true, AnnualAllowance: 10, Status: "ACTIVE",
		},
		rule: &models.LeaveRule{AllowHalfDay: true, ApprovalWorkflowID: &wfID},
		bal: models.LeaveBalance{
			ID: "bal-1", AllocatedDays: 10, RemainingDays: 10, BalanceYear: 2026,
		},
	}
	svc := service.New(repo)

	_, appErr := svc.CreateRequest(context.Background(), "org-1", "emp-1", request.CreateLeaveRequest{
		LeaveTypeID: "lt-1", StartDate: "2026-12-10", EndDate: "2026-12-10", Reason: "Personal",
	})
	if appErr != nil {
		t.Fatalf("unexpected create error: %+v", appErr)
	}

	if _, err := svc.ReviewRequest(context.Background(), "org-1", "lr-1", "hr-1", request.ReviewLeaveRequest{Decision: "APPROVED"}); err == nil || err.Status != 403 {
		t.Fatalf("expected 403 when hr-1 attempts step 1, got %+v", err)
	}
	step1, err := svc.ReviewRequest(context.Background(), "org-1", "lr-1", "mgr-1", request.ReviewLeaveRequest{Decision: "APPROVED"})
	if err != nil || step1.RequestStatus != "PENDING" || step1.CurrentStepOrder != 2 {
		t.Fatalf("expected PENDING step 2 after mgr-1 approval, got err=%+v res=%+v", err, step1)
	}
	if _, err := svc.ReviewRequest(context.Background(), "org-1", "lr-1", "mgr-1", request.ReviewLeaveRequest{Decision: "APPROVED"}); err == nil || err.Status != 403 {
		t.Fatalf("expected 403 when mgr-1 attempts step 2, got %+v", err)
	}
	step2, err := svc.ReviewRequest(context.Background(), "org-1", "lr-1", "hr-1", request.ReviewLeaveRequest{Decision: "APPROVED"})
	if err != nil || step2.RequestStatus != "APPROVED" {
		t.Fatalf("expected APPROVED after hr-1 step 2, got err=%+v res=%+v", err, step2)
	}
}

func TestLeaveService_SeedDefaultTypesAndUpdateStatus(t *testing.T) {
	repo := &fakeLeaveRepo{
		lt: models.LeaveType{ID: "lt-1", OrganizationID: "org-1", Code: "ANNUAL", Name: "Annual Leave", Status: "ACTIVE"},
	}
	svc := service.New(repo)
	ctx := context.Background()

	seedRes, err := svc.SeedDefaultTypes(ctx, "org-1")
	if err != nil {
		t.Fatalf("expected seed defaults to succeed, got %+v", err)
	}
	if seedRes.CreatedCount != 4 {
		t.Fatalf("expected 4 seeded leave types, got %d", seedRes.CreatedCount)
	}

	inactive := "INACTIVE"
	updated, updErr := svc.UpdateType(ctx, "org-1", "lt-1", request.UpdateLeaveTypeRequest{Status: &inactive})
	if updErr != nil || updated.Status != "INACTIVE" {
		t.Fatalf("expected INACTIVE update to succeed, got res=%+v err=%+v", updated, updErr)
	}

	bad := "ARCHIVED"
	if _, badErr := svc.UpdateType(ctx, "org-1", "lt-1", request.UpdateLeaveTypeRequest{Status: &bad}); badErr == nil {
		t.Fatalf("expected validation error for unsupported leave type status")
	}
}
