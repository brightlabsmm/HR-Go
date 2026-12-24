package service_test

import (
	"context"
	"net/http"
	"testing"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/repository"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	"hrgo/backend/internal/modules/workspace/attendance/service"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/test/integration/testdb"
)

// staleRepo answers the correction lookups with copies loaded before another review committed.
type staleRepo struct {
	repository.Repository
	correction models.AttendanceCorrection
	approval   *models.ApprovalRequest
}

func (r *staleRepo) FindCorrectionByID(context.Context, string, string) (*models.AttendanceCorrection, error) {
	cp := r.correction
	return &cp, nil
}

func (r *staleRepo) FindApprovalRequestByCorrectionID(context.Context, string, string) (*models.ApprovalRequest, error) {
	if r.approval == nil {
		return nil, nil
	}
	cp := *r.approval
	return &cp, nil
}

type fixture struct {
	db                              *gorm.DB
	orgID, employeeID, correctionID string
	repo                            repository.Repository
}

// newFixture submits a correction. The workflow has one step per role; no roles means no workflow.
func newFixture(t *testing.T, roles int) (*fixture, []string) {
	t.Helper()
	db := testdb.Open(t)
	f := &fixture{db: db, orgID: testdb.Org(t, db), repo: repository.New(db)}
	f.employeeID = testdb.Employee(t, db, f.orgID)
	var roleIDs, approvers []string
	for range roles {
		roleID := testdb.Role(t, db, f.orgID)
		account := testdb.Account(t, db, f.orgID, testdb.Employee(t, db, f.orgID))
		testdb.GrantRole(t, db, account, roleID)
		roleIDs, approvers = append(roleIDs, roleID), append(approvers, account)
	}
	if roles > 0 {
		testdb.Workflow(t, db, f.orgID, "ATTENDANCE_CORRECTION", roleIDs...)
	}
	in := "2026-03-02T09:00:00Z"
	res, appErr := service.New(f.repo).SubmitCorrection(context.Background(), f.orgID, request.CreateCorrectionRequest{
		EmployeeID: f.employeeID, AttendanceDate: "2026-03-02", RequestedCheckIn: &in, Reason: "Forgot to punch",
	})
	if appErr != nil {
		t.Fatalf("submit correction: %+v", appErr)
	}
	f.correctionID = res.ID
	return f, approvers
}

func (f *fixture) staleService(t *testing.T) service.Service {
	t.Helper()
	corr, err := f.repo.FindCorrectionByID(context.Background(), f.orgID, f.correctionID)
	if err != nil || corr == nil {
		t.Fatalf("load correction: %v", err)
	}
	approval, err := f.repo.FindApprovalRequestByCorrectionID(context.Background(), f.orgID, f.correctionID)
	if err != nil {
		t.Fatalf("load approval request: %v", err)
	}
	return service.New(&staleRepo{Repository: f.repo, correction: *corr, approval: approval})
}

func (f *fixture) review(svc service.Service, actor, decision string) *apperrors.Error {
	reason := "Checked"
	_, appErr := svc.ReviewCorrection(context.Background(), f.orgID, actor, f.correctionID, request.ReviewCorrectionRequest{Decision: decision, Reason: &reason})
	return appErr
}

func (f *fixture) assertState(t *testing.T, status string, step, days int) {
	t.Helper()
	if got := testdb.Value[string](t, f.db, `SELECT status FROM attendance_corrections WHERE id = ?`, f.correctionID); got != status {
		t.Errorf("status = %s, want %s", got, status)
	}
	if got := testdb.Value[int](t, f.db, `SELECT COALESCE(MAX(current_step_order), 0) FROM approval_requests WHERE entity_id = ?`, f.correctionID); got != step {
		t.Errorf("step = %d, want %d", got, step)
	}
	if got := testdb.Value[int](t, f.db, `SELECT COUNT(*) FROM attendance_days WHERE employee_id = ?`, f.employeeID); got != days {
		t.Errorf("attendance days = %d, want %d", got, days)
	}
}

func assertStatus(t *testing.T, label string, appErr *apperrors.Error, want int) {
	t.Helper()
	got := http.StatusOK
	if appErr != nil {
		got = appErr.Status
	}
	if got != want {
		t.Errorf("%s: status %d, want %d (%+v)", label, got, want, appErr)
	}
}

func TestReviewCorrectionRequiresStepRole(t *testing.T) {
	for _, decision := range []string{"APPROVED", "REJECTED"} {
		t.Run(decision, func(t *testing.T) {
			f, approvers := newFixture(t, 2)

			assertStatus(t, "second approver at step 1", f.review(service.New(f.repo), approvers[1], decision), http.StatusForbidden)

			f.assertState(t, "PENDING", 1, 0)
		})
	}
}

func TestReviewCorrectionFollowsWorkflowSteps(t *testing.T) {
	f, approvers := newFixture(t, 2)
	svc := service.New(f.repo)

	assertStatus(t, "step 1", f.review(svc, approvers[0], "APPROVED"), http.StatusOK)
	f.assertState(t, "PENDING", 2, 0)
	assertStatus(t, "step 1 approver at step 2", f.review(svc, approvers[0], "APPROVED"), http.StatusForbidden)
	assertStatus(t, "step 2", f.review(svc, approvers[1], "APPROVED"), http.StatusOK)
	f.assertState(t, "APPROVED", 2, 1)
}

func TestReviewCorrectionWithoutWorkflowUsesRoutePermission(t *testing.T) {
	f, _ := newFixture(t, 0)
	actor := testdb.Account(t, f.db, f.orgID, testdb.Employee(t, f.db, f.orgID))

	assertStatus(t, "approve", f.review(service.New(f.repo), actor, "APPROVED"), http.StatusOK)

	if got := testdb.Value[string](t, f.db, `SELECT status FROM attendance_corrections WHERE id = ?`, f.correctionID); got != "APPROVED" {
		t.Errorf("status = %s", got)
	}
}

func TestSimultaneousCorrectionReviews(t *testing.T) {
	cases := []struct {
		name          string
		steps         int
		first, second string
		wantStatus    string
		wantStep      int
		wantDays      int
	}{
		{"approve twice", 1, "APPROVED", "APPROVED", "APPROVED", 1, 1},
		{"reject after approve", 1, "APPROVED", "REJECTED", "APPROVED", 1, 1},
		{"approve after reject", 1, "REJECTED", "APPROVED", "REJECTED", 1, 0},
		{"advance twice", 3, "APPROVED", "APPROVED", "PENDING", 2, 0},
		{"reject after advance", 3, "APPROVED", "REJECTED", "PENDING", 2, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f, approvers := newFixture(t, tc.steps)
			first, second := f.staleService(t), f.staleService(t)

			assertStatus(t, "first review", f.review(first, approvers[0], tc.first), http.StatusOK)
			assertStatus(t, "second review", f.review(second, approvers[0], tc.second), http.StatusConflict)

			f.assertState(t, tc.wantStatus, tc.wantStep, tc.wantDays)
		})
	}
}

func TestRecalculateRejectsEmployeeOfAnotherOrganization(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	otherEmployee := testdb.Employee(t, db, testdb.Org(t, db))
	testdb.Exec(t, db, `INSERT INTO holidays (organization_id, holiday_name, start_date, end_date) VALUES (?, 'Holiday', '2026-03-02', '2026-03-02')`, orgID)

	_, appErr := service.New(repository.New(db)).Recalculate(context.Background(), orgID, request.RecalculateAttendanceRequest{
		FromDate: "2026-03-02", ToDate: "2026-03-02", EmployeeID: &otherEmployee,
	})

	assertStatus(t, "recalculate", appErr, http.StatusNotFound)
	if n := testdb.Value[int](t, db, `SELECT COUNT(*) FROM attendance_days WHERE employee_id = ?`, otherEmployee); n != 0 {
		t.Errorf("created %d attendance days for another organization's employee", n)
	}
}

func TestRecalculateAcceptsOwnEmployee(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	employeeID := testdb.Employee(t, db, orgID)
	testdb.Exec(t, db, `INSERT INTO holidays (organization_id, holiday_name, start_date, end_date) VALUES (?, 'Holiday', '2026-03-02', '2026-03-02')`, orgID)

	_, appErr := service.New(repository.New(db)).Recalculate(context.Background(), orgID, request.RecalculateAttendanceRequest{
		FromDate: "2026-03-02", ToDate: "2026-03-02", EmployeeID: &employeeID,
	})

	assertStatus(t, "recalculate", appErr, http.StatusOK)
	if n := testdb.Value[int](t, db, `SELECT COUNT(*) FROM attendance_days WHERE employee_id = ? AND status = 'HOLIDAY'`, employeeID); n != 1 {
		t.Errorf("holiday rows = %d, want 1", n)
	}
}
