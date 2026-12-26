package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/report/models"
	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/modules/workspace/report/service"
)

type systemFormRepo struct{ *fakeWSReportRepo }

func (r systemFormRepo) FindFormByID(context.Context, string, string) (*models.ReportForm, *models.ReportDefinition, error) {
	return &models.ReportForm{ID: "form-1"}, r.def, nil
}

func TestSystemReportFormsCannotBeChanged(t *testing.T) {
	svc := service.New(systemFormRepo{&fakeWSReportRepo{def: &models.ReportDefinition{ID: "def-1", IsSystemDefault: true}}})
	ctx := context.Background()

	_, createErr := svc.CreateForm(ctx, "org-1", "def-1", request.CreateReportFormRequest{FormName: "Mine"})
	_, updateErr := svc.UpdateForm(ctx, "org-1", "form-1", request.UpdateReportFormRequest{})
	deleteErr := svc.DeleteForm(ctx, "org-1", "form-1")

	if createErr == nil || createErr.Status != http.StatusConflict {
		t.Errorf("create: expected 409, got %+v", createErr)
	}
	if updateErr == nil || updateErr.Status != http.StatusConflict {
		t.Errorf("update: expected 409, got %+v", updateErr)
	}
	if deleteErr == nil || deleteErr.Status != http.StatusConflict {
		t.Errorf("delete: expected 409, got %+v", deleteErr)
	}
}
