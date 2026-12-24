package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/overtime/models"
	"hrgo/backend/internal/modules/workspace/overtime/repository"
	"hrgo/backend/internal/modules/workspace/overtime/request"
	"hrgo/backend/internal/modules/workspace/overtime/service"
	"hrgo/backend/test/integration/testdb"

	"gorm.io/gorm"
)

// staleRepo answers FindRequestByID with a copy loaded before another request committed.
type staleRepo struct {
	repository.Repository
	stale models.OvertimeRequest
}

func (r *staleRepo) FindRequestByID(context.Context, string, string) (*models.OvertimeRequest, error) {
	cp := r.stale
	return &cp, nil
}

type fixture struct {
	db                                      *gorm.DB
	orgID, employeeID, accountID, requestID string
}

func newFixture(t *testing.T, requestStatus string) *fixture {
	t.Helper()
	db := testdb.Open(t)
	f := &fixture{db: db, orgID: testdb.Org(t, db)}
	f.employeeID = testdb.Employee(t, db, f.orgID)
	f.accountID = testdb.Account(t, db, f.orgID, f.employeeID)
	categoryID := testdb.Insert(t, db, `INSERT INTO overtime_categories (organization_id, code, name) VALUES (?, ?, 'Weekday') RETURNING id`, f.orgID, testdb.Code("OT"))
	f.requestID = testdb.Insert(t, db, `INSERT INTO overtime_requests (organization_id, employee_id, overtime_category_id, work_date, start_time, end_time, requested_minutes, reason, request_status)
		VALUES (?, ?, ?, '2026-03-02', '18:00', '20:00', 120, 'Release', ?) RETURNING id`, f.orgID, f.employeeID, categoryID, requestStatus)
	return f
}

func (f *fixture) staleService(t *testing.T) service.Service {
	t.Helper()
	repo := repository.New(f.db)
	ot, err := repo.FindRequestByID(context.Background(), f.orgID, f.requestID)
	if err != nil {
		t.Fatalf("load request: %v", err)
	}
	return service.New(&staleRepo{Repository: repo, stale: *ot})
}

func (f *fixture) assertState(t *testing.T, status string, entries int) {
	t.Helper()
	if got := testdb.Value[string](t, f.db, `SELECT request_status FROM overtime_requests WHERE id = ?`, f.requestID); got != status {
		t.Errorf("status = %s, want %s", got, status)
	}
	if got := testdb.Value[int](t, f.db, `SELECT COUNT(*) FROM overtime_entries WHERE overtime_request_id = ?`, f.requestID); got != entries {
		t.Errorf("entries = %d, want %d", got, entries)
	}
}

func TestSecondSimultaneousApprovalCreatesNoSecondEntry(t *testing.T) {
	f := newFixture(t, "PENDING")
	first, second := f.staleService(t), f.staleService(t)
	review := request.ReviewOvertimeRequest{Decision: "APPROVED"}

	if _, appErr := first.ReviewRequest(context.Background(), f.orgID, f.requestID, f.accountID, review); appErr != nil {
		t.Fatalf("first approval: %+v", appErr)
	}
	_, appErr := second.ReviewRequest(context.Background(), f.orgID, f.requestID, f.accountID, review)

	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Errorf("second approval: expected 409, got %+v", appErr)
	}
	f.assertState(t, "APPROVED", 1)
}

func TestCancelAfterSimultaneousApprovalKeepsApproval(t *testing.T) {
	f := newFixture(t, "PENDING")
	review, cancel := f.staleService(t), f.staleService(t)
	if _, appErr := review.ReviewRequest(context.Background(), f.orgID, f.requestID, f.accountID, request.ReviewOvertimeRequest{Decision: "APPROVED"}); appErr != nil {
		t.Fatalf("approval: %+v", appErr)
	}

	_, appErr := cancel.CancelOwnRequest(context.Background(), f.orgID, f.requestID, f.employeeID)

	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Errorf("cancel: expected 409, got %+v", appErr)
	}
	f.assertState(t, "APPROVED", 1)
}

func TestResubmissionOfAlreadyResubmittedRequestIsRejected(t *testing.T) {
	f := newFixture(t, "REJECTED")
	first, second := f.staleService(t), f.staleService(t)
	reason := "Release, corrected"
	edit := request.EditOvertimeRequest{Reason: &reason}

	if _, appErr := first.EditRejectedRequest(context.Background(), f.orgID, f.requestID, f.employeeID, edit); appErr != nil {
		t.Fatalf("first resubmission: %+v", appErr)
	}
	_, appErr := second.EditRejectedRequest(context.Background(), f.orgID, f.requestID, f.employeeID, edit)

	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Errorf("second resubmission: expected 409, got %+v", appErr)
	}
	f.assertState(t, "PENDING", 0)
}
