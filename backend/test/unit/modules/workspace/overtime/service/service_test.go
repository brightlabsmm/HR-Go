package service_test

import (
	"context"
	"testing"

	"hrgo/backend/internal/modules/workspace/overtime/models"
	"hrgo/backend/internal/modules/workspace/overtime/repository"
	"hrgo/backend/internal/modules/workspace/overtime/request"
	"hrgo/backend/internal/modules/workspace/overtime/service"
)

type fakeOTRepo struct {
	empValid    bool
	wfValid     bool
	wfStepCount int
	stepActors  map[int]string
	cat         repository.CategoryWithRule
	rule        *models.OvertimeRule
	req         *models.OvertimeRequest
	approvals   []models.OvertimeApproval
	entry       *models.OvertimeEntry
}

func (f *fakeOTRepo) ValidateEmployee(_ context.Context, _, _ string) (bool, error) {
	return f.empValid, nil
}
func (f *fakeOTRepo) ValidateWorkflow(_ context.Context, _, _ string) (bool, error) {
	return f.wfValid, nil
}
func (f *fakeOTRepo) GetWorkflowStepCount(_ context.Context, _, _ string) (int, error) {
	return f.wfStepCount, nil
}
func (f *fakeOTRepo) CanActorApproveStep(_ context.Context, _, _, actorAccountID string, stepOrder int) (bool, string, error) {
	if len(f.stepActors) == 0 {
		return true, "", nil
	}
	expected, ok := f.stepActors[stepOrder]
	if !ok || expected == "" {
		return true, "", nil
	}
	return actorAccountID == expected, "Step Approver", nil
}
func (f *fakeOTRepo) ListCategories(_ context.Context, _ string, _ request.ListOvertimeCategoriesQuery, _ bool) ([]repository.CategoryWithRule, int64, error) {
	return []repository.CategoryWithRule{f.cat}, 1, nil
}
func (f *fakeOTRepo) FindCategoryByID(_ context.Context, _, _ string) (*repository.CategoryWithRule, error) {
	return &f.cat, nil
}
func (f *fakeOTRepo) CreateCategoryWithRule(_ context.Context, cat *models.OvertimeCategory, rule *models.OvertimeRule) error {
	cat.ID = "cat-1"
	f.rule = rule
	return nil
}
func (f *fakeOTRepo) UpdateCategory(_ context.Context, _ *models.OvertimeCategory) error {
	return nil
}
func (f *fakeOTRepo) SoftDeleteCategory(_ context.Context, _, _ string) error {
	return nil
}
func (f *fakeOTRepo) ListRules(_ context.Context, _ string, _ request.ListOvertimeRulesQuery) ([]models.OvertimeRule, int64, error) {
	if f.rule == nil {
		return nil, 0, nil
	}
	return []models.OvertimeRule{*f.rule}, 1, nil
}
func (f *fakeOTRepo) FindRuleByCategory(_ context.Context, _, _ string) (*models.OvertimeRule, error) {
	return f.rule, nil
}
func (f *fakeOTRepo) UpsertRule(_ context.Context, rule *models.OvertimeRule) error {
	f.rule = rule
	return nil
}
func (f *fakeOTRepo) ListRequests(_ context.Context, _ string, _ request.ListOvertimeRequestsQuery) ([]models.OvertimeRequest, int64, error) {
	if f.req == nil {
		return nil, 0, nil
	}
	return []models.OvertimeRequest{*f.req}, 1, nil
}
func (f *fakeOTRepo) FindRequestByID(_ context.Context, _, _ string) (*models.OvertimeRequest, error) {
	return f.req, nil
}
func (f *fakeOTRepo) ListApprovalsByRequest(_ context.Context, _, _ string) ([]models.OvertimeApproval, error) {
	return f.approvals, nil
}
func (f *fakeOTRepo) CreateRequest(_ context.Context, req *models.OvertimeRequest) error {
	req.ID = "ot-1"
	req.Multiplier = f.cat.RateMultiplier
	f.req = req
	return nil
}
func (f *fakeOTRepo) UpdateRequest(_ context.Context, req *models.OvertimeRequest) error {
	f.req = req
	return nil
}
func (f *fakeOTRepo) ReviewRequestTx(_ context.Context, _ string, ot *models.OvertimeRequest, approval *models.OvertimeApproval, entry *models.OvertimeEntry) error {
	f.req = ot
	if approval != nil {
		f.approvals = append(f.approvals, *approval)
	}
	if entry != nil {
		f.entry = entry
	}
	return nil
}
func (f *fakeOTRepo) CancelRequest(_ context.Context, _, _ string) error {
	if f.req != nil {
		f.req.RequestStatus = "CANCELLED"
	}
	return nil
}
func (f *fakeOTRepo) ListEntries(_ context.Context, _ string, _ request.ListOvertimeEntriesQuery) ([]models.OvertimeEntry, int64, error) {
	if f.entry == nil {
		return nil, 0, nil
	}
	return []models.OvertimeEntry{*f.entry}, 1, nil
}
func (f *fakeOTRepo) CreateEntry(_ context.Context, entry *models.OvertimeEntry) error {
	entry.ID = "ent-manual-1"
	f.entry = entry
	return nil
}

var _ repository.Repository = (*fakeOTRepo)(nil)

func strPtr(s string) *string { return &s }

func TestOvertimeRequestAndApprovalCreatesEntry(t *testing.T) {
	repo := &fakeOTRepo{
		empValid: true,
		cat: repository.CategoryWithRule{
			OvertimeCategory: models.OvertimeCategory{ID: "cat-1", Code: "WEEKDAY", Name: "Weekday OT", RateMultiplier: 1.5, Status: "ACTIVE"},
			MinMinutes:       30,
			MaxDailyMinutes:  480,
		},
	}
	svc := service.New(repo)

	created, appErr := svc.CreateRequest(context.Background(), "org-1", "emp-1", request.CreateOvertimeRequest{
		OvertimeCategoryID: "cat-1",
		WorkDate:           "2026-11-26",
		StartTime:          "17:30",
		EndTime:            "20:00",
		Reason:             "Month-end closing",
	})
	if appErr != nil {
		t.Fatalf("unexpected error: %+v", appErr)
	}
	if created.RequestedMinutes != 150 {
		t.Fatalf("expected 150 requested minutes, got %d", created.RequestedMinutes)
	}

	// AT-008: Cannot edit PENDING request
	_, editErr := svc.EditRejectedRequest(context.Background(), "org-1", "ot-1", "emp-1", request.EditOvertimeRequest{
		WorkDate:  strPtr("2026-11-26"),
		StartTime: strPtr("18:00"),
		EndTime:   strPtr("20:00"),
		Reason:    strPtr("Updated reason"),
	})
	if editErr == nil || editErr.Status != 409 {
		t.Fatalf("expected 409 editing PENDING request, got %+v", editErr)
	}

	// Reject then edit & resubmit
	_, appErr = svc.ReviewRequest(context.Background(), "org-1", "ot-1", "acc-1", request.ReviewOvertimeRequest{Decision: "REJECTED"})
	if appErr != nil {
		t.Fatalf("unexpected reject error: %+v", appErr)
	}
	edited, editErr := svc.EditRejectedRequest(context.Background(), "org-1", "ot-1", "emp-1", request.EditOvertimeRequest{
		WorkDate:  strPtr("2026-11-26"),
		StartTime: strPtr("18:00"),
		EndTime:   strPtr("20:00"),
		Reason:    strPtr("Corrected hours"),
	})
	if editErr != nil {
		t.Fatalf("expected REJECTED edit to succeed, got %+v", editErr)
	}
	if edited.RequestStatus != "PENDING" || edited.RevisionCount != 1 || edited.RequestedMinutes != 120 {
		t.Fatalf("unexpected edited state: %+v", edited)
	}

	// Approve resubmitted request
	rev, appErr := svc.ReviewRequest(context.Background(), "org-1", "ot-1", "acc-1", request.ReviewOvertimeRequest{Decision: "APPROVED"})
	if appErr != nil {
		t.Fatalf("unexpected review error: %+v", appErr)
	}
	if rev.RequestStatus != "APPROVED" || repo.entry == nil || repo.entry.ApprovedMinutes != 120 {
		t.Fatalf("expected approved overtime entry of 120m, got %+v", repo.entry)
	}
}

func TestOvertimeMultiStepWorkflowAndManualEntry(t *testing.T) {
	wfID := "wf-1"
	repo := &fakeOTRepo{
		empValid:    true,
		wfValid:     true,
		wfStepCount: 2,
		stepActors:  map[int]string{1: "mgr-1", 2: "hr-1"},
		cat: repository.CategoryWithRule{
			OvertimeCategory:   models.OvertimeCategory{ID: "cat-1", Code: "WEEKDAY", Name: "Weekday OT", RateMultiplier: 1.5, Status: "ACTIVE"},
			MinMinutes:         30,
			MaxDailyMinutes:    480,
			ApprovalWorkflowID: &wfID,
		},
		rule: &models.OvertimeRule{
			ID:                 "rule-1",
			OvertimeCategoryID: "cat-1",
			ApprovalWorkflowID: &wfID,
		},
	}
	svc := service.New(repo)

	_, appErr := svc.CreateRequest(context.Background(), "org-1", "emp-1", request.CreateOvertimeRequest{
		OvertimeCategoryID: "cat-1",
		WorkDate:           "2026-11-27",
		StartTime:          "18:00",
		EndTime:            "20:00",
		Reason:             "Release support",
	})
	if appErr != nil {
		t.Fatalf("unexpected create error: %+v", appErr)
	}

	// Step 1 rejection for wrong actor, then approval by mgr-1 should advance step to 2 without creating entry
	if _, forbiddenErr := svc.ReviewRequest(context.Background(), "org-1", "ot-1", "hr-1", request.ReviewOvertimeRequest{Decision: "APPROVED"}); forbiddenErr == nil || forbiddenErr.Status != 403 {
		t.Fatalf("expected 403 when wrong role reviews step 1, got %+v", forbiddenErr)
	}
	step1, appErr := svc.ReviewRequest(context.Background(), "org-1", "ot-1", "mgr-1", request.ReviewOvertimeRequest{Decision: "APPROVED"})
	if appErr != nil {
		t.Fatalf("unexpected step1 review error: %+v", appErr)
	}
	if step1.RequestStatus != "PENDING" || step1.CurrentStepOrder != 2 || repo.entry != nil {
		t.Fatalf("expected PENDING at step 2 with no entry yet, got status=%s step=%d entry=%+v", step1.RequestStatus, step1.CurrentStepOrder, repo.entry)
	}

	// Step 2 rejection for wrong actor, then approval by hr-1 should finalize to APPROVED and create entry
	if _, forbiddenErr := svc.ReviewRequest(context.Background(), "org-1", "ot-1", "mgr-1", request.ReviewOvertimeRequest{Decision: "APPROVED"}); forbiddenErr == nil || forbiddenErr.Status != 403 {
		t.Fatalf("expected 403 when mgr-1 attempts step 2, got %+v", forbiddenErr)
	}
	step2, appErr := svc.ReviewRequest(context.Background(), "org-1", "ot-1", "hr-1", request.ReviewOvertimeRequest{Decision: "APPROVED"})
	if appErr != nil {
		t.Fatalf("unexpected step2 review error: %+v", appErr)
	}
	if step2.RequestStatus != "APPROVED" || repo.entry == nil {
		t.Fatalf("expected APPROVED with entry, got status=%s entry=%+v", step2.RequestStatus, repo.entry)
	}

	// ORG-FR-084: Manual HR entry
	manual, mErr := svc.CreateManualEntry(context.Background(), "org-1", request.CreateManualOvertimeEntryRequest{
		EmployeeID:         "emp-1",
		OvertimeCategoryID: "cat-1",
		WorkDate:           "2026-11-28",
		ApprovedMinutes:    90,
	})
	if mErr != nil {
		t.Fatalf("unexpected manual entry error: %+v", mErr)
	}
	if manual.Source != "MANUAL" || manual.ApprovedMinutes != 90 {
		t.Fatalf("unexpected manual entry: %+v", manual)
	}
}
