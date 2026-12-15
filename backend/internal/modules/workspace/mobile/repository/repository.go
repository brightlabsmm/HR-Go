package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"

	attendancemodels "hrgo/backend/internal/modules/workspace/attendance/models"
	authmodels "hrgo/backend/internal/modules/workspace/auth/models"
	employeemodels "hrgo/backend/internal/modules/workspace/employee/models"
	holidaymodels "hrgo/backend/internal/modules/workspace/holiday/models"
	"hrgo/backend/internal/modules/workspace/mobile/models"
	"hrgo/backend/internal/modules/workspace/mobile/request"
	shiftmodels "hrgo/backend/internal/modules/workspace/shift/models"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	FindAccountByIdentifier(ctx context.Context, orgCode, identifier string) (*authmodels.OrganizationAccount, error)
	FindAccountByID(ctx context.Context, accountID string) (*authmodels.OrganizationAccount, error)
	FindEmployeeByID(ctx context.Context, employeeID string) (*employeemodels.Employee, error)
	GetEmployeeFullDetails(ctx context.Context, orgID, employeeID string) (*employeemodels.Employee, *employeemodels.EmployeeProfile, error)
	ListPositionHistory(ctx context.Context, orgID, employeeID string) ([]employeemodels.EmployeePositionHistory, error)
	GetOrgTimezone(ctx context.Context, orgID string) (string, error)
	GetGracePeriodMinutes(ctx context.Context, orgID string) (int, error)
	GetWorkDays(ctx context.Context, orgID string) ([]string, error)
	UpsertDevice(ctx context.Context, device *models.MobileDevice) error
	CreateSession(ctx context.Context, session *authmodels.WorkspaceSession) error
	UpdateLastLogin(ctx context.Context, accountID string) error
	UpdatePassword(ctx context.Context, accountID, passwordHash string) error

	GetAssignedShift(ctx context.Context, orgID, employeeID string, date time.Time) (*shiftmodels.Shift, error)
	IsDateLocked(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error)
	CreatePunch(ctx context.Context, punch *attendancemodels.AttendancePunch) error
	GetTodayAttendance(ctx context.Context, orgID, employeeID string, date time.Time) (*attendancemodels.AttendanceDay, error)
	SaveAttendance(ctx context.Context, record *attendancemodels.AttendanceDay) error
	ListAttendanceHistory(ctx context.Context, orgID, employeeID string, q request.MobileAttendanceHistoryQuery) ([]attendancemodels.AttendanceDay, int64, error)
	GetMonthlyAttendance(ctx context.Context, orgID, employeeID string, startDate, endDate time.Time) ([]attendancemodels.AttendanceDay, error)
	GetMonthlyHolidays(ctx context.Context, orgID string, branchID *string, startDate, endDate time.Time) ([]holidaymodels.Holiday, error)

	CreateCorrection(ctx context.Context, corr *attendancemodels.AttendanceCorrection) error
	FindRecordByID(ctx context.Context, orgID, recordID string) (*attendancemodels.AttendanceDay, error)
	FindCorrectionByID(ctx context.Context, orgID, employeeID, id string) (*models.MobileCorrectionRow, error)
	ListCorrections(ctx context.Context, orgID, employeeID string, q request.ListMobileCorrectionsQuery) ([]models.MobileCorrectionRow, int64, error)

	RecordOfflineEvent(ctx context.Context, event *models.OfflineAttendanceEvent) error
	MarkOfflineEventSynced(ctx context.Context, eventID string, syncedAt time.Time) error
	RecordSyncResult(ctx context.Context, res *models.SynchronizationResult) error
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) FindAccountByIdentifier(ctx context.Context, orgCode, identifier string) (*authmodels.OrganizationAccount, error) {
	var acc authmodels.OrganizationAccount
	q := r.db.WithContext(ctx).
		Preload("Organization").
		Preload("Employee").
		Preload("UserRoles.Role.Permissions").
		Joins("JOIN organizations o ON o.id = organization_accounts.organization_id").
		Joins("JOIN employee_identities e ON e.id = organization_accounts.employee_id").
		Where("e.deleted_at IS NULL AND o.deleted_at IS NULL").
		Where("(LOWER(organization_accounts.identifier) = LOWER(?) OR LOWER(e.email) = LOWER(?) OR LOWER(e.employee_code) = LOWER(?))", identifier, identifier, identifier)

	if strings.TrimSpace(orgCode) != "" {
		q = q.Where("LOWER(o.code) = LOWER(?)", strings.TrimSpace(orgCode))
	}

	err := q.Order("organization_accounts.created_at DESC").First(&acc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &acc, nil
}

func (r *repository) FindAccountByID(ctx context.Context, accountID string) (*authmodels.OrganizationAccount, error) {
	var acc authmodels.OrganizationAccount
	err := r.db.WithContext(ctx).
		Preload("Organization").
		Preload("Employee").
		Preload("UserRoles.Role.Permissions").
		Where("id = ?", accountID).
		First(&acc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &acc, nil
}

func (r *repository) FindEmployeeByID(ctx context.Context, employeeID string) (*employeemodels.Employee, error) {
	var emp employeemodels.Employee
	err := r.db.WithContext(ctx).Where("id = ? AND deleted_at IS NULL", employeeID).First(&emp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repository) GetEmployeeFullDetails(ctx context.Context, orgID, employeeID string) (*employeemodels.Employee, *employeemodels.EmployeeProfile, error) {
	var emp employeemodels.Employee
	err := r.db.WithContext(ctx).Table("employee_identities e").
		Select("e.*, b.name as branch_name, d.name as department_name, p.name as position_title").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Where("e.id = ? AND e.organization_id = ? AND e.deleted_at IS NULL", employeeID, orgID).
		First(&emp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var prof employeemodels.EmployeeProfile
	if err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).First(&prof).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &emp, nil, nil
		}
		return nil, nil, err
	}

	return &emp, &prof, nil
}

func (r *repository) ListPositionHistory(ctx context.Context, orgID, employeeID string) ([]employeemodels.EmployeePositionHistory, error) {
	var items []employeemodels.EmployeePositionHistory
	err := r.db.WithContext(ctx).Table("employee_position_histories h").
		Select("h.*, p_old.name as old_position_title, p_new.name as new_position_title").
		Joins("LEFT JOIN positions p_old ON p_old.id = h.old_position_id").
		Joins("LEFT JOIN positions p_new ON p_new.id = h.new_position_id").
		Where("h.organization_id = ? AND h.employee_id = ?", orgID, employeeID).
		Order("h.effective_date DESC, h.created_at DESC").
		Scan(&items).Error
	return items, err
}

func (r *repository) GetOrgTimezone(ctx context.Context, orgID string) (string, error) {
	var val string
	err := r.db.WithContext(ctx).Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key = 'timezone'", orgID).
		Limit(1).
		Scan(&val).Error
	if err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val), nil
	}

	var tz string
	err = r.db.WithContext(ctx).Table("organizations o").
		Select("c.default_timezone").
		Joins("JOIN countries c ON LOWER(c.iso_code) = LOWER(o.country) OR LOWER(c.name) = LOWER(o.country)").
		Where("o.id = ?", orgID).
		Limit(1).
		Scan(&tz).Error
	if err == nil && strings.TrimSpace(tz) != "" {
		return strings.TrimSpace(tz), nil
	}
	return "UTC", nil
}

func (r *repository) GetGracePeriodMinutes(ctx context.Context, orgID string) (int, error) {
	var val string
	err := r.db.WithContext(ctx).Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key = 'grace_period_minutes'", orgID).
		Limit(1).
		Scan(&val).Error
	if err == nil && strings.TrimSpace(val) != "" {
		if mins, convErr := strconv.Atoi(strings.TrimSpace(val)); convErr == nil && mins >= 0 {
			return mins, nil
		}
	}
	return 15, nil
}

func (r *repository) GetWorkDays(ctx context.Context, orgID string) ([]string, error) {
	var val string
	err := r.db.WithContext(ctx).Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key = 'work_days'", orgID).
		Limit(1).
		Scan(&val).Error
	if err == nil && strings.TrimSpace(val) != "" {
		parts := strings.Split(val, ",")
		days := make([]string, 0, len(parts))
		for _, p := range parts {
			if d := strings.ToUpper(strings.TrimSpace(p)); d != "" {
				days = append(days, d)
			}
		}
		if len(days) > 0 {
			return days, nil
		}
	}
	return []string{"MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY"}, nil
}

func (r *repository) UpsertDevice(ctx context.Context, device *models.MobileDevice) error {
	var existing models.MobileDevice
	err := r.db.WithContext(ctx).
		Where("organization_account_id = ? AND device_identifier = ?", device.OrganizationAccountID, device.DeviceIdentifier).
		First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return r.db.WithContext(ctx).Create(device).Error
		}
		return err
	}
	device.ID = existing.ID
	device.CreatedAt = existing.CreatedAt
	return r.db.WithContext(ctx).Save(device).Error
}

func (r *repository) CreateSession(ctx context.Context, session *authmodels.WorkspaceSession) error {
	return r.db.WithContext(ctx).Create(session).Error
}

func (r *repository) UpdateLastLogin(ctx context.Context, accountID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&authmodels.OrganizationAccount{}).
		Where("id = ?", accountID).
		Update("last_login_at", &now).Error
}

func (r *repository) UpdatePassword(ctx context.Context, accountID, passwordHash string) error {
	return r.db.WithContext(ctx).
		Model(&authmodels.OrganizationAccount{}).
		Where("id = ?", accountID).
		Updates(map[string]interface{}{
			"password_hash":        passwordHash,
			"must_change_password": false,
		}).Error
}

func (r *repository) GetAssignedShift(ctx context.Context, orgID, employeeID string, date time.Time) (*shiftmodels.Shift, error) {
	dateOnly := date.Format("2006-01-02")
	var shift shiftmodels.Shift

	err := r.db.WithContext(ctx).Table("shifts s").
		// Without Select, a joined query lists every model field, including the
		// read-only BranchName, which shifts does not have.
		Select("s.*").
		Joins("JOIN employee_shift_assignments a ON a.shift_id = s.id").
		Where("a.organization_id = ? AND a.employee_id = ? AND a.status = 'ACTIVE' AND a.deleted_at IS NULL AND s.deleted_at IS NULL", orgID, employeeID).
		Where("a.effective_from <= ? AND (a.effective_to IS NULL OR a.effective_to >= ?)", dateOnly, dateOnly).
		Order("a.effective_from DESC").
		First(&shift).Error

	if err == nil {
		return &shift, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	err = r.db.WithContext(ctx).
		Where("organization_id = ? AND is_default = TRUE AND status = 'ACTIVE' AND deleted_at IS NULL", orgID).
		First(&shift).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &shift, nil
}

func (r *repository) IsDateLocked(ctx context.Context, orgID, employeeID string, date time.Time) (bool, error) {
	dateOnly := date.Format("2006-01-02")
	var branchID *string
	if err := r.db.WithContext(ctx).Table("employee_identities").
		Select("branch_id").
		Where("organization_id = ? AND id = ? AND deleted_at IS NULL", orgID, employeeID).
		Limit(1).Scan(&branchID).Error; err != nil {
		return false, err
	}
	tx := r.db.WithContext(ctx).Table("attendance_locks").
		Where("organization_id = ? AND status = 'LOCKED' AND from_date <= ? AND to_date >= ?", orgID, dateOnly, dateOnly)
	if branchID != nil && *branchID != "" {
		tx = tx.Where("(branch_id IS NULL OR branch_id = ?)", *branchID)
	} else {
		tx = tx.Where("branch_id IS NULL")
	}
	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *repository) CreatePunch(ctx context.Context, punch *attendancemodels.AttendancePunch) error {
	return r.db.WithContext(ctx).Create(punch).Error
}

func (r *repository) GetTodayAttendance(ctx context.Context, orgID, employeeID string, date time.Time) (*attendancemodels.AttendanceDay, error) {
	dateOnly := date.Format("2006-01-02")
	var record attendancemodels.AttendanceDay
	err := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, s.shift_name").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Where("a.organization_id = ? AND a.employee_id = ? AND a.work_date = ?", orgID, employeeID, dateOnly).
		First(&record).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (r *repository) SaveAttendance(ctx context.Context, record *attendancemodels.AttendanceDay) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing attendancemodels.AttendanceDay
		dateOnly := record.WorkDate.Format("2006-01-02")
		if record.LastCalculatedAt.IsZero() {
			record.LastCalculatedAt = time.Now().UTC()
		}
		err := tx.Where("organization_id = ? AND employee_id = ? AND work_date = ?", record.OrganizationID, record.EmployeeID, dateOnly).
			First(&existing).Error
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if err := tx.Create(record).Error; err != nil {
				return err
			}
		} else {
			record.ID = existing.ID
			record.CreatedAt = existing.CreatedAt
			if err := tx.Save(record).Error; err != nil {
				return err
			}
		}
		return tx.Table("attendance_punches").
			Where("organization_id = ? AND employee_id = ? AND work_date = ? AND (attendance_day_id IS NULL OR attendance_day_id <> ?)",
				record.OrganizationID, record.EmployeeID, dateOnly, record.ID).
			Update("attendance_day_id", record.ID).Error
	})
}

func (r *repository) ListAttendanceHistory(ctx context.Context, orgID, employeeID string, q request.MobileAttendanceHistoryQuery) ([]attendancemodels.AttendanceDay, int64, error) {
	var records []attendancemodels.AttendanceDay
	var total int64

	db := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, s.shift_name").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Where("a.organization_id = ? AND a.employee_id = ?", orgID, employeeID)

	if q.StartDate != nil && *q.StartDate != "" {
		db = db.Where("a.work_date >= ?", *q.StartDate)
	}
	if q.EndDate != nil && *q.EndDate != "" {
		db = db.Where("a.work_date <= ?", *q.EndDate)
	}
	if q.Status != nil && *q.Status != "" {
		db = db.Where("LOWER(a.status) = LOWER(?)", *q.Status)
	}

	attCols := map[string]string{
		"attendancedate":    "a.work_date",
		"attendance_date":   "a.work_date",
		"workdate":          "a.work_date",
		"work_date":         "a.work_date",
		"date":              "a.work_date",
		"status":            "a.status",
		"attendancestatus":  "a.status",
		"attendance_status": "a.status",
		"source":            "a.source",
		"checkin":           "a.check_in",
		"checkout":          "a.check_out",
		"lateminutes":       "a.late_minutes",
		"workedminutes":     "a.worked_minutes",
		"createdat":         "a.created_at",
	}
	db = filtering.Apply(db, q.Filter, filtering.Options{Allowed: attCols})

	if err := db.Count(&total).Error; err != nil {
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

	err := sorting.Apply(db, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      attCols,
		Default:      "a.work_date DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&records).Error
	return records, total, err
}

func (r *repository) GetMonthlyAttendance(ctx context.Context, orgID, employeeID string, startDate, endDate time.Time) ([]attendancemodels.AttendanceDay, error) {
	var records []attendancemodels.AttendanceDay
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND employee_id = ? AND work_date >= ? AND work_date <= ?",
			orgID, employeeID, startDate.Format("2006-01-02"), endDate.Format("2006-01-02")).
		Order("work_date ASC").
		Find(&records).Error
	return records, err
}

func (r *repository) GetMonthlyHolidays(ctx context.Context, orgID string, branchID *string, startDate, endDate time.Time) ([]holidaymodels.Holiday, error) {
	var holidays []holidaymodels.Holiday
	q := r.db.WithContext(ctx).
		Where("organization_id = ? AND deleted_at IS NULL", orgID).
		Where("start_date <= ? AND end_date >= ?", endDate.Format("2006-01-02"), startDate.Format("2006-01-02"))

	if branchID != nil && *branchID != "" {
		q = q.Where("(branch_id IS NULL OR branch_id = ?)", *branchID)
	} else {
		q = q.Where("branch_id IS NULL")
	}

	err := q.Find(&holidays).Error
	return holidays, err
}

func (r *repository) CreateCorrection(ctx context.Context, corr *attendancemodels.AttendanceCorrection) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(corr).Error; err != nil {
			return err
		}

		var wfID string
		_ = tx.Table("approval_workflows").
			Select("id").
			Where("organization_id = ? AND module_type = 'ATTENDANCE_CORRECTION' AND is_active = TRUE AND deleted_at IS NULL", corr.OrganizationID).
			Order("created_at ASC").
			Limit(1).
			Scan(&wfID).Error

		var wfPtr *string
		totalSteps := 1
		if strings.TrimSpace(wfID) != "" {
			wfPtr = &wfID
			var cnt int64
			if err := tx.Table("approval_workflow_steps").Where("workflow_id = ?", wfID).Count(&cnt).Error; err == nil && cnt > 0 {
				totalSteps = int(cnt)
			}
		}

		empID := corr.EmployeeID
		ar := &attendancemodels.ApprovalRequest{
			OrganizationID:   corr.OrganizationID,
			WorkflowID:       wfPtr,
			ModuleType:       "ATTENDANCE_CORRECTION",
			EntityID:         corr.ID,
			RequesterID:      &empID,
			Status:           corr.Status,
			CurrentStepOrder: 1,
			TotalSteps:       totalSteps,
			CreatedAt:        corr.CreatedAt,
			UpdatedAt:        corr.UpdatedAt,
		}
		if err := tx.Create(ar).Error; err != nil {
			return err
		}
		corr.ApprovalRequestID = &ar.ID
		return tx.Model(corr).Update("approval_request_id", ar.ID).Error
	})
}

func (r *repository) FindRecordByID(ctx context.Context, orgID, recordID string) (*attendancemodels.AttendanceDay, error) {
	var rec attendancemodels.AttendanceDay
	err := r.db.WithContext(ctx).Table("attendance_days a").
		Select("a.*, s.shift_name").
		Joins("LEFT JOIN shifts s ON s.id = a.shift_id").
		Where("a.organization_id = ? AND a.id = ?", orgID, recordID).
		First(&rec).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &rec, nil
}

func (r *repository) FindCorrectionByID(ctx context.Context, orgID, employeeID, id string) (*models.MobileCorrectionRow, error) {
	var row models.MobileCorrectionRow
	err := r.db.WithContext(ctx).Table("attendance_corrections c").
		Select("c.*, e.employee_code, (e.first_name || ' ' || e.last_name) as employee_name, COALESCE(c.original_check_in, r.check_in) as original_check_in, COALESCE(c.original_check_out, r.check_out) as original_check_out, (u.first_name || ' ' || u.last_name) as reviewer_name").
		Joins("JOIN employee_identities e ON e.id = c.employee_id").
		Joins("LEFT JOIN attendance_days r ON r.id = c.attendance_day_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = c.reviewed_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("c.organization_id = ? AND c.employee_id = ? AND c.id = ?", orgID, employeeID, id).
		First(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *repository) ListCorrections(ctx context.Context, orgID, employeeID string, q request.ListMobileCorrectionsQuery) ([]models.MobileCorrectionRow, int64, error) {
	var items []models.MobileCorrectionRow
	var total int64

	db := r.db.WithContext(ctx).Table("attendance_corrections c").
		Select("c.*, e.employee_code, (e.first_name || ' ' || e.last_name) as employee_name, COALESCE(c.original_check_in, r.check_in) as original_check_in, COALESCE(c.original_check_out, r.check_out) as original_check_out, (u.first_name || ' ' || u.last_name) as reviewer_name").
		Joins("JOIN employee_identities e ON e.id = c.employee_id").
		Joins("LEFT JOIN attendance_days r ON r.id = c.attendance_day_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = c.reviewed_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("c.organization_id = ? AND c.employee_id = ?", orgID, employeeID)

	if q.Status != nil && *q.Status != "" {
		db = db.Where("LOWER(c.status) = LOWER(?)", *q.Status)
	}
	if q.From != nil && *q.From != "" {
		db = db.Where("c.work_date >= ?", *q.From)
	}
	if q.To != nil && *q.To != "" {
		db = db.Where("c.work_date <= ?", *q.To)
	}

	corrCols := map[string]string{
		"attendancedate":  "c.work_date",
		"attendance_date": "c.work_date",
		"workdate":        "c.work_date",
		"work_date":       "c.work_date",
		"date":            "c.work_date",
		"status":          "c.status",
		"requeststatus":   "c.status",
		"request_status":  "c.status",
		"createdat":       "c.created_at",
		"created_at":      "c.created_at",
	}
	db = filtering.Apply(db, q.Filter, filtering.Options{Allowed: corrCols})

	if err := db.Count(&total).Error; err != nil {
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

	err := sorting.Apply(db, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      corrCols,
		Default:      "c.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repository) RecordOfflineEvent(ctx context.Context, event *models.OfflineAttendanceEvent) error {
	var existing models.OfflineAttendanceEvent
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND employee_id = ? AND local_event_id = ?", event.OrganizationID, event.EmployeeID, event.LocalEventID).
		First(&existing).Error
	if err == nil {
		event.ID = existing.ID
		event.SyncStatus = existing.SyncStatus
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *repository) MarkOfflineEventSynced(ctx context.Context, eventID string, syncedAt time.Time) error {
	return r.db.WithContext(ctx).
		Model(&models.OfflineAttendanceEvent{}).
		Where("id = ?", eventID).
		Updates(map[string]any{
			"sync_status": "SYNCED",
			"synced_at":   &syncedAt,
		}).Error
}

func (r *repository) RecordSyncResult(ctx context.Context, res *models.SynchronizationResult) error {
	return r.db.WithContext(ctx).Create(res).Error
}
