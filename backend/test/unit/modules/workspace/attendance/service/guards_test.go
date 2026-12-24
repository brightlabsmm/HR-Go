package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	"hrgo/backend/internal/modules/workspace/attendance/service"
)

// strictAttendanceRepo knows no employee and lets only "approver" act on workflow steps.
type strictAttendanceRepo struct{ *mockAttendanceRepo }

func (strictAttendanceRepo) ValidateEmployee(context.Context, string, string) (bool, error) {
	return false, nil
}
func (strictAttendanceRepo) CanActorApproveStep(_ context.Context, _, _, actorAccountID string, _ int) (bool, string, error) {
	return actorAccountID == "approver", "Step Approver", nil
}

func TestReviewCorrectionForbiddenWithoutStepRole(t *testing.T) {
	for _, decision := range []string{"APPROVED", "REJECTED"} {
		t.Run(decision, func(t *testing.T) {
			workflowID, reason := "wf-1", "Checked"
			repo := strictAttendanceRepo{&mockAttendanceRepo{
				corrections: []models.AttendanceCorrection{{ID: "c-1", EmployeeID: "emp-1", Status: "PENDING"}},
				approvals:   []models.ApprovalRequest{{EntityID: "c-1", WorkflowID: &workflowID, CurrentStepOrder: 1, TotalSteps: 1}},
			}}

			_, appErr := service.New(repo).ReviewCorrection(context.Background(), "org-1", "someone-else", "c-1", request.ReviewCorrectionRequest{Decision: decision, Reason: &reason})

			if appErr == nil || appErr.Status != http.StatusForbidden {
				t.Fatalf("expected 403, got %+v", appErr)
			}
			if got := repo.corrections[0].Status; got != "PENDING" {
				t.Fatalf("status changed to %s", got)
			}
		})
	}
}

func TestRecalculateReturnsNotFoundForUnknownEmployee(t *testing.T) {
	employeeID := "other-org-emp"
	repo := strictAttendanceRepo{&mockAttendanceRepo{}}

	_, appErr := service.New(repo).Recalculate(context.Background(), "org-1", request.RecalculateAttendanceRequest{
		FromDate: "2026-03-02", ToDate: "2026-03-02", EmployeeID: &employeeID,
	})

	if appErr == nil || appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %+v", appErr)
	}
}
