package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/workflow/models"
	"hrgo/backend/internal/modules/workspace/workflow/repository"
	"hrgo/backend/internal/modules/workspace/workflow/request"
	"hrgo/backend/internal/modules/workspace/workflow/response"
	apperrors "hrgo/backend/internal/shared/errors"
)

type Service interface {
	List(ctx context.Context, orgID string, q request.ListWorkflowsQuery) ([]response.WorkflowResponse, int64, *apperrors.Error)
	GetByID(ctx context.Context, orgID, id string) (*response.WorkflowResponse, *apperrors.Error)
	Create(ctx context.Context, orgID string, req request.CreateWorkflowRequest) (*response.WorkflowResponse, *apperrors.Error)
	Update(ctx context.Context, orgID, id string, req request.UpdateWorkflowRequest) (*response.WorkflowResponse, *apperrors.Error)
	Delete(ctx context.Context, orgID, id string) *apperrors.Error
}

type svc struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &svc{repo: repo}
}

func (s *svc) List(ctx context.Context, orgID string, q request.ListWorkflowsQuery) ([]response.WorkflowResponse, int64, *apperrors.Error) {
	rows, total, err := s.repo.List(ctx, orgID, q)
	if err != nil {
		return nil, 0, apperrors.Internal()
	}
	out := make([]response.WorkflowResponse, 0, len(rows))
	for _, r := range rows {
		out = append(out, toResp(r))
	}
	return out, total, nil
}

func (s *svc) GetByID(ctx context.Context, orgID, id string) (*response.WorkflowResponse, *apperrors.Error) {
	wf, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Approval workflow not found.")
		}
		return nil, apperrors.Internal()
	}
	res := toResp(*wf)
	return &res, nil
}

func (s *svc) Create(ctx context.Context, orgID string, req request.CreateWorkflowRequest) (*response.WorkflowResponse, *apperrors.Error) {
	moduleType := strings.ToUpper(strings.TrimSpace(req.ModuleType))
	if moduleType != "OVERTIME" && moduleType != "LEAVE" && moduleType != "ATTENDANCE_CORRECTION" {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "moduleType", Message: "moduleType must be OVERTIME, LEAVE, or ATTENDANCE_CORRECTION."}})
	}
	steps, roleIDs, appErr := buildSteps(req.Steps)
	if appErr != nil {
		return nil, appErr
	}
	ok, err := s.repo.ValidateRoleIDs(ctx, orgID, roleIDs)
	if err != nil {
		return nil, apperrors.Internal()
	}
	if !ok {
		return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "steps", Message: "One or more approver roles were not found in this organization."}})
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	now := time.Now().UTC()
	wf := &models.ApprovalWorkflow{
		OrganizationID: orgID,
		WorkflowName:   strings.TrimSpace(req.WorkflowName),
		ModuleType:     strings.ToUpper(strings.TrimSpace(req.ModuleType)),
		IsActive:       isActive,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateWithSteps(ctx, wf, steps); err != nil {
		return nil, apperrors.Internal()
	}

	loaded, err := s.repo.FindByID(ctx, orgID, wf.ID)
	if err != nil {
		wf.Steps = steps
		res := toResp(*wf)
		return &res, nil
	}
	res := toResp(*loaded)
	return &res, nil
}

func (s *svc) Update(ctx context.Context, orgID, id string, req request.UpdateWorkflowRequest) (*response.WorkflowResponse, *apperrors.Error) {
	wf, err := s.repo.FindByID(ctx, orgID, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, apperrors.NotFound("Approval workflow not found.")
		}
		return nil, apperrors.Internal()
	}

	if req.WorkflowName != nil && strings.TrimSpace(*req.WorkflowName) != "" {
		wf.WorkflowName = strings.TrimSpace(*req.WorkflowName)
	}
	if req.IsActive != nil {
		wf.IsActive = *req.IsActive
	}
	wf.UpdatedAt = time.Now().UTC()

	var steps []models.ApprovalWorkflowStep
	replaceSteps := len(req.Steps) > 0
	if replaceSteps {
		var roleIDs []string
		var appErr *apperrors.Error
		steps, roleIDs, appErr = buildSteps(req.Steps)
		if appErr != nil {
			return nil, appErr
		}
		ok, vErr := s.repo.ValidateRoleIDs(ctx, orgID, roleIDs)
		if vErr != nil {
			return nil, apperrors.Internal()
		}
		if !ok {
			return nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "steps", Message: "One or more approver roles were not found in this organization."}})
		}
	}

	if err := s.repo.UpdateWithSteps(ctx, wf, steps, replaceSteps); err != nil {
		return nil, apperrors.Internal()
	}
	loaded, err := s.repo.FindByID(ctx, orgID, wf.ID)
	if err != nil {
		if replaceSteps {
			wf.Steps = steps
		}
		res := toResp(*wf)
		return &res, nil
	}
	res := toResp(*loaded)
	return &res, nil
}

func (s *svc) Delete(ctx context.Context, orgID, id string) *apperrors.Error {
	if _, err := s.repo.FindByID(ctx, orgID, id); err != nil {
		if err == gorm.ErrRecordNotFound {
			return apperrors.NotFound("Approval workflow not found.")
		}
		return apperrors.Internal()
	}
	if err := s.repo.SoftDelete(ctx, orgID, id); err != nil {
		return apperrors.Internal()
	}
	return nil
}

func buildSteps(inputs []request.WorkflowStepInput) ([]models.ApprovalWorkflowStep, []string, *apperrors.Error) {
	seenOrders := make(map[int]bool, len(inputs))
	now := time.Now().UTC()
	steps := make([]models.ApprovalWorkflowStep, 0, len(inputs))
	roleIDs := make([]string, 0, len(inputs))

	for _, in := range inputs {
		if seenOrders[in.StepOrder] {
			return nil, nil, apperrors.ValidationFailed([]apperrors.FieldIssue{{Field: "steps", Message: "Duplicate stepOrder values are not allowed."}})
		}
		seenOrders[in.StepOrder] = true
		appType := strings.ToUpper(strings.TrimSpace(in.ApprovalType))
		if appType == "" {
			appType = "ANY"
		}
		reqd := true
		if in.IsRequired != nil {
			reqd = *in.IsRequired
		}
		steps = append(steps, models.ApprovalWorkflowStep{
			StepOrder:      in.StepOrder,
			ApproverRoleID: strings.TrimSpace(in.ApproverRoleID),
			ApprovalType:   appType,
			IsRequired:     reqd,
			CreatedAt:      now,
			UpdatedAt:      now,
		})
		roleIDs = append(roleIDs, strings.TrimSpace(in.ApproverRoleID))
	}
	sort.Slice(steps, func(i, j int) bool { return steps[i].StepOrder < steps[j].StepOrder })
	return steps, roleIDs, nil
}

func toResp(m models.ApprovalWorkflow) response.WorkflowResponse {
	steps := make([]response.WorkflowStepResponse, 0, len(m.Steps))
	for _, st := range m.Steps {
		steps = append(steps, response.WorkflowStepResponse{
			ID:               st.ID,
			StepOrder:        st.StepOrder,
			ApproverRoleID:   st.ApproverRoleID,
			ApproverRoleCode: st.ApproverRoleCode,
			ApproverRoleName: st.ApproverRoleName,
			ApprovalType:     st.ApprovalType,
			IsRequired:       st.IsRequired,
		})
	}
	return response.WorkflowResponse{
		ID:             m.ID,
		OrganizationID: m.OrganizationID,
		WorkflowName:   m.WorkflowName,
		ModuleType:     m.ModuleType,
		IsActive:       m.IsActive,
		Steps:          steps,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}
