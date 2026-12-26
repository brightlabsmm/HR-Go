package service_test

import (
	"context"
	"testing"

	"hrgo/backend/internal/modules/workspace/kpi/models"
	"hrgo/backend/internal/modules/workspace/kpi/request"
	"hrgo/backend/internal/modules/workspace/kpi/service"
)

type fakeKPIRepo struct {
	empValid bool
	rec      *models.KPIRecord
}

func (f *fakeKPIRepo) ValidateEmployee(_ context.Context, _, _ string) (bool, error) {
	return f.empValid, nil
}
func (f *fakeKPIRepo) List(_ context.Context, _ string, _ request.ListKPIQuery) ([]models.KPIRecord, int64, error) {
	if f.rec == nil {
		return nil, 0, nil
	}
	return []models.KPIRecord{*f.rec}, 1, nil
}
func (f *fakeKPIRepo) FindByID(_ context.Context, _, _ string) (*models.KPIRecord, error) {
	return f.rec, nil
}
func (f *fakeKPIRepo) Create(_ context.Context, rec *models.KPIRecord) error {
	rec.ID = "kpi-1"
	f.rec = rec
	return nil
}
func (f *fakeKPIRepo) Update(_ context.Context, rec *models.KPIRecord) error {
	f.rec = rec
	return nil
}
func (f *fakeKPIRepo) SoftDelete(_ context.Context, _, _ string) error { return nil }

func TestKPICreateAndUpdate(t *testing.T) {
	repo := &fakeKPIRepo{empValid: true}
	svc := service.New(repo)

	created, err := svc.Create(context.Background(), "org-1", "acc-1", request.CreateKPIRequest{
		EmployeeID:     "emp-1",
		KPIName:        "Q4 Delivery Quality",
		Score:          92.5,
		EvaluationDate: "2026-12-01",
	})
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if created.Score != 92.5 || created.EvaluationDate != "2026-12-01" {
		t.Fatalf("unexpected created KPI: %+v", created)
	}

	newScore := 95.0
	updated, err := svc.Update(context.Background(), "org-1", "kpi-1", request.UpdateKPIRequest{Score: &newScore})
	if err != nil {
		t.Fatalf("unexpected update error: %+v", err)
	}
	if updated.Score != 95.0 {
		t.Fatalf("expected updated score 95.0, got %v", updated.Score)
	}
}
