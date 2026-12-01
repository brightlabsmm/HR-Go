package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/overtime/models"
	"hrgo/backend/internal/modules/workspace/overtime/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type CategoryWithRule struct {
	models.OvertimeCategory
	MinMinutes          int  `gorm:"column:min_minutes"`
	MaxDailyMinutes     int  `gorm:"column:max_daily_minutes"`
	RequiresPreApproval bool `gorm:"column:requires_pre_approval"`
}

type Repository interface {
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]CategoryWithRule, int64, error)
	FindCategoryByID(ctx context.Context, orgID, id string) (*CategoryWithRule, error)
	CreateCategoryWithRule(ctx context.Context, cat *models.OvertimeCategory, rule *models.OvertimeRule) error

	ListRequests(ctx context.Context, orgID string, q request.ListOvertimeRequestsQuery) ([]models.OvertimeRequest, int64, error)
	FindRequestByID(ctx context.Context, orgID, id string) (*models.OvertimeRequest, error)
	CreateRequest(ctx context.Context, req *models.OvertimeRequest) error
	ReviewRequestTx(ctx context.Context, orgID string, ot *models.OvertimeRequest, approval *models.OvertimeApproval, entry *models.OvertimeEntry) error
	ListEntries(ctx context.Context, orgID string, q request.ListOvertimeEntriesQuery) ([]models.OvertimeEntry, int64, error)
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

func (r *repo) ListCategories(ctx context.Context, orgID string, q request.ListOvertimeCategoriesQuery, activeOnly bool) ([]CategoryWithRule, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_categories oc").
		Select("oc.*, COALESCE(r.min_minutes, 30) AS min_minutes, COALESCE(r.max_daily_minutes, 480) AS max_daily_minutes, COALESCE(r.requires_pre_approval, TRUE) AS requires_pre_approval").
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
		Select("oc.*, COALESCE(r.min_minutes, 30) AS min_minutes, COALESCE(r.max_daily_minutes, 480) AS max_daily_minutes, COALESCE(r.requires_pre_approval, TRUE) AS requires_pre_approval").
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
			oc.rate_multiplier AS multiplier`).
		Joins("JOIN employee_identities e ON e.id = ot.employee_id").
		Joins("JOIN overtime_categories oc ON oc.id = ot.overtime_category_id").
		Where("ot.id = ? AND ot.organization_id = ?", id, orgID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) CreateRequest(ctx context.Context, req *models.OvertimeRequest) error {
	return r.db.WithContext(ctx).Create(req).Error
}

func (r *repo) ReviewRequestTx(ctx context.Context, orgID string, ot *models.OvertimeRequest, approval *models.OvertimeApproval, entry *models.OvertimeEntry) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := tx.Table("overtime_requests").
			Where("id = ? AND organization_id = ?", ot.ID, orgID).
			Updates(map[string]any{
				"request_status": ot.RequestStatus,
				"updated_at":     now,
			}).Error; err != nil {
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
	tx := r.db.WithContext(ctx).Model(&models.OvertimeEntry{}).Where("organization_id = ?", orgID)
	if q.EmployeeID != "" {
		tx = tx.Where("employee_id = ?", q.EmployeeID)
	}
	if q.OvertimeCategoryID != "" {
		tx = tx.Where("overtime_category_id = ?", q.OvertimeCategoryID)
	}
	if q.From != "" {
		tx = tx.Where("work_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("work_date <= ?", q.To)
	}

	entryCols := map[string]string{
		"employeeid":         "employee_id",
		"employee_id":        "employee_id",
		"overtimecategoryid": "overtime_category_id",
		"overtimerequestid":  "overtime_request_id",
		"workdate":           "work_date",
		"work_date":          "work_date",
		"approvedminutes":    "approved_minutes",
		"multiplier":         "multiplier",
		"createdat":          "created_at",
		"created_at":         "created_at",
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
		Default:      "work_date DESC, created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}
