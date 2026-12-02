package service_test

import (
	"context"
	"testing"

	"hrgo/backend/internal/modules/control/setting/models"
	"hrgo/backend/internal/modules/control/setting/request"
	"hrgo/backend/internal/modules/control/setting/service"
	"hrgo/backend/internal/shared/audit"
)

type fakeSettingRepo struct {
	saved []models.PlatformSetting
}

func (f *fakeSettingRepo) List(_ context.Context, _ request.ListSettingsQuery) ([]models.PlatformSetting, int64, error) {
	return f.saved, int64(len(f.saved)), nil
}
func (f *fakeSettingRepo) FindByKey(_ context.Context, _ string) (*models.PlatformSetting, error) {
	return nil, nil
}
func (f *fakeSettingRepo) UpsertBatch(_ context.Context, items []models.PlatformSetting) ([]models.PlatformSetting, error) {
	f.saved = items
	return items, nil
}

type fakeAuditRecorder struct {
	entries []audit.RecordInput
}

func (a *fakeAuditRecorder) Record(_ context.Context, in audit.RecordInput) error {
	a.entries = append(a.entries, in)
	return nil
}

func TestPlatformSettingsUpsertAuditsChanges(t *testing.T) {
	repo := &fakeSettingRepo{}
	aud := &fakeAuditRecorder{}
	svc := service.New(repo, aud)

	items, err := svc.Upsert(context.Background(), "admin-1", "127.0.0.1", "test-agent", request.UpsertSettingsRequest{
		Settings: []request.UpsertSettingItem{
			{Key: "maintenance_mode", Value: "false"},
			{Key: "default_session_ttl_hours", Value: "24"},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %+v", err)
	}
	if len(items) != 2 || len(aud.entries) != 1 {
		t.Fatalf("expected 2 saved settings and 1 audit entry, got items=%d audits=%d", len(items), len(aud.entries))
	}
}
