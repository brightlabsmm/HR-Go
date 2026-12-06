package service_test

import (
	"context"
	"testing"

	"hrgo/backend/internal/modules/workspace/workflow/models"
	"hrgo/backend/internal/modules/workspace/workflow/repository"
	"hrgo/backend/internal/modules/workspace/workflow/request"
	"hrgo/backend/internal/modules/workspace/workflow/service"
)

type fakeWorkflowRepo struct {
	roleValid bool
	wf        *models.ApprovalWorkflow
}

func (f *fakeWorkflowRepo) ValidateRoleIDs(_ context.Context, _ string, _ []string) (bool, error) {
	return f.roleValid, nil
}
func (f *fakeWorkflowRepo) List(_ context.Context, _ string, _ request.ListWorkflowsQuery) ([]models.ApprovalWorkflow, int64, error) {
	if f.wf == nil {
		return nil, 0, nil
	}
	return []models.ApprovalWorkflow{*f.wf}, 1, nil
}
func (f *fakeWorkflowRepo) FindByID(_ context.Context, _, _ string) (*models.ApprovalWorkflow, error) {
	return f.wf, nil
}
func (f *fakeWorkflowRepo) CreateWithSteps(_ context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep) error {
	wf.ID = "wf-1"
	wf.Steps = steps
	f.wf = wf
	return nil
}
func (f *fakeWorkflowRepo) UpdateWithSteps(_ context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep, replace bool) error {
	if replace {
		wf.Steps = steps
	}
	f.wf = wf
	return nil
}
func (f *fakeWorkflowRepo) SoftDelete(_ context.Context, _, _ string) error { return nil }

var _ repository.Repository = (*fakeWorkflowRepo)(nil)

func TestWorkflowValidationAndCreation(t *testing.T) {
	repo := &fakeWorkflowRepo{roleValid: true}
	svc := service.New(repo)

	// Invalid module type
	_, err := svc.Create(context.Background(), "org-1", request.CreateWorkflowRequest{
		WorkflowName: "Invalid Flow",
		ModuleType:   "PAYROLL",
		Steps:        []request.WorkflowStepInput{{StepOrder: 1, ApproverRoleID: "role-1"}},
	})
	if err == nil || err.Status != 400 {
		t.Fatalf("expected 400 for invalid moduleType, got %+v", err)
	}

	// Duplicate step order
	_, err = svc.Create(context.Background(), "org-1", request.CreateWorkflowRequest{
		WorkflowName: "Dup Step Flow",
		ModuleType:   "LEAVE",
		Steps: []request.WorkflowStepInput{
			{StepOrder: 1, ApproverRoleID: "role-1"},
			{StepOrder: 1, ApproverRoleID: "role-2"},
		},
	})
	if err == nil || err.Status != 400 {
		t.Fatalf("expected 400 for duplicate stepOrder, got %+v", err)
	}

	// Valid two-step workflow
	created, err := svc.Create(context.Background(), "org-1", request.CreateWorkflowRequest{
		WorkflowName: "Two-Step Leave Approval",
		ModuleType:   "LEAVE",
		Steps: []request.WorkflowStepInput{
			{StepOrder: 1, ApproverRoleID: "role-mgr"},
			{StepOrder: 2, ApproverRoleID: "role-hr"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if created.ID != "wf-1" || len(created.Steps) != 2 {
		t.Fatalf("unexpected created workflow: %+v", created)
	}
}
