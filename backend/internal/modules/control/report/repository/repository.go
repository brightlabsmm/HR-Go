package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/control/report/models"
	"hrgo/backend/internal/modules/control/report/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	ListDefinitions(ctx context.Context, q request.ListPlatformReportDefinitionsQuery) ([]models.ReportDefinition, int64, error)
	FindDefinitionByID(ctx context.Context, id string) (*models.ReportDefinition, error)
	FindDefinitionByCode(ctx context.Context, code string) (*models.ReportDefinition, error)
	CreateDefinition(ctx context.Context, def *models.ReportDefinition) error
	UpdateDefinition(ctx context.Context, def *models.ReportDefinition) error
	SoftDeleteDefinition(ctx context.Context, id string) error

	ListFormsByDefinition(ctx context.Context, defID string) ([]models.ReportForm, error)
	ListFieldsByForm(ctx context.Context, formID string) ([]models.ReportFormField, error)
	FindFormByID(ctx context.Context, formID string) (*models.ReportForm, *models.ReportDefinition, error)
	CreateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField) error
	UpdateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField, replaceFields bool) error
	SoftDeleteForm(ctx context.Context, formID string) error

	CreateRun(ctx context.Context, run *models.ReportRun) error
	ListRuns(ctx context.Context, q request.ListPlatformReportRunsQuery) ([]models.ReportRun, int64, error)
	FindRunByID(ctx context.Context, runID string) (*models.ReportRun, error)

	QueryOrganizationOverview(ctx context.Context, f request.OrganizationOverviewFilter) ([]models.OrganizationOverviewRow, error)
	QueryPlatformEmployees(ctx context.Context, f request.OrganizationOverviewFilter) ([]models.PlatformEmployeeReportRow, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) ListDefinitions(ctx context.Context, q request.ListPlatformReportDefinitionsQuery) ([]models.ReportDefinition, int64, error) {
	tx := r.db.WithContext(ctx).
		Model(&models.ReportDefinition{}).
		Where("deleted_at IS NULL AND report_type = 'PLATFORM' AND organization_id IS NULL")

	if st := strings.TrimSpace(q.SourceType); st != "" {
		tx = tx.Where("LOWER(source_type) = LOWER(?)", st)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(status) = LOWER(?)", status)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(report_code) LIKE ? OR LOWER(report_name) LIKE ? OR LOWER(source_type) LIKE ?)", like, like, like)
	}

	cols := map[string]string{
		"reportcode":      "report_code",
		"reportname":      "report_name",
		"sourcetype":      "source_type",
		"issystemdefault": "is_system_default",
		"status":          "status",
		"createdat":       "created_at",
		"updatedat":       "updated_at",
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

	var items []models.ReportDefinition
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "is_system_default DESC, report_name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) FindDefinitionByID(ctx context.Context, id string) (*models.ReportDefinition, error) {
	var def models.ReportDefinition
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL AND report_type = 'PLATFORM' AND organization_id IS NULL", id).
		Take(&def).Error
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func (r *repo) FindDefinitionByCode(ctx context.Context, code string) (*models.ReportDefinition, error) {
	var def models.ReportDefinition
	err := r.db.WithContext(ctx).
		Where("LOWER(report_code) = LOWER(?) AND deleted_at IS NULL AND report_type = 'PLATFORM' AND organization_id IS NULL", strings.TrimSpace(code)).
		Take(&def).Error
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func (r *repo) CreateDefinition(ctx context.Context, def *models.ReportDefinition) error {
	return r.db.WithContext(ctx).Create(def).Error
}

func (r *repo) UpdateDefinition(ctx context.Context, def *models.ReportDefinition) error {
	return r.db.WithContext(ctx).Save(def).Error
}

func (r *repo) SoftDeleteDefinition(ctx context.Context, id string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.ReportDefinition{}).
		Where("id = ? AND organization_id IS NULL AND report_type = 'PLATFORM' AND is_system_default = FALSE AND deleted_at IS NULL", id).
		Updates(map[string]any{"deleted_at": now, "status": "INACTIVE", "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repo) ListFormsByDefinition(ctx context.Context, defID string) ([]models.ReportForm, error) {
	var forms []models.ReportForm
	err := r.db.WithContext(ctx).
		Where("report_definition_id = ? AND deleted_at IS NULL", defID).
		Order("version DESC, created_at DESC").
		Find(&forms).Error
	return forms, err
}

func (r *repo) ListFieldsByForm(ctx context.Context, formID string) ([]models.ReportFormField, error) {
	var fields []models.ReportFormField
	err := r.db.WithContext(ctx).
		Where("report_form_id = ?", formID).
		Order("display_order ASC, field_name ASC").
		Find(&fields).Error
	return fields, err
}

func (r *repo) FindFormByID(ctx context.Context, formID string) (*models.ReportForm, *models.ReportDefinition, error) {
	var form models.ReportForm
	if err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", formID).
		Take(&form).Error; err != nil {
		return nil, nil, err
	}
	def, err := r.FindDefinitionByID(ctx, form.ReportDefinitionID)
	if err != nil {
		return nil, nil, err
	}
	return &form, def, nil
}

func (r *repo) CreateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var maxVer int
		tx.Model(&models.ReportForm{}).
			Where("report_definition_id = ?", form.ReportDefinitionID).
			Select("COALESCE(MAX(version), 0)").
			Scan(&maxVer)
		form.Version = maxVer + 1
		if err := tx.Create(form).Error; err != nil {
			return err
		}
		for i := range fields {
			fields[i].ReportFormID = form.ID
			if err := tx.Create(&fields[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repo) UpdateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField, replaceFields bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(form).Error; err != nil {
			return err
		}
		if replaceFields {
			if err := tx.Where("report_form_id = ?", form.ID).Delete(&models.ReportFormField{}).Error; err != nil {
				return err
			}
			for i := range fields {
				fields[i].ReportFormID = form.ID
				if err := tx.Create(&fields[i]).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repo) SoftDeleteForm(ctx context.Context, formID string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.ReportForm{}).
		Where("id = ? AND deleted_at IS NULL", formID).
		Updates(map[string]any{"deleted_at": now, "status": "INACTIVE", "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repo) CreateRun(ctx context.Context, run *models.ReportRun) error {
	return r.db.WithContext(ctx).Create(run).Error
}

func (r *repo) ListRuns(ctx context.Context, q request.ListPlatformReportRunsQuery) ([]models.ReportRun, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("report_runs rr").
		Select("rr.*, rd.report_code, rd.report_name, rd.source_type").
		Joins("JOIN report_definitions rd ON rd.id = rr.report_definition_id").
		Where("rr.organization_id IS NULL AND rr.requested_by_type = 'PLATFORM'")

	if q.ReportDefinitionID != "" {
		tx = tx.Where("rr.report_definition_id = ?", q.ReportDefinitionID)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(rr.status) = LOWER(?)", status)
	}
	if q.From != "" {
		tx = tx.Where("rr.generated_at >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("rr.generated_at <= ?", q.To+" 23:59:59")
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(rd.report_code) LIKE ? OR LOWER(rd.report_name) LIKE ?)", like, like)
	}

	cols := map[string]string{
		"reportcode":  "rd.report_code",
		"reportname":  "rd.report_name",
		"status":      "rr.status",
		"rowcount":    "rr.row_count",
		"generatedat": "rr.generated_at",
		"createdat":   "rr.created_at",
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

	var items []models.ReportRun
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "rr.generated_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindRunByID(ctx context.Context, runID string) (*models.ReportRun, error) {
	var run models.ReportRun
	err := r.db.WithContext(ctx).
		Table("report_runs rr").
		Select("rr.*, rd.report_code, rd.report_name, rd.source_type").
		Joins("JOIN report_definitions rd ON rd.id = rr.report_definition_id").
		Where("rr.id = ? AND rr.organization_id IS NULL AND rr.requested_by_type = 'PLATFORM'", runID).
		Take(&run).Error
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *repo) QueryOrganizationOverview(ctx context.Context, f request.OrganizationOverviewFilter) ([]models.OrganizationOverviewRow, error) {
	tx := r.db.WithContext(ctx).
		Table("organizations o").
		Select(`o.id AS organization_id,
			o.code,
			o.display_name,
			o.legal_name,
			COALESCE(o.country, '') AS country,
			o.status,
			COALESCE((SELECT COUNT(*) FROM employee_identities e WHERE e.organization_id = o.id AND e.deleted_at IS NULL), 0) AS employee_count,
			COALESCE((SELECT COUNT(*) FROM organization_accounts oa WHERE oa.organization_id = o.id AND UPPER(oa.status) = 'ACTIVE'), 0) AS active_account_count,
			o.created_at`).
		Where("o.deleted_at IS NULL")

	if f.From != "" {
		tx = tx.Where("o.created_at >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("o.created_at <= ?", f.To+" 23:59:59")
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(o.status) = LOWER(?)", f.Status)
	}
	if f.Country != "" {
		tx = tx.Where("LOWER(o.country) = LOWER(?)", f.Country)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(o.code) LIKE ? OR LOWER(o.display_name) LIKE ? OR LOWER(o.legal_name) LIKE ?)", like, like, like)
	}

	var rows []models.OrganizationOverviewRow
	err := tx.Order("o.created_at DESC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryPlatformEmployees(ctx context.Context, f request.OrganizationOverviewFilter) ([]models.PlatformEmployeeReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("employee_identities e").
		Select(`e.id AS employee_id,
			e.organization_id,
			o.code AS organization_code,
			o.display_name AS organization_name,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(e.email, '') AS email,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			COALESCE(p.name, '') AS position_name,
			e.employment_status,
			e.date_of_joining`).
		Joins("JOIN organizations o ON o.id = e.organization_id AND o.deleted_at IS NULL").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Where("e.deleted_at IS NULL")

	if f.OrganizationID != "" {
		tx = tx.Where("e.organization_id = ?", f.OrganizationID)
	}
	if f.From != "" {
		tx = tx.Where("e.date_of_joining >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("e.date_of_joining <= ?", f.To)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(e.employment_status) = LOWER(?)", f.Status)
	}
	if f.Country != "" {
		tx = tx.Where("LOWER(o.country) = LOWER(?)", f.Country)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(`(
			LOWER(o.code) LIKE ? OR LOWER(o.display_name) LIKE ? OR
			LOWER(e.employee_code) LIKE ? OR
			LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ?
		)`, like, like, like, like)
	}

	var rows []models.PlatformEmployeeReportRow
	err := tx.Order("o.code ASC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}
