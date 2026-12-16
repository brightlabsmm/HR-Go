package service_test

import (
	"context"
	"testing"
	"time"

	"hrgo/backend/internal/modules/control/report/models"
	"hrgo/backend/internal/modules/control/report/request"
	"hrgo/backend/internal/modules/control/report/service"
)

type fakeCtrlReportRepo struct {
	orgs   []models.OrganizationOverviewRow
	emps   []models.PlatformEmployeeReportRow
	fields []models.ReportFormField
	def    *models.ReportDefinition
	runs   []models.ReportRun
}

func (f *fakeCtrlReportRepo) ListDefinitions(_ context.Context, _ request.ListPlatformReportDefinitionsQuery) ([]models.ReportDefinition, int64, error) {
	if f.def == nil {
		return nil, 0, nil
	}
	return []models.ReportDefinition{*f.def}, 1, nil
}
func (f *fakeCtrlReportRepo) FindDefinitionByID(_ context.Context, _ string) (*models.ReportDefinition, error) {
	return f.def, nil
}
func (f *fakeCtrlReportRepo) FindDefinitionByCode(_ context.Context, _ string) (*models.ReportDefinition, error) {
	return f.def, nil
}
func (f *fakeCtrlReportRepo) CreateDefinition(_ context.Context, d *models.ReportDefinition) error {
	d.ID = "def-1"
	f.def = d
	return nil
}
func (f *fakeCtrlReportRepo) UpdateDefinition(_ context.Context, d *models.ReportDefinition) error {
	f.def = d
	return nil
}
func (f *fakeCtrlReportRepo) SoftDeleteDefinition(_ context.Context, _ string) error { return nil }
func (f *fakeCtrlReportRepo) ListFormsByDefinition(_ context.Context, _ string) ([]models.ReportForm, error) {
	return nil, nil
}
func (f *fakeCtrlReportRepo) ListFieldsByForm(_ context.Context, _ string) ([]models.ReportFormField, error) {
	return f.fields, nil
}
func (f *fakeCtrlReportRepo) FindFormByID(_ context.Context, _ string) (*models.ReportForm, *models.ReportDefinition, error) {
	return nil, nil, nil
}
func (f *fakeCtrlReportRepo) CreateFormWithFields(_ context.Context, _ *models.ReportForm, _ []models.ReportFormField) error {
	return nil
}
func (f *fakeCtrlReportRepo) UpdateFormWithFields(_ context.Context, _ *models.ReportForm, _ []models.ReportFormField, _ bool) error {
	return nil
}
func (f *fakeCtrlReportRepo) SoftDeleteForm(_ context.Context, _ string) error { return nil }
func (f *fakeCtrlReportRepo) CreateRun(_ context.Context, run *models.ReportRun) error {
	run.ID = "run-1"
	f.runs = append(f.runs, *run)
	return nil
}
func (f *fakeCtrlReportRepo) ListRuns(_ context.Context, _ request.ListPlatformReportRunsQuery) ([]models.ReportRun, int64, error) {
	return f.runs, int64(len(f.runs)), nil
}
func (f *fakeCtrlReportRepo) FindRunByID(_ context.Context, _ string) (*models.ReportRun, error) {
	return &f.runs[0], nil
}
func (f *fakeCtrlReportRepo) QueryOrganizationOverview(_ context.Context, _ request.OrganizationOverviewFilter) ([]models.OrganizationOverviewRow, error) {
	return f.orgs, nil
}
func (f *fakeCtrlReportRepo) QueryPlatformEmployees(_ context.Context, _ request.OrganizationOverviewFilter) ([]models.PlatformEmployeeReportRow, error) {
	return f.emps, nil
}

func TestPlatformOrganizationOverviewAggregation(t *testing.T) {
	now := time.Now().UTC()
	repo := &fakeCtrlReportRepo{
		def: &models.ReportDefinition{
			ID:              "def-sys-1",
			ReportCode:      "PLATFORM_ORG_OVERVIEW",
			ReportName:      "Organization Overview Report",
			SourceType:      "ORGANIZATIONS",
			IsSystemDefault: true,
		},
		orgs: []models.OrganizationOverviewRow{
			{OrganizationID: "o1", Code: "ACME", DisplayName: "Acme Corp", Status: "ACTIVE", EmployeeCount: 50, ActiveAccountCount: 45, CreatedAt: now},
			{OrganizationID: "o2", Code: "BETA", DisplayName: "Beta Ltd", Status: "SUSPENDED", EmployeeCount: 10, ActiveAccountCount: 0, CreatedAt: now},
		},
	}
	svc := service.New(repo)

	rep, err := svc.OrganizationOverview(context.Background(), "admin-1", request.OrganizationOverviewFilter{}, true)
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if rep.TotalRows != 2 || rep.Summary["totalOrganizations"] != 2 || rep.Summary["activeOrganizations"] != 1 || rep.Summary["suspendedOrganizations"] != 1 || rep.Summary["totalEmployees"] != 60 {
		t.Fatalf("unexpected overview summary: %+v", rep.Summary)
	}
	if rep.RunID != "run-1" {
		t.Fatalf("expected recorded runId=run-1, got %q", rep.RunID)
	}

	headers, rows := svc.ToCSVData(rep)
	if len(headers) != 8 || len(rows) != 2 {
		t.Fatalf("unexpected CSV dimensions: headers=%d rows=%d", len(headers), len(rows))
	}
}

func TestPlatformEmployeeReportAndFormProjection(t *testing.T) {
	repo := &fakeCtrlReportRepo{
		emps: []models.PlatformEmployeeReportRow{
			{EmployeeID: "e1", OrganizationCode: "ACME", OrganizationName: "Acme Corp", EmployeeCode: "EMP-001", EmployeeName: "Aung Kyaw", EmploymentStatus: "ACTIVE"},
		},
		fields: []models.ReportFormField{
			{FieldName: "employeeCode", FieldLabel: "Code", DisplayOrder: 1},
			{FieldName: "organizationCode", FieldLabel: "Tenant", DisplayOrder: 2},
		},
	}
	svc := service.New(repo)
	rep, err := svc.PlatformEmployees(context.Background(), "admin-1", request.OrganizationOverviewFilter{FormID: "form-1"}, false)
	if err != nil {
		t.Fatalf("unexpected platform employee report error: %+v", err)
	}
	if len(rep.Columns) != 2 || rep.Columns[0].Label != "Code" || rep.Columns[1].Key != "organizationCode" {
		t.Fatalf("expected projected columns from form fields, got %+v", rep.Columns)
	}
}
