package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/leave/models"
	"hrgo/backend/internal/modules/workspace/leave/request"
	"hrgo/backend/internal/modules/workspace/leave/service"
	"hrgo/backend/internal/shared/workflowcheck"
)

// changedLeaveRepo behaves as if another request changed the row after it was read.
type changedLeaveRepo struct{ *fakeLeaveRepo }

func (changedLeaveRepo) ReviewRequestTx(context.Context, string, *models.LeaveRequest, *models.LeaveApproval, int, bool) error {
	return workflowcheck.ErrStateChanged
}
func (changedLeaveRepo) CancelRequestTx(context.Context, string, *models.LeaveRequest, int, bool) error {
	return workflowcheck.ErrStateChanged
}

func TestListBalancesReturnsNotFoundForUnknownEmployee(t *testing.T) {
	svc := service.New(&fakeLeaveRepo{empValid: false})

	_, _, appErr := svc.ListBalances(context.Background(), "org-1", request.ListLeaveBalancesQuery{EmployeeID: "other-org-emp", Year: 2026}, true)

	if appErr == nil || appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %+v", appErr)
	}
}

func TestLeaveDecisionReturnsConflictWhenRequestChanged(t *testing.T) {
	newService := func() service.Service {
		return service.New(changedLeaveRepo{&fakeLeaveRepo{req: &models.LeaveRequest{ID: "lr-1", EmployeeID: "emp-1", RequestStatus: "PENDING"}}})
	}

	_, reviewErr := newService().ReviewRequest(context.Background(), "org-1", "lr-1", "acc-1", request.ReviewLeaveRequest{Decision: "APPROVED"})
	_, cancelErr := newService().CancelOwnRequest(context.Background(), "org-1", "lr-1", "emp-1")

	if reviewErr == nil || reviewErr.Status != http.StatusConflict {
		t.Errorf("review: expected 409, got %+v", reviewErr)
	}
	if cancelErr == nil || cancelErr.Status != http.StatusConflict {
		t.Errorf("cancel: expected 409, got %+v", cancelErr)
	}
}
