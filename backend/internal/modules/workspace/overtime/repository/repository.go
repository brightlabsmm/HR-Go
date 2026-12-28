package repository

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/overtime/models"
	"hrgo/backend/internal/modules/workspace/overtime/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
	"hrgo/backend/internal/shared/workflowcheck"
)

type CategoryWithRule struct {
	models.OvertimeCategory
	MinMinutes          int             `gorm:"column:min_minutes"`
	MaxDailyMinutes     int             `gorm:"column:max_daily_minutes"`
	RequiresPreApproval bool            `gorm:"column:requires_pre_approval"`
	ApprovalWorkflowID  *string         `gorm:"column:approval_workflow_id"`
	RuleName            *string         `gorm:"column:rule_name"`
	CalculationType     string          `gorm:"column:calculation_type"`
	RuleConfig          json.RawMessage `gorm:"column:rule_config"`
}

type Repository interface {
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	ValidateWorkflow(ctx context.Context, orgID, workflowID string) (bool, error)
	GetWorkflowStepCount(ctx context.Context, orgID, workflowID string) (int, error)
	CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error)

	ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]CategoryWithRule, int64, error)
	FindCategoryByID(ctx context.Context, orgID, id string) (*CategoryWithRule, error)
	CreateCategoryWithRule(ctx context.Context, cat *models.OvertimeCategory, rule *models.OvertimeRule) error
	UpdateCategory(ctx context.Context, cat *models.OvertimeCategory) error
	SoftDeleteCategory(ctx context.Context, orgID, id string) error

	ListRules(ctx context.Context, orgID string, q request.ListOvertimeRulesQuery) ([]models.OvertimeRule, int64, error)
	FindRuleByCategory(ctx context.Context, orgID, categoryID string) (*models.OvertimeRule, error)
	UpsertRule(ctx context.Context, rule *models.OvertimeRule) error

	ListRequests(ctx context.Context, orgID string, q request.ListOvertimeRequestsQuery) ([]models.OvertimeRequest, int64, error)
	FindRequestByID(ctx context.Context, orgID, id string) (*models.OvertimeRequest, error)
	ListApprovalsByRequest(ctx context.Context, orgID, requestID string) ([]models.OvertimeApproval, error)
	CreateRequest(ctx context.Context, req *models.OvertimeRequest) error
	UpdateRequest(ctx context.Context, req *models.OvertimeRequest) error
	CancelRequest(ctx context.Context, orgID, id string) error
	ReviewRequestTx(ctx context.Context, orgID string, ot *models.OvertimeRequest, approval *models.OvertimeApproval, entry *models.OvertimeEntry) error

	ListEntries(ctx context.Context, orgID string, q request.ListOvertimeEntriesQuery) ([]models.OvertimeEntry, int64, error)
	CreateEntry(ctx context.Context, entry *models.OvertimeEntry) error
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("employee_identities").
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", employeeID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repo) ValidateWorkflow(ctx context.Context, orgID, workflowID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("approval_workflows").
		Where("id = ? AND organization_id = ? AND module_type = 'OVERTIME' AND deleted_at IS NULL", workflowID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repo) GetWorkflowStepCount(ctx context.Context, orgID, workflowID string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("approval_workflow_steps s").
		Joins("JOIN approval_workflows w ON w.id = s.workflow_id").
		Where("w.id = ? AND w.organization_id = ? AND w.is_active = TRUE AND w.deleted_at IS NULL", workflowID, orgID).
		Count(&count).Error
	return int(count), err
}

func (r *repo) CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error) {
	return workflowcheck.CheckStepApprover(ctx, r.db, orgID, workflowID, actorAccountID, stepOrder)
}

func (r *repo) ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]CategoryWithRule, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_categories oc").
		Select(`oc.*,
			COALESCE(r.min_minutes, 30) AS min_minutes,
			COALESCE(r.max_daily_minutes, 480) AS max_daily_minutes,
			COALESCE(r.requires_pre_approval, TRUE) AS requires_pre_approval,
			r.approval_workflow_id,
			r.rule_name,
			COALESCE(r.calculation_type, 'HOURLY_MULTIPLIER') AS calculation_type,
			r.rule_config`).
		Joins("LEFT JOIN overtime_rules r ON r.overtime_category_id = oc.id").
		Where("oc.organization_id = ? AND oc.deleted_at IS NULL", orgID)
	if activeOnly {
		tx = tx.Where("oc.status = 'ACTIVE'")
	} else if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(oc.status) = LOWER(?)", status)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(oc.code) LIKE ? OR LOWER(oc.name) LIKE ?)", like, like)
	}

	catCols := map[string]string{
		"code":            "oc.code",
		"name":            "oc.name",
		"ratemultiplier":  "oc.rate_multiplier",
		"multiplier":      "oc.rate_multiplier",
		"status":          "oc.status",
		"minminutes":      "COALESCE(r.min_minutes, 30)",
		"maxdailyminutes": "COALESCE(r.max_daily_minutes, 480)",
		"createdat":       "oc.created_at",
		"created_at":      "oc.created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: catCols})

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

	var items []CategoryWithRule
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      catCols,
		Default:      "oc.name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindCategoryByID(ctx context.Context, orgID, id string) (*CategoryWithRule, error) {
	var item CategoryWithRule
	err := r.db.WithContext(ctx).
		Table("overtime_categories oc").
		Select(`oc.*,
			COALESCE(r.min_minutes, 30) AS min_minutes,
			COALESCE(r.max_daily_minutes, 480) AS max_daily_minutes,
			COALESCE(r.requires_pre_approval, TRUE) AS requires_pre_approval,
			r.approval_workflow_id,
			r.rule_name,
			COALESCE(r.calculation_type, 'HOURLY_MULTIPLIER') AS calculation_type,
			r.rule_config`).
		Joins("LEFT JOIN overtime_rules r ON r.overtime_category_id = oc.id").
		Where("oc.id = ? AND oc.organization_id = ? AND oc.deleted_at IS NULL", id, orgID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) CreateCategoryWithRule(ctx context.Context, cat *models.OvertimeCategory, rule *models.OvertimeRule) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(cat).Error; err != nil {
			return err
		}
		rule.OrganizationID = cat.OrganizationID
		rule.OvertimeCategoryID = cat.ID
		return tx.Create(rule).Error
	})
}

func (r *repo) UpdateCategory(ctx context.Context, cat *models.OvertimeCategory) error {
	return r.db.WithContext(ctx).Save(cat).Error
}

func (r *repo) SoftDeleteCategory(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.OvertimeCategory{}).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Updates(map[string]any{"deleted_at": now, "status": "INACTIVE", "updated_at": now}).Error
}

func (r *repo) ListRules(ctx context.Context, orgID string, q request.ListOvertimeRulesQuery) ([]models.OvertimeRule, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_rules r").
		Select("r.*, oc.code AS category_code, oc.name AS category_name").
		Joins("JOIN overtime_categories oc ON oc.id = r.overtime_category_id").
		Where("r.organization_id = ? AND oc.deleted_at IS NULL", orgID)

	if q.OvertimeCategoryID != "" {
		tx = tx.Where("r.overtime_category_id = ?", q.OvertimeCategoryID)
	}
	if q.IsActive != nil {
		tx = tx.Where("r.is_active = ?", *q.IsActive)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(COALESCE(r.rule_name, '')) LIKE ? OR LOWER(oc.name) LIKE ? OR LOWER(oc.code) LIKE ?)", like, like, like)
	}

	cols := map[string]string{
		"rulename":           "r.rule_name",
		"calculationtype":    "r.calculation_type",
		"overtimecategoryid": "r.overtime_category_id",
		"categoryname":       "oc.name",
		"isactive":           "r.is_active",
		"minminutes":         "r.min_minutes",
		"maxdailyminutes":    "r.max_daily_minutes",
		"createdat":          "r.created_at",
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

	var items []models.OvertimeRule
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "oc.name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindRuleByCategory(ctx context.Context, orgID, categoryID string) (*models.OvertimeRule, error) {
	var rule models.OvertimeRule
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND overtime_category_id = ?", orgID, categoryID).
		Take(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *repo) UpsertRule(ctx context.Context, rule *models.OvertimeRule) error {
	if rule.ID == "" {
		return r.db.WithContext(ctx).Create(rule).Error
	}
	return r.db.WithContext(ctx).Save(rule).Error
}

func (r *repo) ListRequests(ctx context.Context, orgID string, q request.ListOvertimeRequestsQuery) ([]models.OvertimeRequest, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_requests ot").
		Select(`ot.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			oc.code AS category_code,
			oc.name AS category_name,
			oc.rate_multiplier AS multiplier,
			oa.remarks AS decision_notes`).
		Joins("JOIN employee_identities e ON e.id = ot.employee_id").
		Joins("JOIN overtime_categories oc ON oc.id = ot.overtime_category_id").
		Joins("LEFT JOIN LATERAL (SELECT remarks FROM overtime_approvals WHERE overtime_request_id = ot.id ORDER BY decided_at DESC LIMIT 1) oa ON TRUE").
		Where("ot.organization_id = ?", orgID)

	if q.Status != "" {
		tx = tx.Where("LOWER(ot.request_status) = LOWER(?)", q.Status)
	}
	if q.EmployeeID != "" {
		tx = tx.Where("ot.employee_id = ?", q.EmployeeID)
	}
	if q.OvertimeCategoryID != "" {
		tx = tx.Where("ot.overtime_category_id = ?", q.OvertimeCategoryID)
	}
	if q.From != "" {
		tx = tx.Where("ot.work_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("ot.work_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(oc.name) LIKE ? OR LOWER(ot.reason) LIKE ?)",
			like, like, like, like,
		)
	}

	reqCols := map[string]string{
		"employeeid":         "ot.employee_id",
		"employee_id":        "ot.employee_id",
		"employeecode":       "e.employee_code",
		"employeename":       "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"overtimecategoryid": "ot.overtime_category_id",
		"categorycode":       "oc.code",
		"categoryname":       "oc.name",
		"workdate":           "ot.work_date",
		"work_date":          "ot.work_date",
		"requestedminutes":   "ot.requested_minutes",
		"status":             "ot.request_status",
		"requeststatus":      "ot.request_status",
		"createdat":          "ot.created_at",
		"created_at":         "ot.created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: reqCols})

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

	var items []models.OvertimeRequest
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      reqCols,
		Default:      "ot.work_date DESC, ot.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindRequestByID(ctx context.Context, orgID, id string) (*models.OvertimeRequest, error) {
	var item models.OvertimeRequest
	err := r.db.WithContext(ctx).
		Table("overtime_requests ot").
		Select(`ot.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			oc.code AS category_code,
			oc.name AS category_name,
			oc.rate_multiplier AS multiplier,
			oa.remarks AS decision_notes`).
		Joins("JOIN employee_identities e ON e.id = ot.employee_id").
		Joins("JOIN overtime_categories oc ON oc.id = ot.overtime_category_id").
		Joins("LEFT JOIN LATERAL (SELECT remarks FROM overtime_approvals WHERE overtime_request_id = ot.id ORDER BY decided_at DESC LIMIT 1) oa ON TRUE").
		Where("ot.id = ? AND ot.organization_id = ?", id, orgID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) ListApprovalsByRequest(ctx context.Context, orgID, requestID string) ([]models.OvertimeApproval, error) {
	var items []models.OvertimeApproval
	err := r.db.WithContext(ctx).
		Table("overtime_approvals a").
		Select(`a.*, COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), oa.identifier) AS approver_name`).
		Joins("LEFT JOIN organization_accounts oa ON oa.id = a.approver_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("a.organization_id = ? AND a.overtime_request_id = ?", orgID, requestID).
		Order("a.decided_at ASC").
		Scan(&items).Error
	return items, err
}

func (r *repo) CreateRequest(ctx context.Context, req *models.OvertimeRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *repo) UpdateRequest(ctx context.Context, req *models.OvertimeRequest) error {
	return workflowcheck.RequireUpdated(r.db.WithContext(ctx).
		Table("overtime_requests").
		Where("id = ? AND organization_id = ? AND request_status = 'REJECTED'", req.ID, req.OrganizationID).
		Updates(map[string]any{
			"overtime_category_id": req.OvertimeCategoryID,
			"work_date":            req.WorkDate,
			"start_time":           req.StartTime,
			"end_time":             req.EndTime,
			"requested_minutes":    req.RequestedMinutes,
			"reason":               req.Reason,
			"request_status":       req.RequestStatus,
			"revision_count":       req.RevisionCount,
			"current_step_order":   req.CurrentStepOrder,
			"updated_at":           req.UpdatedAt,
		}))
}

func (r *repo) CancelRequest(ctx context.Context, orgID, id string) error {
	return workflowcheck.RequireUpdated(r.db.WithContext(ctx).
		Table("overtime_requests").
		Where("id = ? AND organization_id = ? AND request_status = 'PENDING'", id, orgID).
		Updates(map[string]any{
			"request_status": "CANCELLED",
			"updated_at":     time.Now().UTC(),
		}))
}

func (r *repo) ReviewRequestTx(ctx context.Context, orgID string, ot *models.OvertimeRequest, approval *models.OvertimeApproval, entry *models.OvertimeEntry) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		// The status, step and revision must still be the ones the decision was made on.
		if err := workflowcheck.RequireUpdated(tx.Table("overtime_requests").
			Where("id = ? AND organization_id = ? AND request_status = 'PENDING' AND GREATEST(current_step_order, 1) = ? AND revision_count = ?",
				ot.ID, orgID, approval.ApprovalLevel, ot.RevisionCount).
			Updates(map[string]any{
				"request_status":     ot.RequestStatus,
				"current_step_order": ot.CurrentStepOrder,
				"updated_at":         now,
			})); err != nil {
			return err
		}
		if err := tx.Create(approval).Error; err != nil {
			return err
		}
		if entry != nil {
			return tx.Create(entry).Error
		}
		return nil
	})
}

func (r *repo) ListEntries(ctx context.Context, orgID string, q request.ListOvertimeEntriesQuery) ([]models.OvertimeEntry, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_entries oe").
		Select(`oe.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			oc.code AS category_code,
			oc.name AS category_name`).
		Joins("JOIN employee_identities e ON e.id = oe.employee_id").
		Joins("JOIN overtime_categories oc ON oc.id = oe.overtime_category_id").
		Where("oe.organization_id = ?", orgID)

	if q.EmployeeID != "" {
		tx = tx.Where("oe.employee_id = ?", q.EmployeeID)
	}
	if q.OvertimeCategoryID != "" {
		tx = tx.Where("oe.overtime_category_id = ?", q.OvertimeCategoryID)
	}
	if q.Source != "" {
		tx = tx.Where("LOWER(oe.source) = LOWER(?)", q.Source)
	}
	if q.From != "" {
		tx = tx.Where("oe.work_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("oe.work_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(oc.name) LIKE ? OR LOWER(COALESCE(oe.remarks, '')) LIKE ?)",
			like, like, like, like,
		)
	}

	entryCols := map[string]string{
		"employeeid":         "oe.employee_id",
		"employee_id":        "oe.employee_id",
		"employeecode":       "e.employee_code",
		"employeename":       "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"overtimecategoryid": "oe.overtime_category_id",
		"categoryname":       "oc.name",
		"overtimerequestid":  "oe.overtime_request_id",
		"workdate":           "oe.work_date",
		"work_date":          "oe.work_date",
		"approvedminutes":    "oe.approved_minutes",
		"multiplier":         "oe.multiplier",
		"source":             "oe.source",
		"createdat":          "oe.created_at",
		"created_at":         "oe.created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: entryCols})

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

	var items []models.OvertimeEntry
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      entryCols,
		Default:      "oe.work_date DESC, oe.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) CreateEntry(ctx context.Context, entry *models.OvertimeEntry) error {
	return r.db.WithContext(ctx).Create(entry).Error
}
