package repository

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hrgo/backend/internal/modules/workspace/lifecycle/models"
	"hrgo/backend/internal/modules/workspace/lifecycle/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
	"hrgo/backend/internal/shared/workflowcheck"
)

type EmployeeSnapshotSource struct {
	EmployeeID    string
	DateOfJoining *time.Time
	Status        string
	EmployeeJSON  json.RawMessage
	ProfileJSON   json.RawMessage
}

type Repository interface {
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	GetEmployeeSnapshotSource(ctx context.Context, orgID, employeeID string) (*EmployeeSnapshotSource, error)

	ListContracts(ctx context.Context, orgID, employeeID string, q request.ListContractsQuery) ([]models.EmploymentContract, int64, error)
	FindContractByID(ctx context.Context, orgID, employeeID, contractID string) (*models.EmploymentContract, error)
	CreateContract(ctx context.Context, m *models.EmploymentContract) error
	UpdateContract(ctx context.Context, m *models.EmploymentContract) error
	SoftDeleteContract(ctx context.Context, orgID, employeeID, contractID string) error

	ListDocuments(ctx context.Context, orgID, employeeID string, q request.ListDocumentsQuery) ([]models.EmployeeDocument, int64, error)
	FindDocumentByID(ctx context.Context, orgID, employeeID, documentID string) (*models.EmployeeDocument, error)
	CreateDocument(ctx context.Context, m *models.EmployeeDocument) error
	SoftDeleteDocument(ctx context.Context, orgID, employeeID, documentID string) error

	ListServiceYears(ctx context.Context, orgID, employeeID string, q request.ListServiceYearsQuery) ([]models.EmployeeServiceYear, int64, error)
	UpsertServiceYear(ctx context.Context, m *models.EmployeeServiceYear) error

	ListExitRecords(ctx context.Context, orgID, employeeID string, q request.ListExitRecordsQuery) ([]models.EmployeeExitRecord, int64, error)
	ListHistories(ctx context.Context, orgID, employeeID string, q request.ListHistoriesQuery) ([]models.EmployeeHistory, int64, error)
	FindExitRecord(ctx context.Context, orgID, employeeID, exitID string) (*models.EmployeeExitRecord, error)
	DecideExitRequest(ctx context.Context, orgID, exitID, decision string, decidedAt time.Time) error
	RecordExitWithSnapshot(
		ctx context.Context,
		exit *models.EmployeeExitRecord,
		hist *models.EmployeeHistory,
		newEmploymentStatus string,
	) error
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

func (r *repo) GetEmployeeSnapshotSource(ctx context.Context, orgID, employeeID string) (*EmployeeSnapshotSource, error) {
	var empRow map[string]any
	if err := r.db.WithContext(ctx).
		Table("employee_identities").
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", employeeID, orgID).
		Take(&empRow).Error; err != nil {
		return nil, err
	}

	var profRow map[string]any
	_ = r.db.WithContext(ctx).
		Table("employee_profiles").
		Where("employee_id = ? AND organization_id = ?", employeeID, orgID).
		Take(&profRow).Error

	empBytes, err := json.Marshal(empRow)
	if err != nil {
		return nil, err
	}
	var profBytes []byte
	if len(profRow) > 0 {
		profBytes, _ = json.Marshal(profRow)
	}

	src := &EmployeeSnapshotSource{
		EmployeeID:   employeeID,
		EmployeeJSON: empBytes,
		ProfileJSON:  profBytes,
	}
	if v, ok := empRow["employment_status"].(string); ok {
		src.Status = v
	}
	switch dt := empRow["date_of_joining"].(type) {
	case time.Time:
		src.DateOfJoining = &dt
	case string:
		if parsed, parseErr := time.Parse("2006-01-02", dt); parseErr == nil {
			src.DateOfJoining = &parsed
		}
	}
	return src, nil
}

func (r *repo) ListContracts(ctx context.Context, orgID, employeeID string, q request.ListContractsQuery) ([]models.EmploymentContract, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.EmploymentContract{}).
		Where("organization_id = ? AND employee_id = ? AND deleted_at IS NULL", orgID, employeeID)
	if q.ContractType != "" {
		tx = tx.Where("LOWER(contract_type) = LOWER(?)", q.ContractType)
	}
	if q.Status != "" {
		tx = tx.Where("LOWER(contract_status) = LOWER(?)", q.Status)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(contract_type) LIKE ? OR LOWER(COALESCE(notes, '')) LIKE ?)", like, like)
	}

	cols := map[string]string{
		"contracttype":   "contract_type",
		"contract_type":  "contract_type",
		"startdate":      "start_date",
		"start_date":     "start_date",
		"enddate":        "end_date",
		"end_date":       "end_date",
		"status":         "contract_status",
		"contractstatus": "contract_status",
		"createdat":      "created_at",
		"created_at":     "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(q.Page, q.PageSize)

	var items []models.EmploymentContract
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "start_date DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) FindContractByID(ctx context.Context, orgID, employeeID, contractID string) (*models.EmploymentContract, error) {
	var item models.EmploymentContract
	err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND employee_id = ? AND deleted_at IS NULL", contractID, orgID, employeeID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) CreateContract(ctx context.Context, m *models.EmploymentContract) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *repo) UpdateContract(ctx context.Context, m *models.EmploymentContract) error {
	return r.db.WithContext(ctx).Save(m).Error
}

func (r *repo) SoftDeleteContract(ctx context.Context, orgID, employeeID, contractID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.EmploymentContract{}).
		Where("id = ? AND organization_id = ? AND employee_id = ? AND deleted_at IS NULL", contractID, orgID, employeeID).
		Updates(map[string]any{"deleted_at": now, "updated_at": now}).Error
}

func (r *repo) ListDocuments(ctx context.Context, orgID, employeeID string, q request.ListDocumentsQuery) ([]models.EmployeeDocument, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.EmployeeDocument{}).
		Where("organization_id = ? AND employee_id = ? AND deleted_at IS NULL", orgID, employeeID)
	if q.DocumentType != "" {
		tx = tx.Where("LOWER(document_type) = LOWER(?)", q.DocumentType)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(document_name) LIKE ? OR LOWER(document_type) LIKE ?)", like, like)
	}

	cols := map[string]string{
		"documenttype":  "document_type",
		"document_type": "document_type",
		"documentname":  "document_name",
		"document_name": "document_name",
		"name":          "document_name",
		"expirydate":    "expiry_date",
		"expiry_date":   "expiry_date",
		"createdat":     "created_at",
		"created_at":    "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(q.Page, q.PageSize)

	var items []models.EmployeeDocument
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) FindDocumentByID(ctx context.Context, orgID, employeeID, documentID string) (*models.EmployeeDocument, error) {
	var item models.EmployeeDocument
	err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND employee_id = ? AND deleted_at IS NULL", documentID, orgID, employeeID).
		Take(&item).Error
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *repo) CreateDocument(ctx context.Context, m *models.EmployeeDocument) error {
	return r.db.WithContext(ctx).Create(m).Error
}

func (r *repo) SoftDeleteDocument(ctx context.Context, orgID, employeeID, documentID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&models.EmployeeDocument{}).
		Where("id = ? AND organization_id = ? AND employee_id = ? AND deleted_at IS NULL", documentID, orgID, employeeID).
		Updates(map[string]any{"deleted_at": now, "updated_at": now}).Error
}

func (r *repo) ListServiceYears(ctx context.Context, orgID, employeeID string, q request.ListServiceYearsQuery) ([]models.EmployeeServiceYear, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.EmployeeServiceYear{}).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID)
	if q.From != "" {
		tx = tx.Where("calculation_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("calculation_date <= ?", q.To)
	}

	cols := map[string]string{
		"calculationdate":  "calculation_date",
		"calculation_date": "calculation_date",
		"serviceyears":     "service_years",
		"service_years":    "service_years",
		"createdat":        "created_at",
		"created_at":       "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(q.Page, q.PageSize)

	var items []models.EmployeeServiceYear
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "calculation_date DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) UpsertServiceYear(ctx context.Context, m *models.EmployeeServiceYear) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "employee_id"}, {Name: "calculation_date"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"service_years", "updated_at",
		}),
	}).Create(m).Error
}

func (r *repo) ListExitRecords(ctx context.Context, orgID, employeeID string, q request.ListExitRecordsQuery) ([]models.EmployeeExitRecord, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.EmployeeExitRecord{}).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID)
	if q.ExitType != "" {
		tx = tx.Where("LOWER(exit_type) = LOWER(?)", q.ExitType)
	}
	if q.DecisionStatus != "" {
		tx = tx.Where("LOWER(decision_status) = LOWER(?)", q.DecisionStatus)
	}
	if q.From != "" {
		tx = tx.Where("effective_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("effective_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(exit_type) LIKE ? OR LOWER(COALESCE(reason, '')) LIKE ?)", like, like)
	}

	cols := map[string]string{
		"exittype":        "exit_type",
		"exit_type":       "exit_type",
		"effectivedate":   "effective_date",
		"effective_date":  "effective_date",
		"decisionstatus":  "decision_status",
		"decision_status": "decision_status",
		"status":          "decision_status",
		"recordedat":      "recorded_at",
		"recorded_at":     "recorded_at",
		"createdat":       "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(q.Page, q.PageSize)

	var items []models.EmployeeExitRecord
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "effective_date DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) ListHistories(ctx context.Context, orgID, employeeID string, q request.ListHistoriesQuery) ([]models.EmployeeHistory, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.EmployeeHistory{}).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID)
	if q.SnapshotReason != "" {
		tx = tx.Where("LOWER(snapshot_reason) = LOWER(?)", q.SnapshotReason)
	}
	if q.From != "" {
		tx = tx.Where("snapshot_at >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("snapshot_at <= ?", q.To)
	}

	cols := map[string]string{
		"snapshotreason":  "snapshot_reason",
		"snapshot_reason": "snapshot_reason",
		"snapshotat":      "snapshot_at",
		"snapshot_at":     "snapshot_at",
		"exitrecordid":    "exit_record_id",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: cols})

	var total int64
	if err := tx.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(q.Page, q.PageSize)

	var items []models.EmployeeHistory
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      cols,
		Default:      "snapshot_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	return page, pageSize
}

func (r *repo) FindExitRecord(ctx context.Context, orgID, employeeID, exitID string) (*models.EmployeeExitRecord, error) {
	var rec models.EmployeeExitRecord
	err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND employee_id = ?", exitID, orgID, employeeID).
		Take(&rec).Error
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// DecideExitRequest returns workflowcheck.ErrStateChanged when the record is no longer REQUESTED.
func (r *repo) DecideExitRequest(ctx context.Context, orgID, exitID, decision string, decidedAt time.Time) error {
	return workflowcheck.RequireUpdated(r.db.WithContext(ctx).
		Table("employee_exit_records").
		Where("id = ? AND organization_id = ? AND decision_status = 'REQUESTED'", exitID, orgID).
		Updates(map[string]any{
			"decision_status": decision,
			"updated_at":      decidedAt,
		}))
}

func (r *repo) RecordExitWithSnapshot(
	ctx context.Context,
	exit *models.EmployeeExitRecord,
	hist *models.EmployeeHistory,
	newEmploymentStatus string,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := tx.Create(exit).Error; err != nil {
			return err
		}

		hist.ExitRecordID = &exit.ID
		if err := tx.Create(hist).Error; err != nil {
			return err
		}

		if err := tx.Table("employee_identities").
			Where("id = ? AND organization_id = ?", exit.EmployeeID, exit.OrganizationID).
			Updates(map[string]any{
				"employment_status": newEmploymentStatus,
				"updated_at":        now,
			}).Error; err != nil {
			return err
		}

		var accountIDs []string
		if err := tx.Table("organization_accounts").
			Where("employee_id = ? AND organization_id = ?", exit.EmployeeID, exit.OrganizationID).
			Pluck("id", &accountIDs).Error; err != nil {
			return err
		}

		if len(accountIDs) > 0 {
			if err := tx.Table("organization_accounts").
				Where("id IN ?", accountIDs).
				Updates(map[string]any{
					"status":                "INACTIVE",
					"is_current":            false,
					"mobile_access_enabled": false,
					"updated_at":            now,
				}).Error; err != nil {
				return err
			}

			if err := tx.Table("workspace_sessions").
				Where("account_id IN ? AND revoked_at IS NULL", accountIDs).
				Update("revoked_at", now).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
