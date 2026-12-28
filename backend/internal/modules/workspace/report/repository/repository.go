package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/report/models"
	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	ListDefinitions(ctx context.Context, orgID string, q request.ListReportDefinitionsQuery) ([]models.ReportDefinition, int64, error)
	FindDefinitionByID(ctx context.Context, orgID, id string) (*models.ReportDefinition, error)
	FindDefinitionByCode(ctx context.Context, orgID, code string) (*models.ReportDefinition, error)
	CreateDefinition(ctx context.Context, def *models.ReportDefinition) error
	UpdateDefinition(ctx context.Context, def *models.ReportDefinition) error
	SoftDeleteDefinition(ctx context.Context, orgID, id string) error

	ListFormsByDefinition(ctx context.Context, defID string) ([]models.ReportForm, error)
	ListFieldsByForm(ctx context.Context, formID string) ([]models.ReportFormField, error)
	ListFieldsByVisibleForm(ctx context.Context, orgID, formID string) ([]models.ReportFormField, error)
	FindFormByID(ctx context.Context, orgID, formID string) (*models.ReportForm, *models.ReportDefinition, error)
	CreateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField) error
	UpdateFormWithFields(ctx context.Context, form *models.ReportForm, fields []models.ReportFormField, replaceFields bool) error
	SoftDeleteForm(ctx context.Context, formID string) error

	CreateRun(ctx context.Context, run *models.ReportRun) error
	ListRuns(ctx context.Context, orgID string, q request.ListReportRunsQuery) ([]models.ReportRun, int64, error)
	FindRunByID(ctx context.Context, orgID, runID string) (*models.ReportRun, error)

	QueryEmployeeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.EmployeeReportRow, error)
	QueryAttendanceReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.AttendanceReportRow, error)
	QueryOvertimeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.OvertimeReportRow, error)
	QueryLeaveReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.LeaveReportRow, error)
	QueryShiftReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.ShiftReportRow, error)
	QueryHolidayReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.HolidayReportRow, error)
	QueryBranchReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.BranchReportRow, error)
	QueryDepartmentReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.DepartmentReportRow, error)
	QueryExitReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.ExitReportRow, error)
	QueryKPIReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.KPIReportRow, error)

	QueryMobileAttendanceTotals(ctx context.Context, orgID, employeeID, from, to string) (models.MobileAttendanceTotals, error)
	QueryMobileOvertimeTotals(ctx context.Context, orgID, employeeID, from, to string) (models.MobileOvertimeTotals, error)
	QueryMobileLeaveSummary(ctx context.Context, orgID, employeeID string, year int) ([]models.MobileLeaveSummaryItem, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) ListDefinitions(ctx context.Context, orgID string, q request.ListReportDefinitionsQuery) ([]models.ReportDefinition, int64, error) {
	tx := r.db.WithContext(ctx).
		Model(&models.ReportDefinition{}).
		Where("deleted_at IS NULL AND report_type = 'ORGANIZATION' AND (organization_id = ? OR (organization_id IS NULL AND is_system_default = TRUE))", orgID)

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
		"report_code":     "report_code",
		"reportname":      "report_name",
		"report_name":     "report_name",
		"sourcetype":      "source_type",
		"source_type":     "source_type",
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

func (r *repo) FindDefinitionByID(ctx context.Context, orgID, id string) (*models.ReportDefinition, error) {
	var def models.ReportDefinition
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL AND report_type = 'ORGANIZATION' AND (organization_id = ? OR (organization_id IS NULL AND is_system_default = TRUE))", id, orgID).
		Take(&def).Error
	if err != nil {
		return nil, err
	}
	return &def, nil
}

func (r *repo) FindDefinitionByCode(ctx context.Context, orgID, code string) (*models.ReportDefinition, error) {
	var def models.ReportDefinition
	err := r.db.WithContext(ctx).
		Where("LOWER(report_code) = LOWER(?) AND deleted_at IS NULL AND report_type = 'ORGANIZATION' AND (organization_id = ? OR (organization_id IS NULL AND is_system_default = TRUE))", strings.TrimSpace(code), orgID).
		Order("organization_id NULLS LAST").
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

func (r *repo) SoftDeleteDefinition(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.ReportDefinition{}).
		Where("id = ? AND organization_id = ? AND is_system_default = FALSE AND deleted_at IS NULL", id, orgID).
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

// ListFieldsByVisibleForm returns no fields when the form belongs to another organization.
// Deleted forms are included so that an earlier run can still be exported with its columns.
func (r *repo) ListFieldsByVisibleForm(ctx context.Context, orgID, formID string) ([]models.ReportFormField, error) {
	var fields []models.ReportFormField
	err := r.db.WithContext(ctx).
		Table("report_form_fields f").
		Select("f.*").
		Joins("JOIN report_forms rf ON rf.id = f.report_form_id").
		Joins("JOIN report_definitions d ON d.id = rf.report_definition_id").
		Where("f.report_form_id = ? AND (d.organization_id = ? OR (d.organization_id IS NULL AND d.is_system_default = TRUE))", formID, orgID).
		Order("f.display_order ASC, f.field_name ASC").
		Find(&fields).Error
	return fields, err
}

func (r *repo) FindFormByID(ctx context.Context, orgID, formID string) (*models.ReportForm, *models.ReportDefinition, error) {
	var form models.ReportForm
	if err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", formID).
		Take(&form).Error; err != nil {
		return nil, nil, err
	}
	def, err := r.FindDefinitionByID(ctx, orgID, form.ReportDefinitionID)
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

func (r *repo) ListRuns(ctx context.Context, orgID string, q request.ListReportRunsQuery) ([]models.ReportRun, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("report_runs rr").
		Select("rr.*, rd.report_code, rd.report_name, rd.source_type").
		Joins("JOIN report_definitions rd ON rd.id = rr.report_definition_id").
		Where("rr.organization_id = ?", orgID)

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
		tx = tx.Where("(LOWER(rd.report_code) LIKE ? OR LOWER(rd.report_name) LIKE ? OR LOWER(rd.source_type) LIKE ?)", like, like, like)
	}

	cols := map[string]string{
		"reportcode":  "rd.report_code",
		"reportname":  "rd.report_name",
		"sourcetype":  "rd.source_type",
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

func (r *repo) FindRunByID(ctx context.Context, orgID, runID string) (*models.ReportRun, error) {
	var run models.ReportRun
	err := r.db.WithContext(ctx).
		Table("report_runs rr").
		Select("rr.*, rd.report_code, rd.report_name, rd.source_type").
		Joins("JOIN report_definitions rd ON rd.id = rr.report_definition_id").
		Where("rr.id = ? AND rr.organization_id = ?", runID, orgID).
		Take(&run).Error
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// --- Built-in Organization Report Queries ---

func (r *repo) QueryEmployeeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.EmployeeReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("employee_identities e").
		Select(`e.id AS employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(e.email, '') AS email,
			COALESCE(e.phone, '') AS phone,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			COALESCE(p.name, '') AS position_name,
			e.employment_status,
			e.date_of_joining`).
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Where("e.organization_id = ? AND e.deleted_at IS NULL", orgID)

	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.PositionID != "" {
		tx = tx.Where("e.position_id = ?", f.PositionID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(e.employment_status) = LOWER(?)", f.Status)
	}
	if f.From != "" {
		tx = tx.Where("e.date_of_joining >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("e.date_of_joining <= ?", f.To)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(COALESCE(e.email, '')) LIKE ?)", like, like, like)
	}

	var rows []models.EmployeeReportRow
	err := tx.Order("e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryAttendanceReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.AttendanceReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("attendance_days a").
		Select(`a.id AS record_id,
			a.employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			COALESCE(s.shift_name, '') AS shift_name,
			a.work_date AS attendance_date,
			a.check_in,
			a.check_out,
			a.status AS attendance_status,
			a.late_minutes,
			a.early_leave_minutes,
			a.worked_minutes,
			a.source`).
		Joins("JOIN employee_identities e ON e.id = a.employee_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Where("a.organization_id = ?", orgID)

	if f.From != "" {
		tx = tx.Where("a.work_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("a.work_date <= ?", f.To)
	}
	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.EmployeeID != "" {
		tx = tx.Where("a.employee_id = ?", f.EmployeeID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(a.status) = LOWER(?)", f.Status)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ?)", like, like)
	}

	var rows []models.AttendanceReportRow
	err := tx.Order("a.work_date DESC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryOvertimeReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.OvertimeReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_requests ot").
		Select(`ot.id AS request_id,
			ot.employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			oc.code AS category_code,
			oc.name AS category_name,
			ot.work_date,
			ot.start_time,
			ot.end_time,
			ot.requested_minutes,
			COALESCE(oe.approved_minutes, 0) AS approved_minutes,
			COALESCE(oe.multiplier, oc.rate_multiplier) AS multiplier,
			ot.request_status,
			ot.revision_count`).
		Joins("JOIN employee_identities e ON e.id = ot.employee_id").
		Joins("JOIN overtime_categories oc ON oc.id = ot.overtime_category_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN overtime_entries oe ON oe.overtime_request_id = ot.id").
		Where("ot.organization_id = ?", orgID)

	if f.From != "" {
		tx = tx.Where("ot.work_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("ot.work_date <= ?", f.To)
	}
	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.EmployeeID != "" {
		tx = tx.Where("ot.employee_id = ?", f.EmployeeID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(ot.request_status) = LOWER(?)", f.Status)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(oc.name) LIKE ?)", like, like, like)
	}

	var rows []models.OvertimeReportRow
	err := tx.Order("ot.work_date DESC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryLeaveReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.LeaveReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("leave_requests lr").
		Select(`lr.id AS request_id,
			lr.employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			lt.code AS leave_type_code,
			lt.name AS leave_type_name,
			lr.start_date,
			lr.end_date,
			lr.is_half_day,
			lr.requested_days,
			lr.request_status,
			lr.source,
			lr.revision_count`).
		Joins("JOIN employee_identities e ON e.id = lr.employee_id").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("lr.organization_id = ?", orgID)

	if f.From != "" {
		tx = tx.Where("lr.end_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("lr.start_date <= ?", f.To)
	}
	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.EmployeeID != "" {
		tx = tx.Where("lr.employee_id = ?", f.EmployeeID)
	}
	if f.LeaveTypeID != "" {
		tx = tx.Where("lr.leave_type_id = ?", f.LeaveTypeID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(lr.request_status) = LOWER(?)", f.Status)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(lt.name) LIKE ?)", like, like, like)
	}

	var rows []models.LeaveReportRow
	err := tx.Order("lr.start_date DESC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryShiftReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.ShiftReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("employee_shift_assignments esa").
		Select(`esa.id AS assignment_id,
			s.id AS shift_id,
			s.shift_name,
			s.start_time,
			s.end_time,
			s.break_minutes,
			COALESCE(b.name, '') AS branch_name,
			e.id AS employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			esa.effective_from,
			esa.effective_to,
			esa.status AS assignment_status`).
		Joins("JOIN shifts s ON s.id = esa.shift_id").
		Joins("JOIN employee_identities e ON e.id = esa.employee_id").
		Joins("LEFT JOIN branches b ON b.id = COALESCE(s.branch_id, e.branch_id)").
		Where("esa.organization_id = ? AND esa.deleted_at IS NULL AND s.deleted_at IS NULL", orgID)

	if f.BranchID != "" {
		tx = tx.Where("COALESCE(s.branch_id, e.branch_id) = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.EmployeeID != "" {
		tx = tx.Where("esa.employee_id = ?", f.EmployeeID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(esa.status) = LOWER(?)", f.Status)
	}
	if f.From != "" {
		tx = tx.Where("(esa.effective_to IS NULL OR esa.effective_to >= ?)", f.From)
	}
	if f.To != "" {
		tx = tx.Where("esa.effective_from <= ?", f.To)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(s.shift_name) LIKE ? OR LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ?)", like, like, like)
	}

	var rows []models.ShiftReportRow
	err := tx.Order("s.shift_name ASC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryHolidayReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.HolidayReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("holidays h").
		Select(`h.id AS holiday_id,
			h.holiday_name,
			COALESCE(b.name, 'All Branches') AS branch_name,
			h.start_date,
			h.end_date,
			h.holiday_type,
			h.is_paid`).
		Joins("LEFT JOIN branches b ON b.id = h.branch_id").
		Where("h.organization_id = ? AND h.deleted_at IS NULL", orgID)

	if f.BranchID != "" {
		tx = tx.Where("(h.branch_id = ? OR h.branch_id IS NULL)", f.BranchID)
	}
	if f.Type != "" {
		tx = tx.Where("LOWER(h.holiday_type) = LOWER(?)", f.Type)
	}
	if f.From != "" {
		tx = tx.Where("h.end_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("h.start_date <= ?", f.To)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(h.holiday_name) LIKE ? OR LOWER(h.holiday_type) LIKE ?)", like, like)
	}

	var rows []models.HolidayReportRow
	err := tx.Order("h.start_date ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryBranchReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.BranchReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("branches b").
		Select(`b.id AS branch_id,
			b.code AS branch_code,
			b.name AS branch_name,
			COALESCE(b.address, '') AS address,
			b.status,
			COALESCE((SELECT COUNT(*) FROM employee_identities e WHERE e.branch_id = b.id AND e.deleted_at IS NULL), 0) AS employee_count`).
		Where("b.organization_id = ?", orgID)

	if f.Status != "" {
		tx = tx.Where("LOWER(b.status) = LOWER(?)", f.Status)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(b.code) LIKE ? OR LOWER(b.name) LIKE ?)", like, like)
	}

	var rows []models.BranchReportRow
	err := tx.Order("b.code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryDepartmentReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.DepartmentReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("departments d").
		Select(`d.id AS department_id,
			d.code AS department_code,
			d.name AS department_name,
			COALESCE(b.name, '') AS branch_name,
			d.status,
			COALESCE((SELECT COUNT(*) FROM employee_identities e WHERE e.department_id = d.id AND e.deleted_at IS NULL), 0) AS employee_count`).
		Joins("LEFT JOIN branches b ON b.id = d.branch_id").
		Where("d.organization_id = ?", orgID)

	if f.BranchID != "" {
		tx = tx.Where("d.branch_id = ?", f.BranchID)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(d.status) = LOWER(?)", f.Status)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(d.code) LIKE ? OR LOWER(d.name) LIKE ?)", like, like)
	}

	var rows []models.DepartmentReportRow
	err := tx.Order("d.code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryExitReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.ExitReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("employee_exit_records er").
		Select(`er.id AS exit_id,
			er.employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			er.exit_type,
			er.effective_date,
			er.decision_status,
			COALESCE(er.reason, '') AS reason`).
		Joins("JOIN employee_identities e ON e.id = er.employee_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("er.organization_id = ?", orgID)

	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.Type != "" {
		tx = tx.Where("LOWER(er.exit_type) = LOWER(?)", f.Type)
	}
	if f.Status != "" {
		tx = tx.Where("LOWER(er.decision_status) = LOWER(?)", f.Status)
	}
	if f.From != "" {
		tx = tx.Where("er.effective_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("er.effective_date <= ?", f.To)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(er.exit_type) LIKE ?)", like, like, like)
	}

	var rows []models.ExitReportRow
	err := tx.Order("er.effective_date DESC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryKPIReport(ctx context.Context, orgID string, f request.ReportFilterQuery) ([]models.KPIReportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("kpi_records k").
		Select(`k.id AS kpi_id,
			k.employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			k.kpi_name,
			k.score,
			k.evaluation_date,
			COALESCE(k.notes, '') AS notes`).
		Joins("JOIN employee_identities e ON e.id = k.employee_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("k.organization_id = ? AND k.deleted_at IS NULL", orgID)

	if f.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", f.BranchID)
	}
	if f.DepartmentID != "" {
		tx = tx.Where("e.department_id = ?", f.DepartmentID)
	}
	if f.EmployeeID != "" {
		tx = tx.Where("k.employee_id = ?", f.EmployeeID)
	}
	if f.From != "" {
		tx = tx.Where("k.evaluation_date >= ?", f.From)
	}
	if f.To != "" {
		tx = tx.Where("k.evaluation_date <= ?", f.To)
	}
	if term := strings.TrimSpace(f.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(k.kpi_name) LIKE ?)", like, like, like)
	}

	var rows []models.KPIReportRow
	err := tx.Order("k.evaluation_date DESC, e.employee_code ASC").Scan(&rows).Error
	return rows, err
}

func (r *repo) QueryMobileAttendanceTotals(ctx context.Context, orgID, employeeID, from, to string) (models.MobileAttendanceTotals, error) {
	tx := r.db.WithContext(ctx).
		Table("attendance_days").
		Select(`COUNT(*) AS total_days,
			COUNT(*) FILTER (WHERE UPPER(status) IN ('PRESENT', 'LATE', 'HALF_DAY')) AS present_days,
			COUNT(*) FILTER (WHERE UPPER(status) = 'LATE' OR late_minutes > 0) AS late_days,
			COUNT(*) FILTER (WHERE UPPER(status) = 'ABSENT') AS absent_days,
			COALESCE(SUM(worked_minutes), 0) AS worked_minutes,
			COALESCE(SUM(late_minutes), 0) AS late_minutes,
			COALESCE(SUM(early_leave_minutes), 0) AS early_leave_minutes`).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID)

	if from != "" {
		tx = tx.Where("work_date >= ?", from)
	}
	if to != "" {
		tx = tx.Where("work_date <= ?", to)
	}

	var totals models.MobileAttendanceTotals
	err := tx.Scan(&totals).Error
	return totals, err
}

func (r *repo) QueryMobileOvertimeTotals(ctx context.Context, orgID, employeeID, from, to string) (models.MobileOvertimeTotals, error) {
	tx := r.db.WithContext(ctx).
		Table("overtime_requests ot").
		Select(`COUNT(*) AS total_requests,
			COUNT(*) FILTER (WHERE ot.request_status = 'APPROVED') AS approved_count,
			COUNT(*) FILTER (WHERE ot.request_status = 'PENDING') AS pending_count,
			COUNT(*) FILTER (WHERE ot.request_status = 'REJECTED') AS rejected_count,
			COALESCE(SUM(CASE WHEN ot.request_status = 'APPROVED' THEN ot.requested_minutes ELSE 0 END), 0) AS approved_minutes`).
		Where("ot.organization_id = ? AND ot.employee_id = ?", orgID, employeeID)

	if from != "" {
		tx = tx.Where("ot.work_date >= ?", from)
	}
	if to != "" {
		tx = tx.Where("ot.work_date <= ?", to)
	}

	var totals models.MobileOvertimeTotals
	err := tx.Scan(&totals).Error
	return totals, err
}

func (r *repo) QueryMobileLeaveSummary(ctx context.Context, orgID, employeeID string, year int) ([]models.MobileLeaveSummaryItem, error) {
	var items []models.MobileLeaveSummaryItem
	err := r.db.WithContext(ctx).
		Table("leave_balances lb").
		Select(`lt.code AS leave_type_code,
			lt.name AS leave_type_name,
			lb.allocated_days,
			lb.used_days,
			lb.pending_days,
			lb.remaining_days`).
		Joins("JOIN leave_types lt ON lt.id = lb.leave_type_id").
		Where("lb.organization_id = ? AND lb.employee_id = ? AND lb.balance_year = ? AND lt.deleted_at IS NULL", orgID, employeeID, year).
		Order("lt.name ASC").
		Scan(&items).Error
	return items, err
}
