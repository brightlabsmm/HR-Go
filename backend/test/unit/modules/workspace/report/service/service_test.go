package service_test

import (
	"context"
	"testing"
	"time"

	"hrgo/backend/internal/modules/workspace/report/models"
	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/modules/workspace/report/service"
)

type fakeWSReportRepo struct {
	def    *models.ReportDefinition
	fields []models.ReportFormField
	runs   []models.ReportRun
}

func (f *fakeWSReportRepo) ListDefinitions(_ context.Context, _ string, _ request.ListReportDefinitionsQuery) ([]models.ReportDefinition, int64, error) {
	if f.def == nil {
		return nil, 0, nil
	}
	return []models.ReportDefinition{*f.def}, 1, nil
}
func (f *fakeWSReportRepo) FindDefinitionByID(_ context.Context, _, _ string) (*models.ReportDefinition, error) {
	return f.def, nil
}
func (f *fakeWSReportRepo) FindDefinitionByCode(_ context.Context, _, _ string) (*models.ReportDefinition, error) {
	return f.def, nil
}
func (f *fakeWSReportRepo) CreateDefinition(_ context.Context, d *models.ReportDefinition) error {
	d.ID = "def-1"
	f.def = d
	return nil
}
func (f *fakeWSReportRepo) UpdateDefinition(_ context.Context, d *models.ReportDefinition) error {
	f.def = d
	return nil
}
func (f *fakeWSReportRepo) SoftDeleteDefinition(_ context.Context, _, _ string) error { return nil }
func (f *fakeWSReportRepo) ListFormsByDefinition(_ context.Context, _ string) ([]models.ReportForm, error) {
	return nil, nil
}
func (f *fakeWSReportRepo) ListFieldsByForm(_ context.Context, _ string) ([]models.ReportFormField, error) {
	return f.fields, nil
}
func (f *fakeWSReportRepo) ListFieldsByVisibleForm(_ context.Context, _, _ string) ([]models.ReportFormField, error) {
	return f.fields, nil
}
func (f *fakeWSReportRepo) FindFormByID(_ context.Context, _, _ string) (*models.ReportForm, *models.ReportDefinition, error) {
	return nil, nil, nil
}
func (f *fakeWSReportRepo) CreateFormWithFields(_ context.Context, _ *models.ReportForm, _ []models.ReportFormField) error {
	return nil
}
func (f *fakeWSReportRepo) UpdateFormWithFields(_ context.Context, _ *models.ReportForm, _ []models.ReportFormField, _ bool) error {
	return nil
}
func (f *fakeWSReportRepo) SoftDeleteForm(_ context.Context, _ string) error { return nil }
func (f *fakeWSReportRepo) CreateRun(_ context.Context, run *models.ReportRun) error {
	run.ID = "run-ws-1"
	f.runs = append(f.runs, *run)
	return nil
}
func (f *fakeWSReportRepo) ListRuns(_ context.Context, _ string, _ request.ListReportRunsQuery) ([]models.ReportRun, int64, error) {
	return f.runs, int64(len(f.runs)), nil
}
func (f *fakeWSReportRepo) FindRunByID(_ context.Context, _, _ string) (*models.ReportRun, error) {
	return &f.runs[0], nil
}
func (f *fakeWSReportRepo) QueryEmployeeReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.EmployeeReportRow, error) {
	return []models.EmployeeReportRow{
		{EmployeeID: "e1", EmployeeCode: "EMP-001", EmployeeName: "Aung Kyaw", BranchName: "HQ", DepartmentName: "Engineering", EmploymentStatus: "ACTIVE"},
	}, nil
}
func (f *fakeWSReportRepo) QueryAttendanceReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.AttendanceReportRow, error) {
	return []models.AttendanceReportRow{
		{RecordID: "a1", EmployeeCode: "EMP-001", AttendanceDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), AttendanceStatus: "PRESENT", WorkedMinutes: 480},
	}, nil
}
func (f *fakeWSReportRepo) QueryOvertimeReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.OvertimeReportRow, error) {
	return nil, nil
}
func (f *fakeWSReportRepo) QueryLeaveReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.LeaveReportRow, error) {
	return nil, nil
}
func (f *fakeWSReportRepo) QueryShiftReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.ShiftReportRow, error) {
	return nil, nil
}
func (f *fakeWSReportRepo) QueryHolidayReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.HolidayReportRow, error) {
	return []models.HolidayReportRow{
		{HolidayID: "h1", HolidayName: "Union Day", StartDate: time.Date(2026, 2, 12, 0, 0, 0, 0, time.UTC), EndDate: time.Date(2026, 2, 12, 0, 0, 0, 0, time.UTC), HolidayType: "PUBLIC", IsPaid: true},
	}, nil
}
func (f *fakeWSReportRepo) QueryBranchReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.BranchReportRow, error) {
	return []models.BranchReportRow{
		{BranchID: "b1", BranchCode: "HQ", BranchName: "Yangon HQ", Status: "ACTIVE", EmployeeCount: 12},
	}, nil
}
func (f *fakeWSReportRepo) QueryDepartmentReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.DepartmentReportRow, error) {
	return []models.DepartmentReportRow{
		{DepartmentID: "d1", DepartmentCode: "ENG", DepartmentName: "Engineering", BranchName: "Yangon HQ", Status: "ACTIVE", EmployeeCount: 8},
	}, nil
}
func (f *fakeWSReportRepo) QueryExitReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.ExitReportRow, error) {
	return []models.ExitReportRow{
		{ExitID: "ex1", EmployeeID: "e1", EmployeeCode: "EMP-001", EmployeeName: "Aung Kyaw", ExitType: "RESIGNATION", EffectiveDate: time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC), DecisionStatus: "APPROVED"},
	}, nil
}
func (f *fakeWSReportRepo) QueryKPIReport(_ context.Context, _ string, _ request.ReportFilterQuery) ([]models.KPIReportRow, error) {
	return []models.KPIReportRow{
		{KPIID: "k1", EmployeeID: "e1", EmployeeCode: "EMP-001", EmployeeName: "Aung Kyaw", KPIName: "Delivery", Score: 92.5, EvaluationDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
	}, nil
}
func (f *fakeWSReportRepo) QueryMobileAttendanceTotals(_ context.Context, _, _, _, _ string) (models.MobileAttendanceTotals, error) {
	return models.MobileAttendanceTotals{TotalDays: 20, PresentDays: 19, WorkedMinutes: 9120}, nil
}
func (f *fakeWSReportRepo) QueryMobileOvertimeTotals(_ context.Context, _, _, _, _ string) (models.MobileOvertimeTotals, error) {
	return models.MobileOvertimeTotals{TotalRequests: 2, ApprovedCount: 1, ApprovedMinutes: 120}, nil
}
func (f *fakeWSReportRepo) QueryMobileLeaveSummary(_ context.Context, _, _ string, _ int) ([]models.MobileLeaveSummaryItem, error) {
	return []models.MobileLeaveSummaryItem{{LeaveTypeCode: "ANNUAL", LeaveTypeName: "Annual Leave", AllocatedDays: 10, RemainingDays: 8}}, nil
}

func TestWorkspaceReportGenerationAndGuards(t *testing.T) {
	repo := &fakeWSReportRepo{
		def: &models.ReportDefinition{
			ID:              "def-sys-emp",
			ReportCode:      "ORG_EMPLOYEE_REPORT",
			ReportName:      "Employee Report",
			SourceType:      "EMPLOYEES",
			IsSystemDefault: true,
		},
	}
	svc := service.New(repo)

	// Cannot update system default definition
	newName := "Hacked"
	_, updateErr := svc.UpdateDefinition(context.Background(), "org-1", "def-sys-emp", request.UpdateReportDefinitionRequest{ReportName: &newName})
	if updateErr == nil || updateErr.Status != 409 {
		t.Fatalf("expected 409 modifying system default definition, got %+v", updateErr)
	}

	// Employee report generation & run tracking
	rep, err := svc.GenerateBySource(context.Background(), "org-1", "acc-1", "EMPLOYEES", request.ReportFilterQuery{}, true)
	if err != nil {
		t.Fatalf("unexpected employee report error: %+v", err)
	}
	if rep.TotalRows != 1 || rep.Summary["totalEmployees"] != 1 || rep.RunID != "run-ws-1" {
		t.Fatalf("unexpected employee report output: %+v", rep)
	}

	// Mobile self-service summary
	mob, err := svc.MobileSummary(context.Background(), "org-1", "emp-1", request.MobileSummaryQuery{Year: 2026})
	if err != nil {
		t.Fatalf("unexpected mobile summary error: %+v", err)
	}
	if mob.Attendance["presentDays"] != 19 || mob.Overtime["approvedMinutes"] != 120 || len(mob.Leave) != 1 {
		t.Fatalf("unexpected mobile summary: %+v", mob)
	}

	for _, src := range []string{"BRANCHES", "DEPARTMENTS", "EXITS", "KPIS"} {
		r, rErr := svc.GenerateBySource(context.Background(), "org-1", "acc-1", src, request.ReportFilterQuery{}, false)
		if rErr != nil || r.TotalRows != 1 {
			t.Fatalf("expected source %s to generate 1 row, got err=%+v res=%+v", src, rErr, r)
		}
	}

	repo.fields = []models.ReportFormField{
		{FieldName: "employeeCode", FieldLabel: "Code", DisplayOrder: 1},
		{FieldName: "score", FieldLabel: "Rating", DisplayOrder: 2},
	}
	projRep, projErr := svc.GenerateBySource(context.Background(), "org-1", "acc-1", "KPIS", request.ReportFilterQuery{FormID: "form-kpi-1"}, false)
	if projErr != nil || len(projRep.Columns) != 2 || projRep.Columns[1].Label != "Rating" {
		t.Fatalf("expected form projection on KPIS report, got err=%+v cols=%+v", projErr, projRep.Columns)
	}
}
