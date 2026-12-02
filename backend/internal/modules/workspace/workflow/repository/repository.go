package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/workflow/models"
	"hrgo/backend/internal/modules/workspace/workflow/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	List(ctx context.Context, orgID string, q request.ListWorkflowsQuery) ([]models.ApprovalWorkflow, int64, error)
	FindByID(ctx context.Context, orgID, id string) (*models.ApprovalWorkflow, error)
	CreateWithSteps(ctx context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep) error
	UpdateWithSteps(ctx context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep, replaceSteps bool) error
	SoftDelete(ctx context.Context, orgID, id string) error
	ValidateRoleIDs(ctx context.Context, orgID string, roleIDs []string) (bool, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) List(ctx context.Context, orgID string, q request.ListWorkflowsQuery) ([]models.ApprovalWorkflow, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.ApprovalWorkflow{}).
		Where("organization_id = ? AND deleted_at IS NULL", orgID)

	if q.ModuleType != "" {
		tx = tx.Where("UPPER(module_type) = UPPER(?)", strings.TrimSpace(q.ModuleType))
	}
	if q.IsActive != nil {
		tx = tx.Where("is_active = ?", *q.IsActive)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(workflow_name) LIKE ? OR LOWER(module_type) LIKE ?)", like, like)
	}

	cols := map[string]string{
		"workflowname":  "workflow_name",
		"workflow_name": "workflow_name",
		"name":          "workflow_name",
		"moduletype":    "module_type",
		"module_type":   "module_type",
		"isactive":      "is_active",
		"is_active":     "is_active",
		"createdat":     "created_at",
		"created_at":    "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page <= 0 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	var items []models.ApprovalWorkflow
	if err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}

	if err := r.attachSteps(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repo) FindByID(ctx context.Context, orgID, id string) (*models.ApprovalWorkflow, error) {
	var wf models.ApprovalWorkflow
	if err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Take(&wf).Error; err != nil {
		return nil, err
	}
	slice := []models.ApprovalWorkflow{wf}
	if err := r.attachSteps(ctx, slice); err != nil {
		return nil, err
	}
	return &slice[0], nil
}

func (r *repo) attachSteps(ctx context.Context, workflows []models.ApprovalWorkflow) error {
	if len(workflows) == 0 {
		return nil
	}
	ids := make([]string, 0, len(workflows))
	for _, w := range workflows {
		ids = append(ids, w.ID)
	}
	var steps []models.ApprovalWorkflowStep
	if err := r.db.WithContext(ctx).
		Table("approval_workflow_steps s").
		Select("s.*, r.code AS approver_role_code, r.name AS approver_role_name").
		Joins("LEFT JOIN org_roles r ON r.id = s.approver_role_id").
		Where("s.workflow_id IN ?", ids).
		Order("s.workflow_id ASC, s.step_order ASC").
		Scan(&steps).Error; err != nil {
		return err
	}
	byWF := make(map[string][]models.ApprovalWorkflowStep, len(workflows))
	for _, st := range steps {
		byWF[st.WorkflowID] = append(byWF[st.WorkflowID], st)
	}
	for i := range workflows {
		workflows[i].Steps = byWF[workflows[i].ID]
	}
	return nil
}

func (r *repo) CreateWithSteps(ctx context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(wf).Error; err != nil {
			return err
		}
		for i := range steps {
			steps[i].WorkflowID = wf.ID
			if err := tx.Create(&steps[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repo) UpdateWithSteps(ctx context.Context, wf *models.ApprovalWorkflow, steps []models.ApprovalWorkflowStep, replaceSteps bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(wf).Error; err != nil {
			return err
		}
		if replaceSteps {
			if err := tx.Where("workflow_id = ?", wf.ID).Delete(&models.ApprovalWorkflowStep{}).Error; err != nil {
				return err
			}
			for i := range steps {
				steps[i].WorkflowID = wf.ID
				if err := tx.Create(&steps[i]).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repo) SoftDelete(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.ApprovalWorkflow{}).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Updates(map[string]any{"deleted_at": now, "is_active": false, "updated_at": now}).Error
}

func (r *repo) ValidateRoleIDs(ctx context.Context, orgID string, roleIDs []string) (bool, error) {
	if len(roleIDs) == 0 {
		return true, nil
	}
	unique := make(map[string]struct{}, len(roleIDs))
	dedup := make([]string, 0, len(roleIDs))
	for _, id := range roleIDs {
		if _, exists := unique[id]; !exists {
			unique[id] = struct{}{}
			dedup = append(dedup, id)
		}
	}
	var count int64
	err := r.db.WithContext(ctx).
		Table("org_roles").
		Where("id IN ? AND (organization_id IS NULL OR organization_id = ?)", dedup, orgID).
		Count(&count).Error
	return int(count) == len(dedup), err
}
