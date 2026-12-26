package service_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/repository"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	"hrgo/backend/internal/modules/workspace/attendance/service"
	shiftmodels "hrgo/backend/internal/modules/workspace/shift/models"
)

type mockAttendanceRepo struct {
	repository.Repository
	records      []models.AttendanceDay
	punches      []models.AttendancePunch
	corrections  []models.AttendanceCorrection
	approvals    []models.ApprovalRequest
	locks        []models.AttendanceLock
	shift        *shiftmodels.Shift
	shiftErr     error
	timezone     string
	graceMinutes int
	wfSpec       *repository.WorkflowSpec
	targetEmps   []string
	leaveDates   map[string]bool
	holidayDates map[string]bool
}

func (m *mockAttendanceRepo) ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error) {
	return true, nil
}

func (m *mockAttendanceRepo) GetEmployeeBranchID(ctx context.Context, orgID, employeeID string) (*string, error) {
	return nil, nil
}

func (m *mockAttendanceRepo) GetAssignedShift(ctx context.Context, orgID, employeeID string, date time.Time) (*shiftmodels.Shift, error) {
	return m.shift, m.shiftErr
}

func (m *mockAttendanceRepo) FindShiftByID(ctx context.Context, orgID, shiftID string) (*shiftmodels.Shift, error) {
	return m.shift, m.shiftErr
}

func (m *mockAttendanceRepo) GetOrgTimezone(ctx context.Context, orgID string) (string, error) {
	if m.timezone == "" {
		return "UTC", nil
	}
	return m.timezone, nil
}

func (m *mockAttendanceRepo) GetGracePeriodMinutes(ctx context.Context, orgID string) (int, error) {
	if m.graceMinutes <= 0 {
		return 15, nil
	}
	return m.graceMinutes, nil
}

func (m *mockAttendanceRepo) HasApprovedLeave(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error) {
	return m.leaveDates[date.Format("2006-01-02")], nil
}

func (m *mockAttendanceRepo) IsHoliday(ctx context.Context, orgID string, branchID *string, date time.Time) (bool, error) {
	return m.holidayDates[date.Format("2006-01-02")], nil
}

func (m *mockAttendanceRepo) IsDateLocked(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error) {
	dStr := date.Format("2006-01-02")
	for _, l := range m.locks {
		if l.Status == "LOCKED" && dStr >= l.FromDate.Format("2006-01-02") && dStr <= l.ToDate.Format("2006-01-02") {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockAttendanceRepo) CreateLock(ctx context.Context, lock *models.AttendanceLock) error {
	if lock.ID == "" {
		lock.ID = "lock-1"
	}
	m.locks = append(m.locks, *lock)
	return nil
}

func (m *mockAttendanceRepo) FindLockByID(ctx context.Context, orgID, id string) (*models.AttendanceLock, error) {
	for i := range m.locks {
		if m.locks[i].ID == id {
			return &m.locks[i], nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) ReleaseLock(ctx context.Context, orgID, id, releasedBy string, releasedAt time.Time) (*models.AttendanceLock, error) {
	for i := range m.locks {
		if m.locks[i].ID == id {
			m.locks[i].Status = "RELEASED"
			m.locks[i].ReleasedBy = &releasedBy
			m.locks[i].ReleasedAt = &releasedAt
			return &m.locks[i], nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) CreatePunch(ctx context.Context, punch *models.AttendancePunch) error {
	if punch.ID == "" {
		punch.ID = "punch-1"
	}
	m.punches = append(m.punches, *punch)
	return nil
}

func (m *mockAttendanceRepo) LinkPunchesToDay(ctx context.Context, orgID, employeeID string, workDate time.Time, dayID string) error {
	dStr := workDate.Format("2006-01-02")
	for i := range m.punches {
		if m.punches[i].WorkDate.Format("2006-01-02") == dStr && m.punches[i].EmployeeID == employeeID {
			m.punches[i].AttendanceDayID = &dayID
		}
	}
	return nil
}

func (m *mockAttendanceRepo) ListPunchesForDay(ctx context.Context, orgID, employeeID string, workDate time.Time) ([]models.AttendancePunch, error) {
	dStr := workDate.Format("2006-01-02")
	var out []models.AttendancePunch
	for _, p := range m.punches {
		if p.EmployeeID == employeeID && p.WorkDate.Format("2006-01-02") == dStr {
			out = append(out, p)
		}
	}
	return out, nil
}

func (m *mockAttendanceRepo) CanActorApproveStep(_ context.Context, _, _, _ string, _ int) (bool, string, error) {
	return true, "", nil
}

func (m *mockAttendanceRepo) ListTargetEmployeesForRecalc(ctx context.Context, orgID string, employeeID, branchID *string, fromDate, toDate time.Time) ([]string, error) {
	if employeeID != nil && *employeeID != "" {
		return []string{*employeeID}, nil
	}
	if len(m.targetEmps) > 0 {
		return m.targetEmps, nil
	}
	return []string{"emp-1"}, nil
}

func (m *mockAttendanceRepo) SaveDay(ctx context.Context, day *models.AttendanceDay) error {
	if day.ID == "" {
		day.ID = "rec-1"
	}
	dateStr := day.WorkDate.Format("2006-01-02")
	for i := range m.records {
		if m.records[i].EmployeeID == day.EmployeeID && m.records[i].WorkDate.Format("2006-01-02") == dateStr {
			day.ID = m.records[i].ID
			m.records[i] = *day
			return nil
		}
	}
	m.records = append(m.records, *day)
	return nil
}

func (m *mockAttendanceRepo) FindDayByDate(ctx context.Context, orgID, employeeID string, date time.Time) (*models.AttendanceDay, error) {
	dateStr := date.Format("2006-01-02")
	for i := range m.records {
		if m.records[i].EmployeeID == employeeID && m.records[i].WorkDate.Format("2006-01-02") == dateStr {
			return &m.records[i], nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) FindDayByID(ctx context.Context, orgID, id string) (*models.AttendanceDay, error) {
	for i := range m.records {
		if m.records[i].ID == id {
			return &m.records[i], nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) ListDays(ctx context.Context, orgID string, q request.ListAttendanceQuery) ([]models.AttendanceDay, int64, error) {
	return m.records, int64(len(m.records)), nil
}

func (m *mockAttendanceRepo) GetActiveCorrectionWorkflow(ctx context.Context, orgID string) (*repository.WorkflowSpec, error) {
	if m.wfSpec != nil {
		return m.wfSpec, nil
	}
	return &repository.WorkflowSpec{TotalSteps: 1}, nil
}

func (m *mockAttendanceRepo) CreateCorrection(ctx context.Context, corr *models.AttendanceCorrection, approval *models.ApprovalRequest) error {
	if corr.ID == "" {
		corr.ID = "corr-1"
	}
	if approval != nil {
		if approval.ID == "" {
			approval.ID = "appr-1"
		}
		approval.EntityID = corr.ID
		corr.ApprovalRequestID = &approval.ID
		corr.WorkflowID = approval.WorkflowID
		corr.CurrentStepOrder = approval.CurrentStepOrder
		corr.TotalSteps = approval.TotalSteps
		m.approvals = append(m.approvals, *approval)
	}
	m.corrections = append(m.corrections, *corr)
	return nil
}

func (m *mockAttendanceRepo) FindCorrectionByID(ctx context.Context, orgID, id string) (*models.AttendanceCorrection, error) {
	for i := range m.corrections {
		if m.corrections[i].ID == id {
			c := m.corrections[i]
			for _, ar := range m.approvals {
				if ar.EntityID == c.ID {
					c.WorkflowID = ar.WorkflowID
					c.CurrentStepOrder = ar.CurrentStepOrder
					c.TotalSteps = ar.TotalSteps
				}
			}
			return &c, nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) FindApprovalRequestByCorrectionID(ctx context.Context, orgID, corrID string) (*models.ApprovalRequest, error) {
	for i := range m.approvals {
		if m.approvals[i].EntityID == corrID {
			return &m.approvals[i], nil
		}
	}
	return nil, nil
}

func (m *mockAttendanceRepo) AdvanceCorrectionStep(ctx context.Context, orgID, corrID string, nextStep int, notes *string) error {
	for i := range m.approvals {
		if m.approvals[i].EntityID == corrID {
			m.approvals[i].CurrentStepOrder = nextStep
			m.approvals[i].DecisionNotes = notes
		}
	}
	return nil
}

func (m *mockAttendanceRepo) ApproveCorrection(ctx context.Context, corr *models.AttendanceCorrection, day *models.AttendanceDay) error {
	corr.Status = "APPROVED"
	for i := range m.corrections {
		if m.corrections[i].ID == corr.ID {
			m.corrections[i] = *corr
		}
	}
	for i := range m.approvals {
		if m.approvals[i].EntityID == corr.ID {
			m.approvals[i].Status = "APPROVED"
		}
	}
	return m.SaveDay(ctx, day)
}

func (m *mockAttendanceRepo) RejectCorrection(ctx context.Context, corr *models.AttendanceCorrection) error {
	corr.Status = "REJECTED"
	for i := range m.corrections {
		if m.corrections[i].ID == corr.ID {
			m.corrections[i] = *corr
		}
	}
	for i := range m.approvals {
		if m.approvals[i].EntityID == corr.ID {
			m.approvals[i].Status = "REJECTED"
		}
	}
	return nil
}

func TestAttendanceService_CheckInWithExplicitShiftAndTimezone(t *testing.T) {
	shiftID := "00000000-0000-0000-0000-000000000010"
	shift := &shiftmodels.Shift{
		ID:           shiftID,
		ShiftName:    "Morning",
		StartTime:    "09:00",
		EndTime:      "18:00",
		BreakMinutes: 60,
	}
	repo := &mockAttendanceRepo{
		shift:        shift,
		timezone:     "Asia/Yangon",
		graceMinutes: 15,
	}
	svc := service.New(repo)
	ctx := context.Background()

	loc, _ := time.LoadLocation("Asia/Yangon")
	checkInStr := time.Date(2026, 11, 20, 9, 30, 0, 0, loc).UTC().Format(time.RFC3339)
	checkOutStr := time.Date(2026, 11, 20, 18, 0, 0, 0, loc).UTC().Format(time.RFC3339)

	inRes, appErr := svc.CheckIn(ctx, "org-1", request.CheckInRequest{
		EmployeeID:  "emp-1",
		ShiftID:     &shiftID,
		CheckInTime: &checkInStr,
	})
	if appErr != nil {
		t.Fatalf("unexpected error checking in: %v", appErr)
	}
	if inRes.LateMinutes != 30 || inRes.AttendanceStatus != "LATE" {
		t.Errorf("expected 30 late minutes and LATE status, got %d (%s)", inRes.LateMinutes, inRes.AttendanceStatus)
	}
	if len(repo.punches) != 1 || repo.punches[0].PunchType != "CHECK_IN" {
		t.Errorf("expected 1 CHECK_IN punch recorded, got %+v", repo.punches)
	}

	outRes, appErr := svc.CheckOut(ctx, "org-1", request.CheckOutRequest{
		EmployeeID:   "emp-1",
		CheckOutTime: &checkOutStr,
	})
	if appErr != nil {
		t.Fatalf("unexpected error checking out: %v", appErr)
	}
	if outRes.WorkedMinutes != 450 {
		t.Errorf("expected 450 worked minutes after break deduction, got %d", outRes.WorkedMinutes)
	}
	if len(repo.punches) != 2 || repo.punches[1].PunchType != "CHECK_OUT" {
		t.Errorf("expected 2 punches recorded, got %+v", repo.punches)
	}
}

func TestAttendanceService_PartialCorrectionPreservesCheckIn(t *testing.T) {
	loc := time.UTC
	shift := &shiftmodels.Shift{
		ID:           "shift-1",
		ShiftName:    "Morning",
		StartTime:    "09:00",
		EndTime:      "18:00",
		BreakMinutes: 60,
	}
	existingIn := time.Date(2026, 11, 20, 9, 0, 0, 0, loc)
	attDate := time.Date(2026, 11, 20, 0, 0, 0, 0, loc)
	repo := &mockAttendanceRepo{
		shift: shift,
		records: []models.AttendanceDay{
			{
				ID:             "rec-1",
				OrganizationID: "org-1",
				EmployeeID:     "emp-1",
				ShiftID:        &shift.ID,
				WorkDate:       attDate,
				CheckIn:        &existingIn,
			},
		},
	}
	svc := service.New(repo)
	ctx := context.Background()

	reqOut := "2026-11-20T18:00:00Z"
	attID := "rec-1"
	corrRes, appErr := svc.SubmitCorrection(ctx, "org-1", request.CreateCorrectionRequest{
		EmployeeID:        "emp-1",
		AttendanceID:      &attID,
		AttendanceDate:    "2026-11-20",
		RequestedCheckOut: &reqOut,
		Reason:            "Forgot to punch out",
	})
	if appErr != nil {
		t.Fatalf("unexpected error submitting partial correction: %v", appErr)
	}

	if _, appErr := svc.ReviewCorrection(ctx, "org-1", "acc-admin", corrRes.ID, request.ReviewCorrectionRequest{
		Decision: "APPROVED",
	}); appErr != nil {
		t.Fatalf("unexpected error approving correction: %v", appErr)
	}

	if repo.records[0].CheckIn == nil || !repo.records[0].CheckIn.Equal(existingIn) {
		t.Errorf("expected existing check-in %v to be preserved, got %v", existingIn, repo.records[0].CheckIn)
	}
	if repo.records[0].WorkedMinutes != 480 {
		t.Errorf("expected 480 worked minutes (9h - 1h break), got %d", repo.records[0].WorkedMinutes)
	}
}

func TestAttendanceService_LocksBlockMutationsAndRecalculate(t *testing.T) {
	ctx := context.Background()
	shift := &shiftmodels.Shift{
		ID:           "shift-1",
		ShiftName:    "Morning",
		StartTime:    "09:00",
		EndTime:      "18:00",
		BreakMinutes: 60,
	}
	repo := &mockAttendanceRepo{
		shift: shift,
		punches: []models.AttendancePunch{
			{
				OrganizationID: "org-1",
				EmployeeID:     "emp-1",
				PunchType:      "CHECK_IN",
				PunchTime:      time.Date(2026, 11, 21, 9, 0, 0, 0, time.UTC),
				WorkDate:       time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC),
				Source:         "MOBILE",
			},
			{
				OrganizationID: "org-1",
				EmployeeID:     "emp-1",
				PunchType:      "CHECK_OUT",
				PunchTime:      time.Date(2026, 11, 21, 18, 0, 0, 0, time.UTC),
				WorkDate:       time.Date(2026, 11, 21, 0, 0, 0, 0, time.UTC),
				Source:         "MOBILE",
			},
		},
	}
	svc := service.New(repo)

	lockRes, appErr := svc.CreateLock(ctx, "org-1", "acc-admin", request.CreateLockRequest{
		FromDate: "2026-11-20",
		ToDate:   "2026-11-20",
	})
	if appErr != nil || lockRes.Status != "LOCKED" {
		t.Fatalf("expected lock to be created, got res=%+v err=%v", lockRes, appErr)
	}

	lockedIn := "2026-11-20T09:00:00Z"
	_, appErr = svc.CheckIn(ctx, "org-1", request.CheckInRequest{
		EmployeeID:  "emp-1",
		CheckInTime: &lockedIn,
	})
	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for check-in on locked date, got %+v", appErr)
	}

	empID := "emp-1"
	recRes, appErr := svc.Recalculate(ctx, "org-1", request.RecalculateAttendanceRequest{
		FromDate:   "2026-11-20",
		ToDate:     "2026-11-21",
		EmployeeID: &empID,
	})
	if appErr != nil {
		t.Fatalf("recalculate failed: %+v", appErr)
	}
	if recRes.SkippedLocked != 1 || recRes.RecalculatedDays != 1 {
		t.Fatalf("expected skipped=1 recalc=1, got %+v", recRes)
	}

	if _, appErr := svc.ReleaseLock(ctx, "org-1", "acc-admin", lockRes.ID); appErr != nil {
		t.Fatalf("release lock failed: %+v", appErr)
	}
	if _, appErr := svc.CheckIn(ctx, "org-1", request.CheckInRequest{
		EmployeeID:  "emp-1",
		CheckInTime: &lockedIn,
	}); appErr != nil {
		t.Fatalf("expected check-in after unlock to succeed, got %+v", appErr)
	}
}

func TestAttendanceService_MultiStepApprovalRequestForCorrection(t *testing.T) {
	ctx := context.Background()
	wfID := "wf-1"
	repo := &mockAttendanceRepo{
		wfSpec: &repository.WorkflowSpec{WorkflowID: &wfID, TotalSteps: 2},
	}
	svc := service.New(repo)

	reqIn := "2026-11-22T09:00:00Z"
	corr, appErr := svc.SubmitCorrection(ctx, "org-1", request.CreateCorrectionRequest{
		EmployeeID:       "emp-1",
		AttendanceDate:   "2026-11-22",
		RequestedCheckIn: &reqIn,
		Reason:           "Missed morning punch",
	})
	if appErr != nil {
		t.Fatalf("submit failed: %+v", appErr)
	}
	if corr.TotalSteps != 2 || corr.CurrentStepOrder != 1 {
		t.Fatalf("expected step 1 of 2, got %d of %d", corr.CurrentStepOrder, corr.TotalSteps)
	}

	step1, appErr := svc.ReviewCorrection(ctx, "org-1", "mgr-1", corr.ID, request.ReviewCorrectionRequest{
		Decision: "APPROVED",
	})
	if appErr != nil {
		t.Fatalf("step 1 approve failed: %+v", appErr)
	}
	if step1.RequestStatus != "PENDING" || step1.CurrentStepOrder != 2 {
		t.Fatalf("expected PENDING step 2 after first approval, got status=%s step=%d", step1.RequestStatus, step1.CurrentStepOrder)
	}

	step2, appErr := svc.ReviewCorrection(ctx, "org-1", "hr-1", corr.ID, request.ReviewCorrectionRequest{
		Decision: "APPROVED",
	})
	if appErr != nil {
		t.Fatalf("step 2 approve failed: %+v", appErr)
	}
	if step2.RequestStatus != "APPROVED" || len(repo.records) != 1 {
		t.Fatalf("expected APPROVED and 1 attendance day after final step, got status=%s records=%d", step2.RequestStatus, len(repo.records))
	}
}
