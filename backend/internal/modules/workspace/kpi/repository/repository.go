package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/kpi/models"
	"hrgo/backend/internal/modules/workspace/kpi/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	List(ctx context.Context, orgID string, q request.ListKPIQuery) ([]models.KPIRecord, int64, error)
	FindByID(ctx context.Context, orgID, id string) (*models.KPIRecord, error)
	Create(ctx context.Context, rec *models.KPIRecord) error
	Update(ctx context.Context, rec *models.KPIRecord) error
	SoftDelete(ctx context.Context, orgID, id string) error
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

func (r *repo) List(ctx context.Context, orgID string, q request.ListKPIQuery) ([]models.KPIRecord, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("kpi_records k").
		Select(`k.*,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), oa.identifier, '') AS evaluated_by_name`).
		Joins("JOIN employee_identities e ON e.id = k.employee_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = k.evaluated_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("k.organization_id = ? AND k.deleted_at IS NULL", orgID)

	if q.EmployeeID != "" {
		tx = tx.Where("k.employee_id = ?", q.EmployeeID)
	}
	if q.From != "" {
		tx = tx.Where("k.evaluation_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("k.evaluation_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(k.kpi_name) LIKE ? OR LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ?)",
			like, like, like,
		)
	}

	cols := map[string]string{
		"employeeid":     "k.employee_id",
		"employeecode":   "e.employee_code",
		"employeename":   "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"kpiname":        "k.kpi_name",
		"kpi_name":       "k.kpi_name",
		"score":          "k.score",
		"evaluationdate": "k.evaluation_date",
		"createdat":      "k.created_at",
		"updatedat":      "k.updated_at",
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

	var items []models.KPIRecord
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "k.evaluation_date DESC, k.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindByID(ctx context.Context, orgID, id string) (*models.KPIRecord, error) {
	var item models.KPIRecord
	err := r.db.WithContext(ctx).
		Table("kpi_records k").
		Select(`k.*,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), oa.identifier, '') AS evaluated_by_name`).
		Joins("JOIN employee_identities e ON e.id = k.employee_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = k.evaluated_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("k.id = ? AND k.organization_id = ? AND k.deleted_at IS NULL", id, orgID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) Create(ctx context.Context, rec *models.KPIRecord) error {
	return r.db.WithContext(ctx).Create(rec).Error
}

func (r *repo) Update(ctx context.Context, rec *models.KPIRecord) error {
	return r.db.WithContext(ctx).
		Model(&models.KPIRecord{}).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", rec.ID, rec.OrganizationID).
		Updates(map[string]any{
			"kpi_name":        rec.KPIName,
			"score":           rec.Score,
			"evaluation_date": rec.EvaluationDate,
			"notes":           rec.Notes,
			"updated_at":      rec.UpdatedAt,
		}).Error
}

func (r *repo) SoftDelete(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.KPIRecord{}).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Updates(map[string]any{"deleted_at": now, "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
