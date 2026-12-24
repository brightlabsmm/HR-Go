package service_test

import (
	"context"
	"net/http"
	"testing"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/leave/models"
	"hrgo/backend/internal/modules/workspace/leave/repository"
	"hrgo/backend/internal/modules/workspace/leave/request"
	"hrgo/backend/internal/modules/workspace/leave/service"
	"hrgo/backend/test/integration/testdb"
)

// staleRepo answers FindRequestByID with a copy loaded earlier, which is what a second
// request sees when it reads the row before the first one commits.
type staleRepo struct {
	repository.Repository
	stale models.LeaveRequest
}

func (r *staleRepo) FindRequestByID(context.Context, string, string) (*models.LeaveRequest, error) {
	cp := r.stale
	return &cp, nil
}

type fixture struct {
	db                                *gorm.DB
	orgID, employeeID, accountID      string
	leaveTypeID, requestID, balanceID string
	repo                              repository.Repository
}

// newFixture creates a 2-day PENDING request that has reserved 2 of 10 days.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := testdb.Open(t)
	f := &fixture{db: db, orgID: testdb.Org(t, db), repo: repository.New(db)}
	f.employeeID = testdb.Employee(t, db, f.orgID)
	f.accountID = testdb.Account(t, db, f.orgID, f.employeeID)
	f.leaveTypeID = testdb.Insert(t, db, `INSERT INTO leave_types (organization_id, code, name, requires_balance, annual_allowance, status)
		VALUES (?, ?, 'Annual', TRUE, 10, 'ACTIVE') RETURNING id`, f.orgID, testdb.Code("LT"))
	f.balanceID = testdb.Insert(t, db, `INSERT INTO leave_balances (organization_id, employee_id, leave_type_id, balance_year, allocated_days, used_days, pending_days, remaining_days)
		VALUES (?, ?, ?, 2026, 10, 0, 2, 8) RETURNING id`, f.orgID, f.employeeID, f.leaveTypeID)
	f.requestID = testdb.Insert(t, db, `INSERT INTO leave_requests (organization_id, employee_id, leave_type_id, start_date, end_date, requested_days, reason, request_status)
		VALUES (?, ?, ?, '2026-03-02', '2026-03-03', 2, 'Trip', 'PENDING') RETURNING id`, f.orgID, f.employeeID, f.leaveTypeID)
	return f
}

func (f *fixture) staleService(t *testing.T) service.Service {
	t.Helper()
	lr, err := f.repo.FindRequestByID(context.Background(), f.orgID, f.requestID)
	if err != nil {
		t.Fatalf("load request: %v", err)
	}
	return service.New(&staleRepo{Repository: f.repo, stale: *lr})
}

func (f *fixture) assertState(t *testing.T, status string, used, pending float64, approvals int) {
	t.Helper()
	if got := testdb.Value[string](t, f.db, `SELECT request_status FROM leave_requests WHERE id = ?`, f.requestID); got != status {
		t.Errorf("status = %s, want %s", got, status)
	}
	if got := testdb.Value[float64](t, f.db, `SELECT used_days FROM leave_balances WHERE id = ?`, f.balanceID); got != used {
		t.Errorf("used days = %v, want %v", got, used)
	}
	if got := testdb.Value[float64](t, f.db, `SELECT pending_days FROM leave_balances WHERE id = ?`, f.balanceID); got != pending {
		t.Errorf("pending days = %v, want %v", got, pending)
	}
	if got := testdb.Value[int](t, f.db, `SELECT COUNT(*) FROM leave_approvals WHERE leave_request_id = ?`, f.requestID); got != approvals {
		t.Errorf("approvals = %d, want %d", got, approvals)
	}
}

func approve(svc service.Service, f *fixture) int {
	return status(func() *int {
		_, e := svc.ReviewRequest(context.Background(), f.orgID, f.requestID, f.accountID, request.ReviewLeaveRequest{Decision: "APPROVED"})
		if e == nil {
			return nil
		}
		return &e.Status
	}())
}

func status(s *int) int {
	if s == nil {
		return http.StatusOK
	}
	return *s
}

func TestSecondSimultaneousApprovalDoesNotDeductTwice(t *testing.T) {
	f := newFixture(t)
	first, second := f.staleService(t), f.staleService(t)

	if got := approve(first, f); got != http.StatusOK {
		t.Fatalf("first approval: status %d", got)
	}
	if got := approve(second, f); got != http.StatusConflict {
		t.Errorf("second approval: status %d, want 409", got)
	}
	f.assertState(t, "APPROVED", 2, 0, 1)
}

func TestCancelAfterSimultaneousApprovalKeepsApproval(t *testing.T) {
	f := newFixture(t)
	cancel := f.staleService(t)
	if got := approve(f.staleService(t), f); got != http.StatusOK {
		t.Fatalf("approval: status %d", got)
	}

	_, appErr := cancel.CancelOwnRequest(context.Background(), f.orgID, f.requestID, f.employeeID)

	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Errorf("cancel: expected 409, got %+v", appErr)
	}
	f.assertState(t, "APPROVED", 2, 0, 1)
}

func TestSimultaneousFirstStepApprovalsAdvanceOnce(t *testing.T) {
	f := newFixture(t)
	roleID := testdb.Role(t, f.db, f.orgID)
	testdb.GrantRole(t, f.db, f.accountID, roleID)
	workflowID := testdb.Workflow(t, f.db, f.orgID, "LEAVE", roleID, roleID)
	testdb.Exec(t, f.db, `INSERT INTO leave_rules (organization_id, leave_type_id, approval_workflow_id) VALUES (?, ?, ?)`, f.orgID, f.leaveTypeID, workflowID)
	first, second := f.staleService(t), f.staleService(t)

	if got := approve(first, f); got != http.StatusOK {
		t.Fatalf("first approval: status %d", got)
	}
	if got := approve(second, f); got != http.StatusConflict {
		t.Errorf("second approval: status %d, want 409", got)
	}
	f.assertState(t, "PENDING", 0, 2, 1)
	if got := testdb.Value[int](t, f.db, `SELECT current_step_order FROM leave_requests WHERE id = ?`, f.requestID); got != 2 {
		t.Errorf("current step = %d, want 2", got)
	}
}

func TestSimultaneousResubmissionReservesOnce(t *testing.T) {
	f := newFixture(t)
	testdb.Exec(t, f.db, `UPDATE leave_requests SET request_status = 'REJECTED' WHERE id = ?`, f.requestID)
	testdb.Exec(t, f.db, `UPDATE leave_balances SET pending_days = 0, remaining_days = 10 WHERE id = ?`, f.balanceID)
	lr, err := f.repo.FindRequestByID(context.Background(), f.orgID, f.requestID)
	if err != nil {
		t.Fatalf("load request: %v", err)
	}
	lr.RequestStatus = "PENDING"
	lr.RevisionCount++
	first, second := *lr, *lr

	if err := f.repo.UpdateRejectedRequestTx(context.Background(), f.orgID, &first, &f.balanceID); err != nil {
		t.Fatalf("first resubmission: %v", err)
	}
	if err := f.repo.UpdateRejectedRequestTx(context.Background(), f.orgID, &second, &f.balanceID); err == nil {
		t.Error("second resubmission: expected an error")
	}
	f.assertState(t, "PENDING", 0, 2, 0)
}

func TestReviewOfOlderRevisionIsRejected(t *testing.T) {
	f := newFixture(t)
	stale := f.staleService(t)
	testdb.Exec(t, f.db, `UPDATE leave_requests SET requested_days = 5, revision_count = revision_count + 1 WHERE id = ?`, f.requestID)
	testdb.Exec(t, f.db, `UPDATE leave_balances SET pending_days = 5, remaining_days = 5 WHERE id = ?`, f.balanceID)

	if got := approve(stale, f); got != http.StatusConflict {
		t.Errorf("status %d, want 409", got)
	}
	f.assertState(t, "PENDING", 0, 5, 0)
}

func TestListBalancesRejectsEmployeeOfAnotherOrganization(t *testing.T) {
	f := newFixture(t)
	otherEmployee := testdb.Employee(t, f.db, testdb.Org(t, f.db))
	svc := service.New(f.repo)

	_, _, appErr := svc.ListBalances(context.Background(), f.orgID, request.ListLeaveBalancesQuery{EmployeeID: otherEmployee, Year: 2026}, true)

	if appErr == nil || appErr.Status != http.StatusNotFound {
		t.Errorf("expected 404, got %+v", appErr)
	}
	if n := testdb.Value[int](t, f.db, `SELECT COUNT(*) FROM leave_balances WHERE employee_id = ?`, otherEmployee); n != 0 {
		t.Errorf("created %d balance rows for another organization's employee", n)
	}
}

func TestListBalancesCreatesMissingBalancesForOwnEmployee(t *testing.T) {
	f := newFixture(t)
	employeeID := testdb.Employee(t, f.db, f.orgID)

	rows, _, appErr := service.New(f.repo).ListBalances(context.Background(), f.orgID, request.ListLeaveBalancesQuery{EmployeeID: employeeID, Year: 2026}, true)

	if appErr != nil {
		t.Fatalf("unexpected error: %+v", appErr)
	}
	if len(rows) != 1 || rows[0].RemainingDays != 10 {
		t.Fatalf("unexpected balances: %+v", rows)
	}
}
