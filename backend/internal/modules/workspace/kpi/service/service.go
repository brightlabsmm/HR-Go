package service

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/kpi/models"
	"hrgo/backend/internal/modules/workspace/kpi/repository"
	"hrgo/backend/internal/modules/workspace/kpi/request"
	"hrgo/backend/internal/modules/workspace/kpi/response"
	apperrors "hrgo/backend/internal/shared/errors"
)

type Service interface {
	List(ctx context.Context, orgID string, q request.ListKPIQuery) ([]response.KPIRecordResponse, int64, *apperrors.Error)
	GetByID(ctx context.Context, orgID, id string) (*response.KPIRecordResponse, *apperrors.Error)
	Create(ctx context.Context, orgID, actorAccountID string, req request.CreateKPIRequest) (*response.KPIRecordResponse, *apperrors.Error)
	Update(ctx context.Context, orgID, id string, req request.UpdateKPIRequest) (*response.KPIRecordResponse, *apperrors.Error)
	Delete(ctx context.Context, orgID, id string) *apperrors.Error
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) List(ctx context.Context, orgID string, q request.ListKPIQuery) ([]response.KPIRecordResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.List(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.KPIRecordResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResp(r))
	}
	return out, total, nil
}

func (s *svc) GetByID(ctx context.Context, orgID, id string) (*response.KPIRecordResponse, *apperrors.Error) {
	row, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("KPI record not found.")
		}
		return nil, apperrors.Internal()
	}
	res := toResp(*row)
	return &res, nil
}

func (s *svc) Create(ctx context.Context, orgID, actorAccountID string, req request.CreateKPIRequest) (*response.KPIRecordResponse, *apperrors.Error) {
	ok, err := s.repo.ValidateEmployee(ctx, orgID, req.EmployeeID)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.NotFound("Employee not found in organization.")
	}
	evalDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.EvaluationDate))
	if err != nil {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "evaluationDate", Message: "evaluationDate must be YYYY-MM-DD."}})
	}

	var actorPtr *string
	if actorAccountID != "" {
		actorPtr = &actorAccountID
	}
	now := time.Now().UTC()
	rec := &models.KPIRecord{
		OrganizationID:       orgID,
		EmployeeID:           req.EmployeeID,
		KPIName:              strings.TrimSpace(req.KPIName),
		Score:                req.Score,
		EvaluationDate:       evalDate,
		EvaluatedByAccountID: actorPtr,
		Notes:                req.Notes,
		CreatedAt:            now,
		UpdatedAt:            now,
	}
	if err := s.repo.Create(ctx, rec); err != nil {
		return nil, apperrors.Internal()
	}
	created, err := s.repo.FindByID(ctx, orgID, rec.ID)
	if err != nil {
		res := toResp(*rec)
		return &res, nil
	}
	res := toResp(*created)
	return &res, nil
}

func (s *svc) Update(ctx context.Context, orgID, id string, req request.UpdateKPIRequest) (*response.KPIRecordResponse, *apperrors.Error) {
	rec, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("KPI record not found.")
		}
		return nil, apperrors.Internal()
	}
	if req.KPIName != nil && strings.TrimSpace(*req.KPIName) != "" {
		rec.KPIName = strings.TrimSpace(*req.KPIName)
	}
	if req.Score != nil {
		if *req.Score < 0 || *req.Score > 1000 {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "score", Message: "score must be between 0 and 1000."}})
		}
		rec.Score = *req.Score
	}
	if req.EvaluationDate != nil && strings.TrimSpace(*req.EvaluationDate) != "" {
		evalDate, parseErr := time.Parse("2006-01-02", strings.TrimSpace(*req.EvaluationDate))
		if parseErr != nil {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "evaluationDate", Message: "evaluationDate must be YYYY-MM-DD."}})
		}
		rec.EvaluationDate = evalDate
	}
	if req.Notes != nil {
		rec.Notes = req.Notes
	}
	rec.UpdatedAt = time.Now().UTC()

	if err := s.repo.Update(ctx, rec); err != nil {
		return nil, apperrors.Internal()
	}
	res := toResp(*rec)
	return &res, nil
}

func (s *svc) Delete(ctx context.Context, orgID, id string) *apperrors.Error {
	if err := s.repo.SoftDelete(ctx, orgID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("KPI record not found.")
		}
		return apperrors.Internal()
	}
	return nil
}

func toResp(m models.KPIRecord) response.KPIRecordResponse {
	return response.KPIRecordResponse{
		ID:                   m.ID,
		OrganizationID:       m.OrganizationID,
		EmployeeID:           m.EmployeeID,
		EmployeeCode:         m.EmployeeCode,
		EmployeeName:         m.EmployeeName,
		KPIName:              m.KPIName,
		Score:                m.Score,
		EvaluationDate:       m.EvaluationDate.Format("2006-01-02"),
		EvaluatedByAccountID: m.EvaluatedByAccountID,
		EvaluatedByName:      m.EvaluatedByName,
		Notes:                m.Notes,
		CreatedAt:            m.CreatedAt,
		UpdatedAt:            m.UpdatedAt,
	}
}
