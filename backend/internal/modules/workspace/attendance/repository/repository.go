package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/attendance/models"
	"hrgo/backend/internal/modules/workspace/attendance/request"
	shiftmodels "hrgo/backend/internal/modules/workspace/shift/models"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
	"hrgo/backend/internal/shared/workflowcheck"
)

type SummaryAggregate struct {
	TotalDays          int
	PresentDays        int
	LateDays           int
	AbsentDays         int
	HalfDays           int
	OnLeaveDays        int
	HolidayDays        int
	TotalWorkedMinutes int
	TotalLateMinutes   int
}

type WorkflowSpec struct {
	WorkflowID *string
	TotalSteps int
}

type Repository interface {
	SaveDay(ctx context.Context, day *models.AttendanceDay) error
	FindDayByID(ctx context.Context, orgID, id string) (*models.AttendanceDay, error)
	FindDayByDate(ctx context.Context, orgID, employeeID string, date time.Time) (*models.AttendanceDay, error)
	ListDays(ctx context.Context, orgID string, q request.ListAttendanceQuery) ([]models.AttendanceDay, int64, error)
	GetSummaryAggregate(ctx context.Context, orgID string, q request.AttendanceSummaryQuery) (*SummaryAggregate, error)

	CreatePunch(ctx context.Context, punch *models.AttendancePunch) error
	LinkPunchesToDay(ctx context.Context, orgID, employeeID string, workDate time.Time, dayID string) error
	ListPunchesForDay(ctx context.Context, orgID, employeeID string, workDate time.Time) ([]models.AttendancePunch, error)
	ListPunches(ctx context.Context, orgID string, q request.ListPunchesQuery) ([]models.AttendancePunch, int64, error)

	GetAssignedShift(ctx context.Context, orgID, employeeID string, date time.Time) (*shiftmodels.Shift, error)
	FindShiftByID(ctx context.Context, orgID, shiftID string) (*shiftmodels.Shift, error)
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	GetEmployeeBranchID(ctx context.Context, orgID, employeeID string) (*string, error)
	GetOrgTimezone(ctx context.Context, orgID string) (string, error)
	GetGracePeriodMinutes(ctx context.Context, orgID string) (int, error)
	HasApprovedLeave(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error)
	IsHoliday(ctx context.Context, orgID string, branchID *string, date time.Time) (bool, error)

	IsDateLocked(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error)
	CreateLock(ctx context.Context, lock *models.AttendanceLock) error
	FindLockByID(ctx context.Context, orgID, id string) (*models.AttendanceLock, error)
	ListLocks(ctx context.Context, orgID string, q request.ListLocksQuery) ([]models.AttendanceLock, int64, error)
	ReleaseLock(ctx context.Context, orgID, id, releasedBy string, releasedAt time.Time) (*models.AttendanceLock, error)
	SyncLockedDays(ctx context.Context, orgID string, fromDate, toDate time.Time) error

	ListTargetEmployeesForRecalc(ctx context.Context, orgID string, employeeID, branchID *string, fromDate, toDate time.Time) ([]string, error)

	CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error)
	GetActiveCorrectionWorkflow(ctx context.Context, orgID string) (*WorkflowSpec, error)
	CreateCorrection(ctx context.Context, corr *models.AttendanceCorrection, approval *models.ApprovalRequest) error
	FindCorrectionByID(ctx context.Context, orgID, id string) (*models.AttendanceCorrection, error)
	FindApprovalRequestByCorrectionID(ctx context.Context, orgID, corrID string) (*models.ApprovalRequest, error)
	ListCorrections(ctx context.Context, orgID string, q request.ListCorrectionsQuery) ([]models.AttendanceCorrection, int64, error)
	AdvanceCorrectionStep(ctx context.Context, orgID, corrID string, nextStep int, notes *string) error
	ApproveCorrection(ctx context.Context, corr *models.AttendanceCorrection, day *models.AttendanceDay) error
	RejectCorrection(ctx context.Context, corr *models.AttendanceCorrection) error
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) SaveDay(ctx context.Context, day *models.AttendanceDay) error {
	var existing models.AttendanceDay
	dateOnly := day.WorkDate.Format("2006-01-02")
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND employee_id = ? AND work_date = ?", day.OrganizationID, day.EmployeeID, dateOnly).
		First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return r.db.WithContext(ctx).Create(day).Error
		}
		return err
	}

	day.ID = existing.ID
	day.CreatedAt = existing.CreatedAt
	return r.db.WithContext(ctx).Save(day).Error
}

func (r *repository) FindDayByID(ctx context.Context, orgID, id string) (*models.AttendanceDay, error) {
	var day models.AttendanceDay
	err := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, e.employee_code, TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name, s.shift_name, b.name as branch_name, d.name as department_name").
		Joins("JOIN employee_identities e ON e.id = a.employee_id").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("a.id = ? AND a.organization_id = ?", id, orgID).
		First(&day).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &day, nil
}

func (r *repository) FindDayByDate(ctx context.Context, orgID, employeeID string, date time.Time) (*models.AttendanceDay, error) {
	var day models.AttendanceDay
	dateOnly := date.Format("2006-01-02")
	err := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, e.employee_code, TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name, s.shift_name, b.name as branch_name, d.name as department_name").
		Joins("JOIN employee_identities e ON e.id = a.employee_id").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("a.organization_id = ? AND a.employee_id = ? AND a.work_date = ?", orgID, employeeID, dateOnly).
		First(&day).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &day, nil
}

func (r *repository) ListDays(ctx context.Context, orgID string, q request.ListAttendanceQuery) ([]models.AttendanceDay, int64, error) {
	query := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, e.employee_code, TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name, s.shift_name, b.name as branch_name, d.name as department_name").
		Joins("JOIN employee_identities e ON e.id = a.employee_id").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Where("a.organization_id = ?", orgID)

	if q.EmployeeID != "" {
		query = query.Where("a.employee_id = ?", q.EmployeeID)
	}
	if q.BranchID != "" {
		query = query.Where("e.branch_id = ?", q.BranchID)
	}
	if q.DepartmentID != "" {
		query = query.Where("e.department_id = ?", q.DepartmentID)
	}
	if q.Status != "" {
		query = query.Where("LOWER(a.status) = LOWER(?)", q.Status)
	}
	if q.Date != "" {
		query = query.Where("a.work_date = ?", q.Date)
	}
	if q.From != "" {
		query = query.Where("a.work_date >= ?", q.From)
	}
	if q.To != "" {
		query = query.Where("a.work_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		query = query.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(COALESCE(s.shift_name, '')) LIKE ?)",
			like, like, like,
		)
	}

	dayFilterCols := map[string]string{
		"employeeid":        "a.employee_id",
		"employee_id":       "a.employee_id",
		"employeecode":      "e.employee_code",
		"employee_code":     "e.employee_code",
		"employeename":      "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"employee_name":     "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"branchid":          "e.branch_id",
		"branch_id":         "e.branch_id",
		"branchname":        "b.name",
		"departmentid":      "e.department_id",
		"department_id":     "e.department_id",
		"departmentname":    "d.name",
		"shiftid":           "a.shift_id",
		"shift_id":          "a.shift_id",
		"shiftname":         "s.shift_name",
		"attendancedate":    "a.work_date",
		"attendance_date":   "a.work_date",
		"workdate":          "a.work_date",
		"work_date":         "a.work_date",
		"date":              "a.work_date",
		"status":            "a.status",
		"attendancestatus":  "a.status",
		"attendance_status": "a.status",
		"source":            "a.source",
		"islocked":          "a.is_locked",
		"is_locked":         "a.is_locked",
		"lateminutes":       "a.late_minutes",
		"late_minutes":      "a.late_minutes",
		"workedminutes":     "a.worked_minutes",
		"worked_minutes":    "a.worked_minutes",
		"checkin":           "a.check_in",
		"check_in":          "a.check_in",
		"checkout":          "a.check_out",
		"check_out":         "a.check_out",
		"createdat":         "a.created_at",
		"created_at":        "a.created_at",
	}
	query = filtering.Apply(query, q.Filter, filtering.Options{Allowed: dayFilterCols})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var items []models.AttendanceDay
	if err := sorting.Apply(query, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      dayFilterCols,
		Default:      "a.work_date DESC, a.check_in DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *repository) GetSummaryAggregate(ctx context.Context, orgID string, q request.AttendanceSummaryQuery) (*SummaryAggregate, error) {
	query := r.db.WithContext(ctx).Table("attendance_days a").
		Select(`
			COUNT(*) as total_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'PRESENT') as present_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'LATE') as late_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'ABSENT') as absent_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'HALF_DAY') as half_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'ON_LEAVE') as on_leave_days,
			COUNT(*) FILTER (WHERE UPPER(a.status) = 'HOLIDAY') as holiday_days,
			COALESCE(SUM(a.worked_minutes), 0) as total_worked_minutes,
			COALESCE(SUM(a.late_minutes), 0) as total_late_minutes
		`).
		Joins("JOIN employee_identities e ON e.id = a.employee_id").
		Where("a.organization_id = ? AND a.work_date >= ? AND a.work_date <= ?", orgID, q.From, q.To)

	if q.EmployeeID != "" {
		query = query.Where("a.employee_id = ?", q.EmployeeID)
	}
	if q.BranchID != "" {
		query = query.Where("e.branch_id = ?", q.BranchID)
	}
	if q.DepartmentID != "" {
		query = query.Where("e.department_id = ?", q.DepartmentID)
	}

	var agg SummaryAggregate
	if err := query.Scan(&agg).Error; err != nil {
		return nil, err
	}
	return &agg, nil
}

func (r *repository) CreatePunch(ctx context.Context, punch *models.AttendancePunch) error {
	return r.db.WithContext(ctx).Create(punch).Error
}

func (r *repository) LinkPunchesToDay(ctx context.Context, orgID, employeeID string, workDate time.Time, dayID string) error {
	dateOnly := workDate.Format("2006-01-02")
	return r.db.WithContext(ctx).
		Table("attendance_punches").
		Where("organization_id = ? AND employee_id = ? AND work_date = ? AND (attendance_day_id IS NULL OR attendance_day_id <> ?)", orgID, employeeID, dateOnly, dayID).
		Update("attendance_day_id", dayID).Error
}

func (r *repository) ListPunchesForDay(ctx context.Context, orgID, employeeID string, workDate time.Time) ([]models.AttendancePunch, error) {
	var punches []models.AttendancePunch
	dateOnly := workDate.Format("2006-01-02")
	err := r.db.WithContext(ctx).
		Model(&models.AttendancePunch{}).
		Where("organization_id = ? AND employee_id = ? AND work_date = ?", orgID, employeeID, dateOnly).
		Order("punch_time ASC, created_at ASC").
		Find(&punches).Error
	return punches, err
}

func (r *repository) ListPunches(ctx context.Context, orgID string, q request.ListPunchesQuery) ([]models.AttendancePunch, int64, error) {
	query := r.db.WithContext(ctx).Table("attendance_punches p").
		Select("p.*, e.employee_code, TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name").
		Joins("JOIN employee_identities e ON e.id = p.employee_id").
		Where("p.organization_id = ?", orgID)

	if q.EmployeeID != "" {
		query = query.Where("p.employee_id = ?", q.EmployeeID)
	}
	if q.Date != "" {
		query = query.Where("p.work_date = ?", q.Date)
	}
	if q.From != "" {
		query = query.Where("p.work_date >= ?", q.From)
	}
	if q.To != "" {
		query = query.Where("p.work_date <= ?", q.To)
	}
	if q.PunchType != "" {
		query = query.Where("UPPER(p.punch_type) = UPPER(?)", q.PunchType)
	}
	if q.Source != "" {
		query = query.Where("UPPER(p.source) = UPPER(?)", q.Source)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var items []models.AttendancePunch
	if err := query.Order("p.work_date DESC, p.punch_time DESC").Offset(offset).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) GetAssignedShift(ctx context.Context, orgID, employeeID string, date time.Time) (*shiftmodels.Shift, error) {
	dateOnly := date.Format("2006-01-02")
	var shift shiftmodels.Shift
	err := r.db.WithContext(ctx).Table("shifts s").
		Select("s.*").
		Joins("JOIN employee_shift_assignments esa ON esa.shift_id = s.id").
		Where("esa.organization_id = ? AND esa.employee_id = ? AND esa.effective_from <= ? AND (esa.effective_to IS NULL OR esa.effective_to >= ?) AND esa.status = 'ACTIVE' AND esa.deleted_at IS NULL AND s.deleted_at IS NULL",
			orgID, employeeID, dateOnly, dateOnly).
		Order("esa.effective_from DESC").
		First(&shift).Error
	if err == nil {
		return &shift, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var defShift shiftmodels.Shift
	err = r.db.WithContext(ctx).Table("shifts s").
		Select("s.*").
		Where("s.organization_id = ? AND s.is_default = TRUE AND s.status = 'ACTIVE' AND s.deleted_at IS NULL", orgID).
		First(&defShift).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &defShift, nil
}

func (r *repository) FindShiftByID(ctx context.Context, orgID, shiftID string) (*shiftmodels.Shift, error) {
	var shift shiftmodels.Shift
	err := r.db.WithContext(ctx).Table("shifts s").
		Select("s.*").
		Where("s.organization_id = ? AND s.id = ? AND s.deleted_at IS NULL", orgID, shiftID).
		First(&shift).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &shift, nil
}

func (r *repository) ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("employee_identities").
		Where("organization_id = ? AND id = ? AND deleted_at IS NULL", orgID, employeeID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) GetEmployeeBranchID(ctx context.Context, orgID, employeeID string) (*string, error) {
	var branchID *string
	err := r.db.WithContext(ctx).Table("employee_identities").
		Select("branch_id").
		Where("organization_id = ? AND id = ? AND deleted_at IS NULL", orgID, employeeID).
		Limit(1).
		Scan(&branchID).Error
	return branchID, err
}

func (r *repository) GetOrgTimezone(ctx context.Context, orgID string) (string, error) {
	var val string
	err := r.db.WithContext(ctx).
		Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key = 'timezone'", orgID).
		Limit(1).
		Scan(&val).Error
	if err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val), nil
	}

	var tz string
	err = r.db.WithContext(ctx).
		Table("organizations o").
		Select("c.default_timezone").
		Joins("JOIN countries c ON LOWER(c.iso_code) = LOWER(o.country) OR LOWER(c.name) = LOWER(o.country)").
		Where("o.id = ?", orgID).
		Limit(1).
		Scan(&tz).Error
	if err == nil && strings.TrimSpace(tz) != "" {
		return strings.TrimSpace(tz), nil
	}
	return "Asia/Yangon", nil
}

func (r *repository) GetGracePeriodMinutes(ctx context.Context, orgID string) (int, error) {
	var val string
	err := r.db.WithContext(ctx).
		Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key IN ('attendance_grace_period_minutes', 'grace_period_minutes')", orgID).
		Limit(1).
		Scan(&val).Error
	if err != nil {
		return 15, nil
	}
	if n, convErr := strconv.Atoi(strings.TrimSpace(val)); convErr == nil && n >= 0 {
		return n, nil
	}
	return 15, nil
}

func (r *repository) HasApprovedLeave(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error) {
	dateOnly := date.Format("2006-01-02")
	var count int64
	err := r.db.WithContext(ctx).
		Table("leave_requests").
		Where("organization_id = ? AND employee_id = ? AND request_status = 'APPROVED' AND start_date <= ? AND end_date >= ?", orgID, employeeID, dateOnly, dateOnly).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) IsHoliday(ctx context.Context, orgID string, branchID *string, date time.Time) (bool, error) {
	dateOnly := date.Format("2006-01-02")
	query := r.db.WithContext(ctx).
		Table("holidays").
		Where("organization_id = ? AND deleted_at IS NULL AND start_date <= ? AND end_date >= ?", orgID, dateOnly, dateOnly)
	if branchID != nil && *branchID != "" {
		query = query.Where("(branch_id IS NULL OR branch_id = ?)", *branchID)
	} else {
		query = query.Where("branch_id IS NULL")
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

func (r *repository) IsDateLocked(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error) {
	dateOnly := date.Format("2006-01-02")
	branchID, err := r.GetEmployeeBranchID(ctx, orgID, employeeID)
	if err != nil {
		return false, err
	}

	query := r.db.WithContext(ctx).
		Table("attendance_locks").
		Where("organization_id = ? AND status = 'LOCKED' AND from_date <= ? AND to_date >= ?", orgID, dateOnly, dateOnly)
	if branchID != nil && *branchID != "" {
		query = query.Where("(branch_id IS NULL OR branch_id = ?)", *branchID)
	} else {
		query = query.Where("branch_id IS NULL")
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *repository) CreateLock(ctx context.Context, lock *models.AttendanceLock) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(lock).Error; err != nil {
			return err
		}
		return syncLockedDaysTx(tx, lock.OrganizationID, lock.FromDate, lock.ToDate)
	})
}

func (r *repository) FindLockByID(ctx context.Context, orgID, id string) (*models.AttendanceLock, error) {
	var lock models.AttendanceLock
	err := r.db.WithContext(ctx).Table("attendance_locks l").
		Select(`l.*,
			b.name AS branch_name,
			NULLIF(TRIM(COALESCE(lbe.first_name, '') || ' ' || COALESCE(lbe.last_name, '')), '') AS locked_by_name,
			NULLIF(TRIM(COALESCE(rbe.first_name, '') || ' ' || COALESCE(rbe.last_name, '')), '') AS released_by_name`).
		Joins("LEFT JOIN branches b ON b.id = l.branch_id").
		Joins("LEFT JOIN organization_accounts lb ON lb.id = l.locked_by").
		Joins("LEFT JOIN employee_identities lbe ON lbe.id = lb.employee_id").
		Joins("LEFT JOIN organization_accounts rb ON rb.id = l.released_by").
		Joins("LEFT JOIN employee_identities rbe ON rbe.id = rb.employee_id").
		Where("l.id = ? AND l.organization_id = ?", id, orgID).
		First(&lock).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &lock, nil
}

func (r *repository) ListLocks(ctx context.Context, orgID string, q request.ListLocksQuery) ([]models.AttendanceLock, int64, error) {
	query := r.db.WithContext(ctx).Table("attendance_locks l").
		Select(`l.*,
			b.name AS branch_name,
			NULLIF(TRIM(COALESCE(lbe.first_name, '') || ' ' || COALESCE(lbe.last_name, '')), '') AS locked_by_name,
			NULLIF(TRIM(COALESCE(rbe.first_name, '') || ' ' || COALESCE(rbe.last_name, '')), '') AS released_by_name`).
		Joins("LEFT JOIN branches b ON b.id = l.branch_id").
		Joins("LEFT JOIN organization_accounts lb ON lb.id = l.locked_by").
		Joins("LEFT JOIN employee_identities lbe ON lbe.id = lb.employee_id").
		Joins("LEFT JOIN organization_accounts rb ON rb.id = l.released_by").
		Joins("LEFT JOIN employee_identities rbe ON rbe.id = rb.employee_id").
		Where("l.organization_id = ?", orgID)

	if q.BranchID != "" {
		query = query.Where("l.branch_id = ?", q.BranchID)
	}
	if q.Status != "" {
		query = query.Where("UPPER(l.status) = UPPER(?)", q.Status)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var items []models.AttendanceLock
	if err := query.Order("l.locked_at DESC").Offset(offset).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) ReleaseLock(ctx context.Context, orgID, id, releasedBy string, releasedAt time.Time) (*models.AttendanceLock, error) {
	var lock models.AttendanceLock
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND organization_id = ?", id, orgID).First(&lock).Error; err != nil {
			return err
		}
		if err := tx.Model(&lock).Updates(map[string]any{
			"status":      "RELEASED",
			"released_by": releasedBy,
			"released_at": releasedAt,
			"updated_at":  releasedAt,
		}).Error; err != nil {
			return err
		}
		return syncLockedDaysTx(tx, orgID, lock.FromDate, lock.ToDate)
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return r.FindLockByID(ctx, orgID, id)
}

func (r *repository) SyncLockedDays(ctx context.Context, orgID string, fromDate, toDate time.Time) error {
	return syncLockedDaysTx(r.db.WithContext(ctx), orgID, fromDate, toDate)
}

func syncLockedDaysTx(tx *gorm.DB, orgID string, fromDate, toDate time.Time) error {
	fromStr := fromDate.Format("2006-01-02")
	toStr := toDate.Format("2006-01-02")
	return tx.Exec(`
		UPDATE attendance_days ad
		SET is_locked = EXISTS (
			SELECT 1
			FROM attendance_locks l
			JOIN employee_identities e ON e.id = ad.employee_id
			WHERE l.organization_id = ad.organization_id
			  AND l.status = 'LOCKED'
			  AND l.from_date <= ad.work_date
			  AND l.to_date >= ad.work_date
			  AND (l.branch_id IS NULL OR l.branch_id = e.branch_id)
		)
		WHERE ad.organization_id = ? AND ad.work_date >= ? AND ad.work_date <= ?
	`, orgID, fromStr, toStr).Error
}

func (r *repository) ListTargetEmployeesForRecalc(ctx context.Context, orgID string, employeeID, branchID *string, fromDate, toDate time.Time) ([]string, error) {
	if employeeID != nil && *employeeID != "" {
		return []string{*employeeID}, nil
	}
	query := r.db.WithContext(ctx).Table("employee_identities").
		Select("id").
		Where("organization_id = ? AND deleted_at IS NULL AND (employment_status IS NULL OR UPPER(employment_status) <> 'TERMINATED')", orgID)
	if branchID != nil && *branchID != "" {
		query = query.Where("branch_id = ?", *branchID)
	}
	var ids []string
	if err := query.Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *repository) CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error) {
	return workflowcheck.CheckStepApprover(ctx, r.db, orgID, workflowID, actorAccountID, stepOrder)
}

func (r *repository) GetActiveCorrectionWorkflow(ctx context.Context, orgID string) (*WorkflowSpec, error) {
	var wfID string
	err := r.db.WithContext(ctx).
		Table("approval_workflows").
		Select("id").
		Where("organization_id = ? AND module_type = 'ATTENDANCE_CORRECTION' AND is_active = TRUE AND deleted_at IS NULL", orgID).
		Order("created_at ASC").
		Limit(1).
		Scan(&wfID).Error
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(wfID) == "" {
		return &WorkflowSpec{WorkflowID: nil, TotalSteps: 1}, nil
	}
	var stepCount int64
	if err := r.db.WithContext(ctx).
		Table("approval_workflow_steps").
		Where("workflow_id = ?", wfID).
		Count(&stepCount).Error; err != nil {
		return nil, err
	}
	total := int(stepCount)
	if total <= 0 {
		total = 1
	}
	return &WorkflowSpec{WorkflowID: &wfID, TotalSteps: total}, nil
}

func (r *repository) CreateCorrection(ctx context.Context, corr *models.AttendanceCorrection, approval *models.ApprovalRequest) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(corr).Error; err != nil {
			return err
		}
		if approval != nil {
			approval.EntityID = corr.ID
			if err := tx.Create(approval).Error; err != nil {
				return err
			}
			corr.ApprovalRequestID = &approval.ID
			if err := tx.Model(corr).Update("approval_request_id", approval.ID).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) FindCorrectionByID(ctx context.Context, orgID, id string) (*models.AttendanceCorrection, error) {
	var corr models.AttendanceCorrection
	err := r.db.WithContext(ctx).Table("attendance_corrections c").
		Select(`c.*,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name,
			NULLIF(TRIM(COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, '')), '') as reviewer_name,
			ar.workflow_id,
			COALESCE(ar.current_step_order, 1) as current_step_order,
			COALESCE(ar.total_steps, 1) as total_steps`).
		Joins("JOIN employee_identities e ON e.id = c.employee_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = c.reviewed_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Joins("LEFT JOIN approval_requests ar ON ar.id = c.approval_request_id").
		Where("c.id = ? AND c.organization_id = ?", id, orgID).
		First(&corr).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &corr, nil
}

func (r *repository) FindApprovalRequestByCorrectionID(ctx context.Context, orgID, corrID string) (*models.ApprovalRequest, error) {
	var ar models.ApprovalRequest
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND module_type = 'ATTENDANCE_CORRECTION' AND entity_id = ?", orgID, corrID).
		First(&ar).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &ar, nil
}

func (r *repository) ListCorrections(ctx context.Context, orgID string, q request.ListCorrectionsQuery) ([]models.AttendanceCorrection, int64, error) {
	query := r.db.WithContext(ctx).Table("attendance_corrections c").
		Select(`c.*,
			e.employee_code,
			TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')) as employee_name,
			NULLIF(TRIM(COALESCE(u.first_name, '') || ' ' || COALESCE(u.last_name, '')), '') as reviewer_name,
			ar.workflow_id,
			COALESCE(ar.current_step_order, 1) as current_step_order,
			COALESCE(ar.total_steps, 1) as total_steps`).
		Joins("JOIN employee_identities e ON e.id = c.employee_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = c.reviewed_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Joins("LEFT JOIN approval_requests ar ON ar.id = c.approval_request_id").
		Where("c.organization_id = ?", orgID)

	if q.EmployeeID != "" {
		query = query.Where("c.employee_id = ?", q.EmployeeID)
	}
	if q.Status != "" {
		query = query.Where("LOWER(c.status) = LOWER(?)", q.Status)
	}
	if q.From != "" {
		query = query.Where("c.work_date >= ?", q.From)
	}
	if q.To != "" {
		query = query.Where("c.work_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		query = query.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(COALESCE(c.reason, '')) LIKE ?)",
			like, like, like,
		)
	}

	corrFilterCols := map[string]string{
		"employeeid":     "c.employee_id",
		"employee_id":    "c.employee_id",
		"employeecode":   "e.employee_code",
		"employee_code":  "e.employee_code",
		"employeename":   "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"employee_name":  "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"attendancedate": "c.work_date",
		"workdate":       "c.work_date",
		"work_date":      "c.work_date",
		"status":         "c.status",
		"requeststatus":  "c.status",
		"request_status": "c.status",
		"reason":         "c.reason",
		"createdat":      "c.created_at",
		"created_at":     "c.created_at",
	}
	query = filtering.Apply(query, q.Filter, filtering.Options{Allowed: corrFilterCols})

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	var items []models.AttendanceCorrection
	if err := sorting.Apply(query, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      corrFilterCols,
		Default:      "c.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repository) AdvanceCorrectionStep(ctx context.Context, orgID, corrID string, nextStep int, notes *string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"current_step_order": nextStep,
			"updated_at":         now,
		}
		if notes != nil {
			updates["decision_notes"] = notes
		}
		if err := workflowcheck.RequireUpdated(tx.Table("attendance_corrections").
			Where("organization_id = ? AND id = ? AND status = 'PENDING'", orgID, corrID).
			Update("updated_at", now)); err != nil {
			return err
		}
		return workflowcheck.RequireUpdated(tx.Table("approval_requests").
			Where("organization_id = ? AND module_type = 'ATTENDANCE_CORRECTION' AND entity_id = ? AND current_step_order = ?", orgID, corrID, nextStep-1).
			Updates(updates))
	})
}

func (r *repository) ApproveCorrection(ctx context.Context, corr *models.AttendanceCorrection, day *models.AttendanceDay) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := decideCorrection(tx, corr); err != nil {
			return err
		}
		dateOnly := day.WorkDate.Format("2006-01-02")

		// Save/upsert attendance_days row
		var existing models.AttendanceDay
		err := tx.Where("organization_id = ? AND employee_id = ? AND work_date = ?", day.OrganizationID, day.EmployeeID, dateOnly).
			First(&existing).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := tx.Create(day).Error; err != nil {
				return err
			}
		} else {
			day.ID = existing.ID
			day.CreatedAt = existing.CreatedAt
			if err := tx.Save(day).Error; err != nil {
				return err
			}
		}

		// Sync corrected punches so future recalculations match the approved correction.
		if corr.RequestedCheckIn != nil {
			if err := tx.Where("organization_id = ? AND employee_id = ? AND work_date = ? AND punch_type = 'CHECK_IN'",
				corr.OrganizationID, corr.EmployeeID, dateOnly).
				Delete(&models.AttendancePunch{}).Error; err != nil {
				return err
			}
			inPunch := &models.AttendancePunch{
				OrganizationID:  corr.OrganizationID,
				EmployeeID:      corr.EmployeeID,
				AttendanceDayID: &day.ID,
				PunchType:       "CHECK_IN",
				PunchTime:       *corr.RequestedCheckIn,
				WorkDate:        day.WorkDate,
				Source:          "CORRECTION",
				Notes:           &corr.Reason,
				CreatedBy:       corr.ReviewedByAccountID,
				CreatedAt:       time.Now().UTC(),
			}
			if err := tx.Create(inPunch).Error; err != nil {
				return err
			}
		}
		if corr.RequestedCheckOut != nil {
			if err := tx.Where("organization_id = ? AND employee_id = ? AND work_date = ? AND punch_type = 'CHECK_OUT'",
				corr.OrganizationID, corr.EmployeeID, dateOnly).
				Delete(&models.AttendancePunch{}).Error; err != nil {
				return err
			}
			outPunch := &models.AttendancePunch{
				OrganizationID:  corr.OrganizationID,
				EmployeeID:      corr.EmployeeID,
				AttendanceDayID: &day.ID,
				PunchType:       "CHECK_OUT",
				PunchTime:       *corr.RequestedCheckOut,
				WorkDate:        day.WorkDate,
				Source:          "CORRECTION",
				Notes:           &corr.Reason,
				CreatedBy:       corr.ReviewedByAccountID,
				CreatedAt:       time.Now().UTC(),
			}
			if err := tx.Create(outPunch).Error; err != nil {
				return err
			}
		}

		corr.AttendanceDayID = &day.ID
		return tx.Table("attendance_corrections").
			Where("id = ? AND organization_id = ?", corr.ID, corr.OrganizationID).
			Update("attendance_day_id", day.ID).Error
	})
}

// decideCorrection records the final decision. It returns workflowcheck.ErrStateChanged unless
// the correction is still PENDING at the workflow step the decision was made on.
func decideCorrection(tx *gorm.DB, corr *models.AttendanceCorrection) error {
	if err := workflowcheck.RequireUpdated(tx.Table("attendance_corrections").
		Where("id = ? AND organization_id = ? AND status = 'PENDING'", corr.ID, corr.OrganizationID).
		Updates(map[string]any{
			"status":                 corr.Status,
			"reviewed_by_account_id": corr.ReviewedByAccountID,
			"reviewed_at":            corr.ReviewedAt,
			"review_notes":           corr.ReviewNotes,
			"updated_at":             corr.UpdatedAt,
		})); err != nil {
		return err
	}
	if corr.ApprovalRequestID == nil {
		return nil
	}
	return workflowcheck.RequireUpdated(tx.Table("approval_requests").
		Where("id = ? AND organization_id = ? AND current_step_order = ?", *corr.ApprovalRequestID, corr.OrganizationID, corr.CurrentStepOrder).
		Updates(map[string]any{
			"status":         corr.Status,
			"decided_by":     corr.ReviewedByAccountID,
			"decided_at":     corr.ReviewedAt,
			"decision_notes": corr.ReviewNotes,
			"updated_at":     corr.UpdatedAt,
		}))
}

func (r *repository) RejectCorrection(ctx context.Context, corr *models.AttendanceCorrection) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return decideCorrection(tx, corr)
	})
}
