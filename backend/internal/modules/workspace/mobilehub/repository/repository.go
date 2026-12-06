package repository

import (
	"context"
	"strings"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/mobilehub/models"
	"hrgo/backend/internal/modules/workspace/mobilehub/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	GetEmployeeSummary(ctx context.Context, orgID, employeeID string) (*models.MobileEmployeeSummary, error)
	GetTodayAttendance(ctx context.Context, orgID, employeeID, today string) (*models.MobileTodayAttendance, error)
	GetAssignedShift(ctx context.Context, orgID, employeeID, today string) (*models.MobileShiftSummary, error)
	GetPendingCounts(ctx context.Context, orgID, employeeID string) (models.PendingCounts, error)
	GetLeaveBalances(ctx context.Context, orgID, employeeID string, year int) ([]models.MobileLeaveBalanceItem, error)
	GetUpcomingHolidays(ctx context.Context, orgID string, branchID *string, today string, limit int) ([]models.MobileHolidayItem, error)

	ListUnifiedRequests(ctx context.Context, orgID, employeeID string, q request.ListMobileUnifiedRequestsQuery) ([]models.UnifiedRequestRow, int64, error)

	ListOwnExits(ctx context.Context, orgID, employeeID string, q request.ListMobileExitsQuery) ([]models.EmployeeExitRecord, int64, error)
	HasPendingResignation(ctx context.Context, orgID, employeeID string) (bool, error)
	CreateExitRecord(ctx context.Context, rec *models.EmployeeExitRecord) error
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) GetEmployeeSummary(ctx context.Context, orgID, employeeID string) (*models.MobileEmployeeSummary, error) {
	var emp models.MobileEmployeeSummary
	err := r.db.WithContext(ctx).
		Table("employee_identities e").
		Select(`e.id AS employee_id,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) AS employee_name,
			e.branch_id,
			COALESCE(b.name, '') AS branch_name,
			COALESCE(d.name, '') AS department_name,
			COALESCE(p.name, '') AS position_name,
			e.employment_status`).
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Where("e.id = ? AND e.organization_id = ? AND e.deleted_at IS NULL", employeeID, orgID).
		Take(&emp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repo) GetTodayAttendance(ctx context.Context, orgID, employeeID, today string) (*models.MobileTodayAttendance, error) {
	var att models.MobileTodayAttendance
	err := r.db.WithContext(ctx).
		Table("attendance_records").
		Select("attendance_date, check_in, check_out, attendance_status, worked_minutes, late_minutes").
		Where("organization_id = ? AND employee_id = ? AND attendance_date = ?", orgID, employeeID, today).
		Take(&att).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &att, nil
}

func (r *repo) GetAssignedShift(ctx context.Context, orgID, employeeID, today string) (*models.MobileShiftSummary, error) {
	var sh models.MobileShiftSummary
	err := r.db.WithContext(ctx).
		Table("employee_shift_assignments a").
		Select("s.id AS shift_id, s.shift_name, s.start_time, s.end_time, s.break_minutes").
		Joins("JOIN shifts s ON s.id = a.shift_id").
		Where("a.organization_id = ? AND a.employee_id = ? AND a.status = 'ACTIVE' AND a.deleted_at IS NULL AND s.deleted_at IS NULL", orgID, employeeID).
		Where("a.effective_from <= ? AND (a.effective_to IS NULL OR a.effective_to >= ?)", today, today).
		Order("a.effective_from DESC").
		Take(&sh).Error
	if err == nil {
		return &sh, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}
	err = r.db.WithContext(ctx).
		Table("shifts").
		Select("id AS shift_id, shift_name, start_time, end_time, break_minutes").
		Where("organization_id = ? AND is_default = TRUE AND status = 'ACTIVE' AND deleted_at IS NULL", orgID).
		Take(&sh).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &sh, nil
}

func (r *repo) GetPendingCounts(ctx context.Context, orgID, employeeID string) (models.PendingCounts, error) {
	var counts models.PendingCounts
	if err := r.db.WithContext(ctx).Table("leave_requests").
		Where("organization_id = ? AND employee_id = ? AND request_status = 'PENDING'", orgID, employeeID).
		Count(&counts.PendingLeave).Error; err != nil {
		return counts, err
	}
	if err := r.db.WithContext(ctx).Table("overtime_requests").
		Where("organization_id = ? AND employee_id = ? AND request_status = 'PENDING'", orgID, employeeID).
		Count(&counts.PendingOvertime).Error; err != nil {
		return counts, err
	}
	if err := r.db.WithContext(ctx).Table("attendance_correction_requests").
		Where("organization_id = ? AND employee_id = ? AND request_status = 'PENDING'", orgID, employeeID).
		Count(&counts.PendingCorrections).Error; err != nil {
		return counts, err
	}
	return counts, nil
}

func (r *repo) GetLeaveBalances(ctx context.Context, orgID, employeeID string, year int) ([]models.MobileLeaveBalanceItem, error) {
	var items []models.MobileLeaveBalanceItem
	err := r.db.WithContext(ctx).
		Table("leave_balances lb").
		Select("lb.leave_type_id, lt.code AS leave_type_code, lt.name AS leave_type_name, lb.allocated_days, lb.used_days, lb.pending_days, lb.remaining_days").
		Joins("JOIN leave_types lt ON lt.id = lb.leave_type_id").
		Where("lb.organization_id = ? AND lb.employee_id = ? AND lb.balance_year = ? AND lt.deleted_at IS NULL", orgID, employeeID, year).
		Order("lt.name ASC").
		Scan(&items).Error
	return items, err
}

func (r *repo) GetUpcomingHolidays(ctx context.Context, orgID string, branchID *string, today string, limit int) ([]models.MobileHolidayItem, error) {
	if limit <= 0 {
		limit = 5
	}
	tx := r.db.WithContext(ctx).
		Table("holidays").
		Select("id, holiday_name, start_date, end_date, holiday_type, is_paid").
		Where("organization_id = ? AND deleted_at IS NULL AND end_date >= ?", orgID, today)
	if branchID != nil && *branchID != "" {
		tx = tx.Where("(branch_id IS NULL OR branch_id = ?)", *branchID)
	} else {
		tx = tx.Where("branch_id IS NULL")
	}
	var items []models.MobileHolidayItem
	err := tx.Order("start_date ASC").Limit(limit).Scan(&items).Error
	return items, err
}

func (r *repo) ListUnifiedRequests(ctx context.Context, orgID, employeeID string, q request.ListMobileUnifiedRequestsQuery) ([]models.UnifiedRequestRow, int64, error) {
	unionSQL := `(
		SELECT
			lr.id,
			'LEAVE' AS module_type,
			lt.name AS title,
			lr.start_date AS start_date,
			lr.end_date AS end_date,
			lr.request_status AS status,
			CAST(lr.requested_days AS TEXT) || ' day(s)' AS summary,
			lr.reason AS reason,
			(SELECT la.remarks FROM leave_approvals la WHERE la.leave_request_id = lr.id ORDER BY la.decided_at DESC LIMIT 1) AS decision_notes,
			lr.revision_count AS revision_count,
			lr.created_at,
			lr.updated_at
		FROM leave_requests lr
		JOIN leave_types lt ON lt.id = lr.leave_type_id
		WHERE lr.organization_id = ? AND lr.employee_id = ?
		UNION ALL
		SELECT
			ot.id,
			'OVERTIME' AS module_type,
			oc.name AS title,
			ot.work_date AS start_date,
			ot.work_date AS end_date,
			ot.request_status AS status,
			ot.start_time || '-' || ot.end_time || ' (' || CAST(ot.requested_minutes AS TEXT) || 'm)' AS summary,
			ot.reason AS reason,
			(SELECT oa.remarks FROM overtime_approvals oa WHERE oa.overtime_request_id = ot.id ORDER BY oa.decided_at DESC LIMIT 1) AS decision_notes,
			ot.revision_count AS revision_count,
			ot.created_at,
			ot.updated_at
		FROM overtime_requests ot
		JOIN overtime_categories oc ON oc.id = ot.overtime_category_id
		WHERE ot.organization_id = ? AND ot.employee_id = ?
		UNION ALL
		SELECT
			ac.id,
			'ATTENDANCE_CORRECTION' AS module_type,
			'Attendance Correction' AS title,
			ac.attendance_date AS start_date,
			ac.attendance_date AS end_date,
			ac.request_status AS status,
			'Correction for ' || TO_CHAR(ac.attendance_date, 'YYYY-MM-DD') AS summary,
			ac.reason AS reason,
			ac.rejection_reason AS decision_notes,
			0 AS revision_count,
			ac.created_at,
			ac.updated_at
		FROM attendance_correction_requests ac
		WHERE ac.organization_id = ? AND ac.employee_id = ?
	) AS u`

	tx := r.db.WithContext(ctx).Table(unionSQL, orgID, employeeID, orgID, employeeID, orgID, employeeID)

	if mt := strings.TrimSpace(q.ModuleType); mt != "" {
		tx = tx.Where("LOWER(u.module_type) = LOWER(?)", mt)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(u.status) = LOWER(?)", status)
	}
	if q.From != "" {
		tx = tx.Where("u.end_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("u.start_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(u.title) LIKE ? OR LOWER(u.reason) LIKE ? OR LOWER(u.summary) LIKE ?)", like, like, like)
	}

	cols := map[string]string{
		"moduletype":  "u.module_type",
		"module_type": "u.module_type",
		"status":      "u.status",
		"startdate":   "u.start_date",
		"enddate":     "u.end_date",
		"createdat":   "u.created_at",
		"updatedat":   "u.updated_at",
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

	var items []models.UnifiedRequestRow
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "u.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) ListOwnExits(ctx context.Context, orgID, employeeID string, q request.ListMobileExitsQuery) ([]models.EmployeeExitRecord, int64, error) {
	tx := r.db.WithContext(ctx).
		Model(&models.EmployeeExitRecord{}).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID)

	if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(decision_status) = LOWER(?)", status)
	}

	cols := map[string]string{
		"exittype":       "exit_type",
		"effectivedate":  "effective_date",
		"decisionstatus": "decision_status",
		"status":         "decision_status",
		"createdat":      "created_at",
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

	var items []models.EmployeeExitRecord
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) HasPendingResignation(ctx context.Context, orgID, employeeID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.EmployeeExitRecord{}).
		Where("organization_id = ? AND employee_id = ? AND UPPER(exit_type) = 'RESIGNATION' AND UPPER(decision_status) = 'REQUESTED'", orgID, employeeID).
		Count(&count).Error
	return count > 0, err
}

func (r *repo) CreateExitRecord(ctx context.Context, rec *models.EmployeeExitRecord) error {
	return r.db.WithContext(ctx).Create(rec).Error
}
