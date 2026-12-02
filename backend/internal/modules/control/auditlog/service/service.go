package service

import (
	"context"

	"hrgo/backend/internal/modules/control/auditlog/repository"
	"hrgo/backend/internal/modules/control/auditlog/request"
	"hrgo/backend/internal/modules/control/auditlog/response"
	apperrors "hrgo/backend/internal/shared/errors"
)

type Service interface {
	List(ctx context.Context, q request.ListPlatformAuditLogsQuery) ([]response.PlatformAuditLogResponse, int64, *apperrors.Error)
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) List(ctx context.Context, q request.ListPlatformAuditLogsQuery) ([]response.PlatformAuditLogResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.List(ctx, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.PlatformAuditLogResponse, 0, len(rows))
	for _, m := range rows {
		out = append(out, response.PlatformAuditLogResponse{
			ID:               m.ID,
			OrganizationID:   m.OrganizationID,
			OrganizationName: m.OrganizationName,
			ActorID:          m.ActorID,
			ActorName:        m.ActorName,
			ActorCode:        m.ActorCode,
			ActorType:        m.ActorType,
			Action:           m.Action,
			EntityName:       m.EntityName,
			EntityID:         m.EntityID,
			OldValues:        m.OldValues,
			NewValues:        m.NewValues,
			Details:          m.Details,
			ClientIP:         m.ClientIP,
			UserAgent:        m.UserAgent,
			CreatedAt:        m.CreatedAt,
		})
	}
	return out, total, nil
}
