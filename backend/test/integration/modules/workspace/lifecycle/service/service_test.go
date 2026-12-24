package service_test

import (
	"context"
	"net/http"
	"testing"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/lifecycle/models"
	"hrgo/backend/internal/modules/workspace/lifecycle/repository"
	"hrgo/backend/internal/modules/workspace/lifecycle/request"
	"hrgo/backend/internal/modules/workspace/lifecycle/service"
	hubrepository "hrgo/backend/internal/modules/workspace/mobilehub/repository"
	hubrequest "hrgo/backend/internal/modules/workspace/mobilehub/request"
	hubservice "hrgo/backend/internal/modules/workspace/mobilehub/service"
	"hrgo/backend/internal/shared/audit"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/test/integration/testdb"
)

type spyRecorder struct{ entries []audit.RecordInput }

func (s *spyRecorder) Record(_ context.Context, in audit.RecordInput) error {
	s.entries = append(s.entries, in)
	return nil
}

type fixture struct {
	db                                   *gorm.DB
	orgID, employeeID, accountID, exitID string
	recorder                             *spyRecorder
	hub                                  hubservice.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := testdb.Open(t)
	f := &fixture{db: db, orgID: testdb.Org(t, db), recorder: &spyRecorder{}, hub: hubservice.New(hubrepository.New(db))}
	f.employeeID = testdb.Employee(t, db, f.orgID)
	f.accountID = testdb.Account(t, db, f.orgID, f.employeeID)
	f.exitID = f.resign(t)
	return f
}

func (f *fixture) resign(t *testing.T) string {
	t.Helper()
	rec, appErr := f.hub.SubmitResignation(context.Background(), f.orgID, f.employeeID, f.accountID, hubrequest.SubmitResignationRequest{EffectiveDate: "2099-01-31", Reason: "Moving"})
	if appErr != nil {
		t.Fatalf("submit resignation: %+v", appErr)
	}
	return rec.ID
}

func (f *fixture) service() service.Service {
	return service.New(repository.New(f.db), f.recorder)
}

func (f *fixture) status(t *testing.T) string {
	t.Helper()
	return testdb.Value[string](t, f.db, `SELECT decision_status FROM employee_exit_records WHERE id = ?`, f.exitID)
}

func assertStatus(t *testing.T, appErr *apperrors.Error, want int) {
	t.Helper()
	if appErr == nil || appErr.Status != want {
		t.Errorf("expected %d, got %+v", want, appErr)
	}
}

func TestApproveResignationKeepsEmployeeActiveUntilExitIsRecorded(t *testing.T) {
	f := newFixture(t)

	res, appErr := f.service().ReviewExit(context.Background(), f.orgID, f.employeeID, f.exitID, request.ReviewExitRequest{Decision: "APPROVED"}, audit.RecordInput{ActorID: "reviewer"})

	if appErr != nil {
		t.Fatalf("unexpected error: %+v", appErr)
	}
	if res.DecisionStatus != "APPROVED" || f.status(t) != "APPROVED" {
		t.Errorf("status = %s / %s, want APPROVED", res.DecisionStatus, f.status(t))
	}
	if got := testdb.Value[string](t, f.db, `SELECT employment_status FROM employee_identities WHERE id = ?`, f.employeeID); got != "ACTIVE" {
		t.Errorf("employment status = %s, want ACTIVE", got)
	}
	if got := testdb.Value[string](t, f.db, `SELECT status FROM organization_accounts WHERE id = ?`, f.accountID); got != "ACTIVE" {
		t.Errorf("account status = %s, want ACTIVE", got)
	}
	if got := testdb.Value[string](t, f.db, `SELECT recorded_by_account_id FROM employee_exit_records WHERE id = ?`, f.exitID); got != f.accountID {
		t.Errorf("submitter was overwritten with %s", got)
	}
	if len(f.recorder.entries) != 1 || f.recorder.entries[0].Action != "REVIEW_EMPLOYEE_EXIT" || f.recorder.entries[0].ActorID != "reviewer" {
		t.Errorf("unexpected audit entries: %+v", f.recorder.entries)
	}
}

func TestRejectedResignationAllowsNewRequest(t *testing.T) {
	f := newFixture(t)
	if _, appErr := f.service().ReviewExit(context.Background(), f.orgID, f.employeeID, f.exitID, request.ReviewExitRequest{Decision: "REJECTED"}, audit.RecordInput{}); appErr != nil {
		t.Fatalf("reject: %+v", appErr)
	}
	if got := f.status(t); got != "REJECTED" {
		t.Errorf("status = %s, want REJECTED", got)
	}
	f.resign(t)
}

func TestReviewExitOnlyAcceptsRequestedRecords(t *testing.T) {
	for _, status := range []string{"APPROVED", "REJECTED", "RECORDED"} {
		t.Run(status, func(t *testing.T) {
			f := newFixture(t)
			testdb.Exec(t, f.db, `UPDATE employee_exit_records SET decision_status = ? WHERE id = ?`, status, f.exitID)

			_, appErr := f.service().ReviewExit(context.Background(), f.orgID, f.employeeID, f.exitID, request.ReviewExitRequest{Decision: "APPROVED"}, audit.RecordInput{})

			assertStatus(t, appErr, http.StatusConflict)
			if got := f.status(t); got != status {
				t.Errorf("status changed to %s", got)
			}
		})
	}
}

func TestReviewExitReturnsNotFoundOutsideEmployeeOrOrganization(t *testing.T) {
	f := newFixture(t)
	colleague := testdb.Employee(t, f.db, f.orgID)
	approve := request.ReviewExitRequest{Decision: "APPROVED"}

	_, otherEmployee := f.service().ReviewExit(context.Background(), f.orgID, colleague, f.exitID, approve, audit.RecordInput{})
	_, otherOrg := f.service().ReviewExit(context.Background(), testdb.Org(t, f.db), f.employeeID, f.exitID, approve, audit.RecordInput{})

	assertStatus(t, otherEmployee, http.StatusNotFound)
	assertStatus(t, otherOrg, http.StatusNotFound)
	if got := f.status(t); got != "REQUESTED" {
		t.Errorf("status = %s, want REQUESTED", got)
	}
}

// staleRepo answers FindExitRecord with a copy loaded before another review committed.
type staleRepo struct {
	repository.Repository
	stale models.EmployeeExitRecord
}

func (r *staleRepo) FindExitRecord(context.Context, string, string, string) (*models.EmployeeExitRecord, error) {
	cp := r.stale
	return &cp, nil
}

func TestSimultaneousExitReviewsKeepFirstDecision(t *testing.T) {
	f := newFixture(t)
	repo := repository.New(f.db)
	rec, err := repo.FindExitRecord(context.Background(), f.orgID, f.employeeID, f.exitID)
	if err != nil {
		t.Fatalf("load exit record: %v", err)
	}
	second := service.New(&staleRepo{Repository: repo, stale: *rec}, f.recorder)
	if _, appErr := f.service().ReviewExit(context.Background(), f.orgID, f.employeeID, f.exitID, request.ReviewExitRequest{Decision: "REJECTED"}, audit.RecordInput{}); appErr != nil {
		t.Fatalf("first review: %+v", appErr)
	}

	_, appErr := second.ReviewExit(context.Background(), f.orgID, f.employeeID, f.exitID, request.ReviewExitRequest{Decision: "APPROVED"}, audit.RecordInput{})

	assertStatus(t, appErr, http.StatusConflict)
	if got := f.status(t); got != "REJECTED" {
		t.Errorf("status = %s, want REJECTED", got)
	}
}
