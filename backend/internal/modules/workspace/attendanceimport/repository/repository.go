package repository

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hrgo/backend/internal/modules/workspace/attendanceimport/models"
	"hrgo/backend/internal/modules/workspace/attendanceimport/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type ExportRow struct {
	EmployeeCode      string     `gorm:"column:employee_code"`
	EmployeeName      string     `gorm:"column:employee_name"`
	BranchName        *string    `gorm:"column:branch_name"`
	ShiftName         *string    `gorm:"column:shift_name"`
	AttendanceDate    time.Time  `gorm:"column:attendance_date"`
	CheckIn           *time.Time `gorm:"column:check_in"`
	CheckOut          *time.Time `gorm:"column:check_out"`
	AttendanceStatus  string     `gorm:"column:attendance_status"`
	LateMinutes       int        `gorm:"column:late_minutes"`
	EarlyLeaveMinutes int        `gorm:"column:early_leave_minutes"`
	WorkedMinutes     int        `gorm:"column:worked_minutes"`
	Source            string     `gorm:"column:source"`
	Remarks           *string    `gorm:"column:remarks"`
}

type ImportRecordUpsert struct {
	ID               string     `gorm:"column:id;default:gen_random_uuid()"`
	OrganizationID   string     `gorm:"column:organization_id"`
	EmployeeID       string     `gorm:"column:employee_id"`
	AttendanceDate   time.Time  `gorm:"column:work_date;type:date"`
	CheckIn          *time.Time `gorm:"column:check_in"`
	CheckOut         *time.Time `gorm:"column:check_out"`
	AttendanceStatus string     `gorm:"column:status"`
	WorkedMinutes    int        `gorm:"column:worked_minutes"`
	Source           string     `gorm:"column:source"`
	Remarks          *string    `gorm:"column:remarks"`
	LastCalculatedAt time.Time  `gorm:"column:last_calculated_at"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at"`
}

func (ImportRecordUpsert) TableName() string {
	return "attendance_days"
}

type Repository interface {
	GetOrgTimezone(ctx context.Context, orgID string) string
	FindEmployeeIDByCode(ctx context.Context, orgID, employeeCode string) (string, error)
	IsDateLocked(ctx context.Context, orgID, employeeID string, workDate time.Time) (bool, error)
	UpsertAttendanceRecord(ctx context.Context, rec *ImportRecordUpsert) error
	CreateBatch(ctx context.Context, batch *models.AttendanceImportBatch) error
	ListBatches(ctx context.Context, orgID string, q request.ListImportBatchesQuery) ([]models.AttendanceImportBatch, int64, error)
	ListExportRows(ctx context.Context, orgID string, q request.ExportAttendanceQuery) ([]ExportRow, error)
}

type repo struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repo{db: db}
}

func (r *repo) GetOrgTimezone(ctx context.Context, orgID string) string {
	var val string
	err := r.db.WithContext(ctx).
		Table("organization_settings").
		Select("setting_value").
		Where("organization_id = ? AND setting_key = 'timezone'", orgID).
		Limit(1).
		Scan(&val).Error
	if err == nil && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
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
		return strings.TrimSpace(tz)
	}
	return "Asia/Yangon"
}

func (r *repo) FindEmployeeIDByCode(ctx context.Context, orgID, employeeCode string) (string, error) {
	var id string
	err := r.db.WithContext(ctx).
		Table("employee_identities").
		Select("id").
		Where("organization_id = ? AND employee_code = ? AND deleted_at IS NULL", orgID, employeeCode).
		Take(&id).Error
	return id, err
}

func (r *repo) IsDateLocked(ctx context.Context, orgID, employeeID string, workDate time.Time) (bool, error) {
	dateOnly := workDate.Format("2006-01-02")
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

func (r *repo) UpsertAttendanceRecord(ctx context.Context, rec *ImportRecordUpsert) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if rec.LastCalculatedAt.IsZero() {
			rec.LastCalculatedAt = time.Now().UTC()
		}
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "organization_id"},
				{Name: "employee_id"},
				{Name: "work_date"},
			},
			DoUpdates: clause.AssignmentColumns([]string{
				"check_in", "check_out", "status", "worked_minutes", "source", "remarks", "last_calculated_at", "updated_at",
			}),
		}).Create(rec).Error; err != nil {
			return err
		}

		dateOnly := rec.AttendanceDate.Format("2006-01-02")
		var dayID string
		if err := tx.Table("attendance_days").Select("id").
			Where("organization_id = ? AND employee_id = ? AND work_date = ?", rec.OrganizationID, rec.EmployeeID, dateOnly).
			Take(&dayID).Error; err != nil {
			return err
		}

		if rec.CheckIn != nil {
			if err := tx.Table("attendance_punches").
				Where("organization_id = ? AND employee_id = ? AND work_date = ? AND punch_type = 'CHECK_IN'",
					rec.OrganizationID, rec.EmployeeID, dateOnly).
				Delete(nil).Error; err != nil {
				return err
			}
			if err := tx.Table("attendance_punches").Create(map[string]any{
				"organization_id":   rec.OrganizationID,
				"employee_id":       rec.EmployeeID,
				"attendance_day_id": dayID,
				"punch_type":        "CHECK_IN",
				"punch_time":        *rec.CheckIn,
				"work_date":         dateOnly,
				"source":            rec.Source,
				"notes":             rec.Remarks,
				"created_at":        rec.UpdatedAt,
			}).Error; err != nil {
				return err
			}
		}

		if rec.CheckOut != nil {
			if err := tx.Table("attendance_punches").
				Where("organization_id = ? AND employee_id = ? AND work_date = ? AND punch_type = 'CHECK_OUT'",
					rec.OrganizationID, rec.EmployeeID, dateOnly).
				Delete(nil).Error; err != nil {
				return err
			}
			if err := tx.Table("attendance_punches").Create(map[string]any{
				"organization_id":   rec.OrganizationID,
				"employee_id":       rec.EmployeeID,
				"attendance_day_id": dayID,
				"punch_type":        "CHECK_OUT",
				"punch_time":        *rec.CheckOut,
				"work_date":         dateOnly,
				"source":            rec.Source,
				"notes":             rec.Remarks,
				"created_at":        rec.UpdatedAt,
			}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *repo) CreateBatch(ctx context.Context, batch *models.AttendanceImportBatch) error {
	return r.db.WithContext(ctx).Create(batch).Error
}

func (r *repo) ListBatches(ctx context.Context, orgID string, q request.ListImportBatchesQuery) ([]models.AttendanceImportBatch, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.AttendanceImportBatch{}).Where("organization_id = ?", orgID)
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("LOWER(file_reference) LIKE ?", like)
	}
	if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(import_status) = LOWER(?)", status)
	}

	batchCols := map[string]string{
		"filereference":       "file_reference",
		"file_reference":      "file_reference",
		"status":              "import_status",
		"importstatus":        "import_status",
		"import_status":       "import_status",
		"totalrows":           "total_rows",
		"total_rows":          "total_rows",
		"successrows":         "success_rows",
		"success_rows":        "success_rows",
		"failedrows":          "failed_rows",
		"failed_rows":         "failed_rows",
		"importedbyaccountid": "imported_by_account_id",
		"createdat":           "created_at",
		"created_at":          "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: batchCols})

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
	var items []models.AttendanceImportBatch
	if err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      batchCols,
		Default:      "created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *repo) ListExportRows(ctx context.Context, orgID string, q request.ExportAttendanceQuery) ([]ExportRow, error) {
	tx := r.db.WithContext(ctx).
		Table("attendance_days ar").
		Select(`e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			b.name AS branch_name,
			s.shift_name,
			ar.work_date AS attendance_date,
			ar.check_in,
			ar.check_out,
			ar.status AS attendance_status,
			ar.late_minutes,
			ar.early_leave_minutes,
			ar.worked_minutes,
			ar.source,
			ar.remarks`).
		Joins("JOIN employee_identities e ON e.id = ar.employee_id").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN shifts s ON s.id = ar.shift_id").
		Where("ar.organization_id = ?", orgID)

	if q.From != "" {
		tx = tx.Where("ar.work_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("ar.work_date <= ?", q.To)
	}
	if q.BranchID != "" {
		tx = tx.Where("e.branch_id = ?", q.BranchID)
	}
	if q.Status != "" {
		tx = tx.Where("LOWER(ar.status) = LOWER(?)", q.Status)
	}

	var rows []ExportRow
	if err := tx.Order("ar.work_date DESC, e.employee_code ASC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
