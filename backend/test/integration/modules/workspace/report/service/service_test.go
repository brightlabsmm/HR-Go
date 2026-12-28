package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/report/repository"
	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/modules/workspace/report/service"
	"hrgo/backend/test/integration/testdb"

	"gorm.io/gorm"
)

func newForm(t *testing.T, db *gorm.DB, defID, label string) string {
	t.Helper()
	formID := testdb.Insert(t, db, `INSERT INTO report_forms (report_definition_id, form_name) VALUES (?, 'Form') RETURNING id`, defID)
	testdb.Exec(t, db, `INSERT INTO report_form_fields (report_form_id, field_name, field_label, data_type, display_order)
		VALUES (?, 'employeeCode', ?, 'STRING', 1)`, formID, label)
	return formID
}

func newDefinition(t *testing.T, db *gorm.DB, orgID string) string {
	t.Helper()
	return testdb.Insert(t, db, `INSERT INTO report_definitions (organization_id, report_code, report_name, report_type, source_type, is_system_default)
		VALUES (?, ?, 'Custom', 'ORGANIZATION', 'EMPLOYEES', FALSE) RETURNING id`, orgID, testdb.Code("RPT"))
}

func TestFormsOnSystemDefinitionsAreReadOnly(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	defID := testdb.Value[string](t, db, `SELECT id FROM report_definitions WHERE report_code = 'ORG_EMPLOYEE_REPORT' AND organization_id IS NULL`)
	formID := newForm(t, db, defID, "Shared")
	svc := service.New(repository.New(db))
	ctx := context.Background()
	name := "Changed"

	_, createErr := svc.CreateForm(ctx, orgID, defID, request.CreateReportFormRequest{FormName: "Mine"})
	_, updateErr := svc.UpdateForm(ctx, orgID, formID, request.UpdateReportFormRequest{FormName: &name})
	deleteErr := svc.DeleteForm(ctx, orgID, formID)

	if createErr == nil || createErr.Status != http.StatusConflict {
		t.Errorf("create: expected 409, got %+v", createErr)
	}
	if updateErr == nil || updateErr.Status != http.StatusConflict {
		t.Errorf("update: expected 409, got %+v", updateErr)
	}
	if deleteErr == nil || deleteErr.Status != http.StatusConflict {
		t.Errorf("delete: expected 409, got %+v", deleteErr)
	}
	if n := testdb.Value[int](t, db, `SELECT COUNT(*) FROM report_forms WHERE report_definition_id = ? AND deleted_at IS NULL AND form_name = 'Form'`, defID); n != 1 {
		t.Errorf("shared form changed, found %d unchanged rows", n)
	}
}

func TestFormsOnOwnDefinitionsCanBeManaged(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	defID := newDefinition(t, db, orgID)
	svc := service.New(repository.New(db))
	ctx := context.Background()

	form, appErr := svc.CreateForm(ctx, orgID, defID, request.CreateReportFormRequest{FormName: "Mine"})
	if appErr != nil {
		t.Fatalf("create: %+v", appErr)
	}
	name := "Renamed"
	if _, appErr := svc.UpdateForm(ctx, orgID, form.ID, request.UpdateReportFormRequest{FormName: &name}); appErr != nil {
		t.Fatalf("update: %+v", appErr)
	}
	if appErr := svc.DeleteForm(ctx, orgID, form.ID); appErr != nil {
		t.Fatalf("delete: %+v", appErr)
	}
}

func TestReportIgnoresFormOfAnotherOrganization(t *testing.T) {
	db := testdb.Open(t)
	orgID, otherOrg := testdb.Org(t, db), testdb.Org(t, db)
	ownForm := newForm(t, db, newDefinition(t, db, orgID), "Own label")
	otherForm := newForm(t, db, newDefinition(t, db, otherOrg), "Secret label")
	svc := service.New(repository.New(db))

	own, appErr := svc.GenerateBySource(context.Background(), orgID, "", "EMPLOYEES", request.ReportFilterQuery{FormID: ownForm}, false)
	if appErr != nil {
		t.Fatalf("own form: %+v", appErr)
	}
	if len(own.Columns) != 1 || own.Columns[0].Label != "Own label" {
		t.Fatalf("own form was not applied: %+v", own.Columns)
	}

	other, appErr := svc.GenerateBySource(context.Background(), orgID, "", "EMPLOYEES", request.ReportFilterQuery{FormID: otherForm}, false)
	if appErr != nil {
		t.Fatalf("other form: %+v", appErr)
	}
	if len(other.Columns) <= 1 {
		t.Fatalf("another organization's form was applied: %+v", other.Columns)
	}
}
