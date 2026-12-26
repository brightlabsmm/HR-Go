package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/control/auditlog/models"
	"hrgo/backend/internal/modules/control/auditlog/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	List(ctx context.Context, q request.ListPlatformAuditLogsQuery) ([]models.AuditLog, int64, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) List(ctx context.Context, q request.ListPlatformAuditLogsQuery) ([]models.AuditLog, int64, error) {
	tx := r.db.WithContext(ctx).Table("audit_logs a").
		Select(`a.*,
			o.display_name AS organization_name,
			COALESCE(
				NULLIF(TRIM(CONCAT(ei.first_name, ' ', ei.last_name)), ''),
				oa.identifier,
				pu.full_name
			) AS actor_name,
			COALESCE(NULLIF(ei.employee_code, ''), oa.identifier, pu.email) AS actor_code`).
		Joins("LEFT JOIN organizations o ON o.id = a.organization_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = a.actor_id").
		Joins("LEFT JOIN employee_identities ei ON ei.id = oa.employee_id").
		Joins("LEFT JOIN platform_users pu ON pu.id = a.actor_id")

	if q.OrganizationID != "" {
		tx = tx.Where("a.organization_id = ?", q.OrganizationID)
	}
	if q.EntityName != "" {
		tx = tx.Where("LOWER(a.entity_name) LIKE LOWER(?)", "%"+q.EntityName+"%")
	}
	if q.Action != "" {
		tx = tx.Where("LOWER(a.action) LIKE LOWER(?)", "%"+q.Action+"%")
	}
	if q.ActorID != "" {
		tx = tx.Where("a.actor_id = ?", q.ActorID)
	}
	if q.ActorType != "" {
		tx = tx.Where("LOWER(a.actor_type) = LOWER(?)", q.ActorType)
	}
	if q.From != "" {
		tx = tx.Where("a.created_at >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("a.created_at <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			`(LOWER(a.action) LIKE ? OR LOWER(a.entity_name) LIKE ? OR LOWER(COALESCE(a.entity_id, '')) LIKE ? OR LOWER(COALESCE(o.display_name, '')) LIKE ? OR LOWER(COALESCE(NULLIF(TRIM(CONCAT(ei.first_name, ' ', ei.last_name)), ''), oa.identifier, pu.full_name, '')) LIKE ?)`,
			like, like, like, like, like,
		)
	}

	cols := map[string]string{
		"organizationid":   "a.organization_id",
		"organization_id":  "a.organization_id",
		"organizationname": "o.display_name",
		"action":           "a.action",
		"entityname":       "a.entity_name",
		"entity_name":      "a.entity_name",
		"entityid":         "a.entity_id",
		"actorid":          "a.actor_id",
		"actortype":        "a.actor_type",
		"actor_type":       "a.actor_type",
		"clientip":         "a.client_ip",
		"createdat":        "a.created_at",
		"created_at":       "a.created_at",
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

	var items []models.AuditLog
	if err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "a.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}
