package service

import (
	"context"
	"strings"
	"time"

	"hrgo/backend/internal/modules/control/setting/models"
	"hrgo/backend/internal/modules/control/setting/repository"
	"hrgo/backend/internal/modules/control/setting/request"
	"hrgo/backend/internal/modules/control/setting/response"
	"hrgo/backend/internal/shared/audit"
	apperrors "hrgo/backend/internal/shared/errors"
)

type Service interface {
	List(ctx context.Context, q request.ListSettingsQuery) ([]response.PlatformSettingResponse, int64, *apperrors.Error)
	Upsert(ctx context.Context, actorID, clientIP, userAgent string, req request.UpsertSettingsRequest) ([]response.PlatformSettingResponse, *apperrors.Error)
}

type svc struct {
	repo  repository.Repository
	audit audit.Recorder
}

func New(repo repository.Repository, auditRecorder audit.Recorder) Service {
	return &svc{repo: repo, audit: auditRecorder}
}

func (s *svc) List(ctx context.Context, q request.ListSettingsQuery) ([]response.PlatformSettingResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.PlatformSettingResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResp(r))
	}
	return out, total, nil
}

func (s *svc) Upsert(ctx context.Context, actorID, clientIP, userAgent string, req request.UpsertSettingsRequest) ([]response.PlatformSettingResponse, *apperrors.Error) {
	items := req.Settings
	if len(items) == 0 && strings.TrimSpace(req.Key) != "" {
		items = []request.UpsertSettingItem{{
			Key:         req.Key,
			Value:       req.Value,
			Description: req.Description,
		}}
	}
	if len(items) == 0 {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "settings", Message: "Provide either key/value or a non-empty settings list."}})
	}

	now := time.Now().UTC()
	toSave := make([]models.PlatformSetting, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, it := range items {
		k := strings.TrimSpace(it.Key)
		if k == "" {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "key", Message: "Setting key is required."}})
		}
		if len(k) > 100 {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "key", Message: "Setting key must be at most 100 characters."}})
		}
		if _, dup := seen[k]; dup {
			continue
		}
		seen[k] = struct{}{}
		toSave = append(toSave, models.PlatformSetting{
			SettingKey:   k,
			SettingValue: it.Value,
			Description:  it.Description,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}

	saved, err := s.repo.UpsertBatch(ctx, toSave)
	if err != nil {
		return nil, apperrors.Internal()
	}

	out := make([]response.PlatformSettingResponse, 0, len(saved))
	for _, r := range saved {
		out = append(out, toResp(r))
	}

	if s.audit != nil {
		_ = s.audit.Record(ctx, audit.RecordInput{
			ActorID:    actorID,
			ActorType:  "PLATFORM",
			Action:     "UPDATE",
			EntityName: "platform_settings",
			NewValues:  out,
			ClientIP:   clientIP,
			UserAgent:  userAgent,
		})
	}

	return out, nil
}

func toResp(m models.PlatformSetting) response.PlatformSettingResponse {
	return response.PlatformSettingResponse{
		ID:          m.ID,
		Key:         m.SettingKey,
		Value:       m.SettingValue,
		Description: m.Description,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}
}
