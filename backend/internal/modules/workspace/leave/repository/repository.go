package repository

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hrgo/backend/internal/modules/workspace/leave/models"
	"hrgo/backend/internal/modules/workspace/leave/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/leavedefaults"
	"hrgo/backend/internal/shared/sorting"
	"hrgo/backend/internal/shared/workflowcheck"
)

type Repository interface {
	ValidateEmployee(ctx context.Context, orgID, employeeID string) (bool, error)
	ValidateWorkflow(ctx context.Context, orgID, workflowID string) (bool, error)
	WorkflowStepCount(ctx context.Context, orgID, workflowID string) (int, error)
	CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error)

	ListLeaveTypes(ctx context.Context, orgID string, q request.ListLeaveTypesQuery, activeOnly bool) ([]models.LeaveType, int64, error)
	FindLeaveTypeByID(ctx context.Context, orgID, id string) (*models.LeaveType, error)
	FindLeaveRuleByType(ctx context.Context, leaveTypeID string) (*models.LeaveRule, error)
	ListLeaveRules(ctx context.Context, orgID string, q request.ListLeaveRulesQuery) ([]models.LeaveRule, int64, error)
	CreateLeaveTypeWithRule(ctx context.Context, lt *models.LeaveType, rule *models.LeaveRule) error
	SeedDefaultLeaveTypes(ctx context.Context, orgID string) (int, error)
	UpdateLeaveType(ctx context.Context, lt *models.LeaveType) error
	SoftDeleteLeaveType(ctx context.Context, orgID, id string) error
	UpsertLeaveRule(ctx context.Context, rule *models.LeaveRule) error

	EnsureEmployeeBalancesForYear(ctx context.Context, orgID, employeeID string, year int) error
	AllocateBalancesForYear(ctx context.Context, orgID string, year int, employeeID, leaveTypeID *string, allocatedDaysOverride *float64) (int, int, error)
	ListBalances(ctx context.Context, orgID string, q request.ListLeaveBalancesQuery) ([]models.LeaveBalance, int64, error)
	FindBalance(ctx context.Context, orgID, employeeID, leaveTypeID string, year int) (*models.LeaveBalance, error)
	ApplyBalanceAdjustment(ctx context.Context, orgID, employeeID, leaveTypeID string, year int, days float64, reason string, actorID *string) (*models.LeaveBalance, error)
	ListAdjustments(ctx context.Context, orgID string, q request.ListLeaveAdjustmentsQuery) ([]models.LeaveAdjustment, int64, error)

	ListRequests(ctx context.Context, orgID string, q request.ListLeaveRequestsQuery) ([]models.LeaveRequest, int64, error)
	FindRequestByID(ctx context.Context, orgID, id string) (*models.LeaveRequest, error)
	ListRequestApprovals(ctx context.Context, orgID, requestID string) ([]models.LeaveApproval, error)
	CreateRequestWithReserve(ctx context.Context, req *models.LeaveRequest, reserveBalanceID *string) error
	CreateManualApprovedRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, approval *models.LeaveApproval, balanceYear int, requiresBalance bool) error
	UpdateRejectedRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, reserveBalanceID *string) error
	ReviewRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, approval *models.LeaveApproval, balanceYear int, requiresBalance bool) error
	CancelRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, balanceYear int, requiresBalance bool) error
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

func (r *repo) ValidateWorkflow(ctx context.Context, orgID, workflowID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("approval_workflows").
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", workflowID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repo) WorkflowStepCount(ctx context.Context, orgID, workflowID string) (int, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("approval_workflow_steps s").
		Joins("JOIN approval_workflows w ON w.id = s.workflow_id").
		Where("s.workflow_id = ? AND w.organization_id = ? AND w.deleted_at IS NULL AND w.is_active = TRUE", workflowID, orgID).
		Count(&count).Error
	return int(count), err
}

func (r *repo) CanActorApproveStep(ctx context.Context, orgID, workflowID, actorAccountID string, stepOrder int) (bool, string, error) {
	return workflowcheck.CheckStepApprover(ctx, r.db, orgID, workflowID, actorAccountID, stepOrder)
}

func (r *repo) ListLeaveTypes(ctx context.Context, orgID string, q request.ListLeaveTypesQuery, activeOnly bool) ([]models.LeaveType, int64, error) {
	tx := r.db.WithContext(ctx).Model(&models.LeaveType{}).Where("organization_id = ? AND deleted_at IS NULL", orgID)
	if activeOnly {
		tx = tx.Where("status = 'ACTIVE'")
	} else if status := strings.TrimSpace(q.Status); status != "" {
		tx = tx.Where("LOWER(status) = LOWER(?)", status)
	}
	if q.IsPaid != nil {
		tx = tx.Where("is_paid = ?", *q.IsPaid)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(code) LIKE ? OR LOWER(name) LIKE ?)", like, like)
	}

	typeCols := map[string]string{
		"code":            "code",
		"name":            "name",
		"ispaid":          "is_paid",
		"is_paid":         "is_paid",
		"requiresbalance": "requires_balance",
		"annualallowance": "annual_allowance",
		"status":          "status",
		"createdat":       "created_at",
		"created_at":      "created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: typeCols})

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

	var items []models.LeaveType
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      typeCols,
		Default:      "name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *repo) FindLeaveTypeByID(ctx context.Context, orgID, id string) (*models.LeaveType, error) {
	var lt models.LeaveType
	err := r.db.WithContext(ctx).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Take(&lt).Error
	if err != nil {
		return nil, err
	}
	return &lt, nil
}

func (r *repo) FindLeaveRuleByType(ctx context.Context, leaveTypeID string) (*models.LeaveRule, error) {
	var rule models.LeaveRule
	err := r.db.WithContext(ctx).
		Table("leave_rules lr").
		Select("lr.*, lt.code AS leave_type_code, lt.name AS leave_type_name").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Where("lr.leave_type_id = ?", leaveTypeID).
		Take(&rule).Error
	if err != nil {
		return nil, err
	}
	return &rule, nil
}

func (r *repo) ListLeaveRules(ctx context.Context, orgID string, q request.ListLeaveRulesQuery) ([]models.LeaveRule, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("leave_rules lr").
		Select("lr.*, lt.code AS leave_type_code, lt.name AS leave_type_name").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Where("lr.organization_id = ? AND lt.deleted_at IS NULL", orgID)

	if q.LeaveTypeID != "" {
		tx = tx.Where("lr.leave_type_id = ?", q.LeaveTypeID)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where("(LOWER(COALESCE(lr.rule_name, '')) LIKE ? OR LOWER(lt.name) LIKE ? OR LOWER(lt.code) LIKE ?)", like, like, like)
	}

	ruleCols := map[string]string{
		"leavetypeid":    "lr.leave_type_id",
		"leave_type_id":  "lr.leave_type_id",
		"leavetypecode":  "lt.code",
		"leavetypename":  "lt.name",
		"rulename":       "lr.rule_name",
		"accrualtype":    "lr.accrual_type",
		"minnoticedays":  "lr.min_notice_days",
		"carryoverlimit": "lr.carry_over_limit",
		"createdat":      "lr.created_at",
		"updatedat":      "lr.updated_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: ruleCols})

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

	var items []models.LeaveRule
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      ruleCols,
		Default:      "lt.name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) CreateLeaveTypeWithRule(ctx context.Context, lt *models.LeaveType, rule *models.LeaveRule) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(lt).Error; err != nil {
			return err
		}
		rule.OrganizationID = lt.OrganizationID
		rule.LeaveTypeID = lt.ID
		if len(rule.RuleConfig) == 0 {
			rule.RuleConfig = json.RawMessage(`{}`)
		}
		return tx.Create(rule).Error
	})
}

func (r *repo) UpdateLeaveType(ctx context.Context, lt *models.LeaveType) error {
	return r.db.WithContext(ctx).Save(lt).Error
}

func (r *repo) SeedDefaultLeaveTypes(ctx context.Context, orgID string) (int, error) {
	var created int
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		n, seedErr := leavedefaults.SeedStarterLeaveTypesTx(tx, orgID)
		if seedErr != nil {
			return seedErr
		}
		created = n
		return nil
	})
	return created, err
}

func (r *repo) SoftDeleteLeaveType(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).
		Model(&models.LeaveType{}).
		Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
		Updates(map[string]any{"deleted_at": now, "status": "INACTIVE", "updated_at": now})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *repo) UpsertLeaveRule(ctx context.Context, rule *models.LeaveRule) error {
	if len(rule.RuleConfig) == 0 {
		rule.RuleConfig = json.RawMessage(`{}`)
	}
	if rule.ID == "" {
		return r.db.WithContext(ctx).Create(rule).Error
	}
	return r.db.WithContext(ctx).Save(rule).Error
}

func (r *repo) EnsureEmployeeBalancesForYear(ctx context.Context, orgID, employeeID string, year int) error {
	var types []models.LeaveType
	if err := r.db.WithContext(ctx).
		Where("organization_id = ? AND deleted_at IS NULL AND status = 'ACTIVE'", orgID).
		Find(&types).Error; err != nil {
		return err
	}
	if len(types) == 0 {
		return nil
	}
	now := time.Now().UTC()
	for _, t := range types {
		b := models.LeaveBalance{
			OrganizationID: orgID,
			EmployeeID:     employeeID,
			LeaveTypeID:    t.ID,
			BalanceYear:    year,
			AllocatedDays:  t.AnnualAllowance,
			UsedDays:       0,
			PendingDays:    0,
			RemainingDays:  t.AnnualAllowance,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := r.db.WithContext(ctx).Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "employee_id"}, {Name: "leave_type_id"}, {Name: "balance_year"}},
			DoNothing: true,
		}).Create(&b).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *repo) AllocateBalancesForYear(ctx context.Context, orgID string, year int, employeeID, leaveTypeID *string, allocatedDaysOverride *float64) (int, int, error) {
	var employeeIDs []string
	if employeeID != nil && strings.TrimSpace(*employeeID) != "" {
		employeeIDs = []string{strings.TrimSpace(*employeeID)}
	} else {
		if err := r.db.WithContext(ctx).
			Table("employee_identities").
			Where("organization_id = ? AND deleted_at IS NULL AND UPPER(employment_status) = 'ACTIVE'", orgID).
			Pluck("id", &employeeIDs).Error; err != nil {
			return 0, 0, err
		}
	}

	var types []models.LeaveType
	typeTx := r.db.WithContext(ctx).Where("organization_id = ? AND deleted_at IS NULL AND status = 'ACTIVE'", orgID)
	if leaveTypeID != nil && strings.TrimSpace(*leaveTypeID) != "" {
		typeTx = typeTx.Where("id = ?", strings.TrimSpace(*leaveTypeID))
	}
	if err := typeTx.Find(&types).Error; err != nil {
		return 0, 0, err
	}

	if len(employeeIDs) == 0 || len(types) == 0 {
		return len(employeeIDs), 0, nil
	}

	affected := 0
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, empID := range employeeIDs {
			for _, t := range types {
				alloc := t.AnnualAllowance
				if allocatedDaysOverride != nil {
					alloc = *allocatedDaysOverride
				}
				var existing models.LeaveBalance
				findErr := tx.Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, empID, t.ID, year).
					Take(&existing).Error
				if findErr == gorm.ErrRecordNotFound {
					b := models.LeaveBalance{
						OrganizationID: orgID,
						EmployeeID:     empID,
						LeaveTypeID:    t.ID,
						BalanceYear:    year,
						AllocatedDays:  alloc,
						UsedDays:       0,
						PendingDays:    0,
						RemainingDays:  alloc,
						CreatedAt:      now,
						UpdatedAt:      now,
					}
					if err := tx.Create(&b).Error; err != nil {
						return err
					}
					affected++
				} else if findErr != nil {
					return findErr
				} else if allocatedDaysOverride != nil {
					existing.AllocatedDays = alloc
					existing.RemainingDays = existing.AllocatedDays - existing.UsedDays - existing.PendingDays
					existing.UpdatedAt = now
					if err := tx.Save(&existing).Error; err != nil {
						return err
					}
					affected++
				}
			}
		}
		return nil
	})
	return len(employeeIDs), affected, err
}

func (r *repo) ListBalances(ctx context.Context, orgID string, q request.ListLeaveBalancesQuery) ([]models.LeaveBalance, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("leave_balances lb").
		Select(`lb.*,
			lt.name AS leave_type_name,
			lt.code AS leave_type_code,
			lt.requires_balance,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name`).
		Joins("JOIN leave_types lt ON lt.id = lb.leave_type_id").
		Joins("JOIN employee_identities e ON e.id = lb.employee_id").
		Where("lb.organization_id = ? AND lt.deleted_at IS NULL", orgID)

	if q.EmployeeID != "" {
		tx = tx.Where("lb.employee_id = ?", q.EmployeeID)
	}
	if q.LeaveTypeID != "" {
		tx = tx.Where("lb.leave_type_id = ?", q.LeaveTypeID)
	}
	if q.Year > 0 {
		tx = tx.Where("lb.balance_year = ?", q.Year)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(lt.name) LIKE ? OR LOWER(lt.code) LIKE ?)",
			like, like, like, like,
		)
	}

	balanceCols := map[string]string{
		"employeeid":    "lb.employee_id",
		"employee_id":   "lb.employee_id",
		"employeecode":  "e.employee_code",
		"employeename":  "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"leavetypeid":   "lb.leave_type_id",
		"leave_type_id": "lb.leave_type_id",
		"leavetypecode": "lt.code",
		"leavetypename": "lt.name",
		"year":          "lb.balance_year",
		"balanceyear":   "lb.balance_year",
		"balance_year":  "lb.balance_year",
		"allocateddays": "lb.allocated_days",
		"useddays":      "lb.used_days",
		"pendingdays":   "lb.pending_days",
		"remainingdays": "lb.remaining_days",
		"createdat":     "lb.created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: balanceCols})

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

	var items []models.LeaveBalance
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      balanceCols,
		Default:      "lt.name ASC",
		DefaultOrder: "ASC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindBalance(ctx context.Context, orgID, employeeID, leaveTypeID string, year int) (*models.LeaveBalance, error) {
	var lb models.LeaveBalance
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, employeeID, leaveTypeID, year).
		Take(&lb).Error
	if err != nil {
		return nil, err
	}
	return &lb, nil
}

func (r *repo) ApplyBalanceAdjustment(ctx context.Context, orgID, employeeID, leaveTypeID string, year int, days float64, reason string, actorID *string) (*models.LeaveBalance, error) {
	if err := r.EnsureEmployeeBalancesForYear(ctx, orgID, employeeID, year); err != nil {
		return nil, err
	}
	var updated models.LeaveBalance
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, employeeID, leaveTypeID, year).
			Take(&updated).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		updated.AllocatedDays += days
		updated.RemainingDays = updated.AllocatedDays - updated.UsedDays - updated.PendingDays
		updated.UpdatedAt = now
		if err := tx.Save(&updated).Error; err != nil {
			return err
		}
		adj := models.LeaveAdjustment{
			OrganizationID:      orgID,
			LeaveBalanceID:      updated.ID,
			EmployeeID:          employeeID,
			LeaveTypeID:         leaveTypeID,
			AdjustmentDays:      days,
			Reason:              reason,
			AdjustedByAccountID: actorID,
			CreatedAt:           now,
		}
		return tx.Create(&adj).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (r *repo) ListAdjustments(ctx context.Context, orgID string, q request.ListLeaveAdjustmentsQuery) ([]models.LeaveAdjustment, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("leave_adjustments la").
		Select(`la.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			lt.code AS leave_type_code,
			lt.name AS leave_type_name,
			COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), oa.identifier, '') AS adjusted_by_name`).
		Joins("JOIN employee_identities e ON e.id = la.employee_id").
		Joins("JOIN leave_types lt ON lt.id = la.leave_type_id").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = la.adjusted_by_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("la.organization_id = ?", orgID)

	if q.EmployeeID != "" {
		tx = tx.Where("la.employee_id = ?", q.EmployeeID)
	}
	if q.LeaveTypeID != "" {
		tx = tx.Where("la.leave_type_id = ?", q.LeaveTypeID)
	}
	if q.From != "" {
		tx = tx.Where("la.created_at >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("la.created_at <= ?", q.To+" 23:59:59")
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(lt.name) LIKE ? OR LOWER(la.reason) LIKE ?)",
			like, like, like, like,
		)
	}

	adjCols := map[string]string{
		"employeeid":     "la.employee_id",
		"employeecode":   "e.employee_code",
		"leavetypeid":    "la.leave_type_id",
		"leavetypename":  "lt.name",
		"adjustmentdays": "la.adjustment_days",
		"createdat":      "la.created_at",
		"created_at":     "la.created_at",
	}
	tx = filtering.Apply(tx, q.Filter, filtering.Options{Allowed: adjCols})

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

	var items []models.LeaveAdjustment
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      adjCols,
		Default:      "la.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) ListRequests(ctx context.Context, orgID string, q request.ListLeaveRequestsQuery) ([]models.LeaveRequest, int64, error) {
	tx := r.db.WithContext(ctx).
		Table("leave_requests lr").
		Select(`lr.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			lt.name AS leave_type_name,
			lt.code AS leave_type_code,
			la.remarks AS decision_notes`).
		Joins("JOIN employee_identities e ON e.id = lr.employee_id").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Joins("LEFT JOIN LATERAL (SELECT remarks FROM leave_approvals WHERE leave_request_id = lr.id ORDER BY decided_at DESC LIMIT 1) la ON TRUE").
		Where("lr.organization_id = ?", orgID)

	if q.Status != "" {
		tx = tx.Where("LOWER(lr.request_status) = LOWER(?)", q.Status)
	}
	if q.EmployeeID != "" {
		tx = tx.Where("lr.employee_id = ?", q.EmployeeID)
	}
	if q.LeaveTypeID != "" {
		tx = tx.Where("lr.leave_type_id = ?", q.LeaveTypeID)
	}
	if q.Source != "" {
		tx = tx.Where("LOWER(lr.source) = LOWER(?)", q.Source)
	}
	if q.From != "" {
		tx = tx.Where("lr.end_date >= ?", q.From)
	}
	if q.To != "" {
		tx = tx.Where("lr.start_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		tx = tx.Where(
			"(LOWER(e.employee_code) LIKE ? OR LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))) LIKE ? OR LOWER(lt.name) LIKE ? OR LOWER(lr.reason) LIKE ?)",
			like, like, like, like,
		)
	}

	reqCols := map[string]string{
		"employeeid":    "lr.employee_id",
		"employee_id":   "lr.employee_id",
		"employeecode":  "e.employee_code",
		"employeename":  "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"leavetypeid":   "lr.leave_type_id",
		"leave_type_id": "lr.leave_type_id",
		"leavetypecode": "lt.code",
		"leavetypename": "lt.name",
		"startdate":     "lr.start_date",
		"start_date":    "lr.start_date",
		"enddate":       "lr.end_date",
		"end_date":      "lr.end_date",
		"requesteddays": "lr.requested_days",
		"status":        "lr.request_status",
		"requeststatus": "lr.request_status",
		"source":        "lr.source",
		"createdat":     "lr.created_at",
		"created_at":    "lr.created_at",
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

	var items []models.LeaveRequest
	err := sorting.Apply(tx, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      reqCols,
		Default:      "lr.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func (r *repo) FindRequestByID(ctx context.Context, orgID, id string) (*models.LeaveRequest, error) {
	var lr models.LeaveRequest
	err := r.db.WithContext(ctx).
		Table("leave_requests lr").
		Select(`lr.*,
			e.employee_code,
			TRIM(e.first_name || ' ' || e.last_name) AS employee_name,
			lt.name AS leave_type_name,
			lt.code AS leave_type_code,
			la.remarks AS decision_notes`).
		Joins("JOIN employee_identities e ON e.id = lr.employee_id").
		Joins("JOIN leave_types lt ON lt.id = lr.leave_type_id").
		Joins("LEFT JOIN LATERAL (SELECT remarks FROM leave_approvals WHERE leave_request_id = lr.id ORDER BY decided_at DESC LIMIT 1) la ON TRUE").
		Where("lr.id = ? AND lr.organization_id = ?", id, orgID).
		Take(&lr).Error
	if err != nil {
		return nil, err
	}
	return &lr, nil
}

func (r *repo) ListRequestApprovals(ctx context.Context, orgID, requestID string) ([]models.LeaveApproval, error) {
	var items []models.LeaveApproval
	err := r.db.WithContext(ctx).
		Table("leave_approvals la").
		Select("la.*, COALESCE(NULLIF(TRIM(u.first_name || ' ' || u.last_name), ''), oa.identifier, '') AS approver_name").
		Joins("LEFT JOIN organization_accounts oa ON oa.id = la.approver_account_id").
		Joins("LEFT JOIN employee_identities u ON u.id = oa.employee_id").
		Where("la.organization_id = ? AND la.leave_request_id = ?", orgID, requestID).
		Order("la.decided_at ASC").
		Scan(&items).Error
	return items, err
}

func (r *repo) CreateRequestWithReserve(ctx context.Context, req *models.LeaveRequest, reserveBalanceID *string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if reserveBalanceID != nil {
			var bal models.LeaveBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ?", *reserveBalanceID).
				Take(&bal).Error; err != nil {
				return err
			}
			bal.PendingDays += req.RequestedDays
			bal.RemainingDays = bal.AllocatedDays - bal.UsedDays - bal.PendingDays
			bal.UpdatedAt = time.Now().UTC()
			if err := tx.Save(&bal).Error; err != nil {
				return err
			}
		}
		return tx.Create(req).Error
	})
}

func (r *repo) CreateManualApprovedRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, approval *models.LeaveApproval, balanceYear int, requiresBalance bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := tx.Create(lr).Error; err != nil {
			return err
		}
		approval.LeaveRequestID = lr.ID
		if err := tx.Create(approval).Error; err != nil {
			return err
		}
		if requiresBalance {
			var bal models.LeaveBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, lr.EmployeeID, lr.LeaveTypeID, balanceYear).
				Take(&bal).Error; err == nil {
				bal.UsedDays += lr.RequestedDays
				bal.RemainingDays = bal.AllocatedDays - bal.UsedDays - bal.PendingDays
				bal.UpdatedAt = now
				if err := tx.Save(&bal).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repo) UpdateRejectedRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, reserveBalanceID *string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := workflowcheck.RequireUpdated(tx.Table("leave_requests").
			Where("id = ? AND organization_id = ? AND request_status = 'REJECTED'", lr.ID, orgID).
			Updates(map[string]any{
				"leave_type_id":      lr.LeaveTypeID,
				"start_date":         lr.StartDate,
				"end_date":           lr.EndDate,
				"is_half_day":        lr.IsHalfDay,
				"requested_days":     lr.RequestedDays,
				"reason":             lr.Reason,
				"request_status":     lr.RequestStatus,
				"revision_count":     lr.RevisionCount,
				"current_step_order": lr.CurrentStepOrder,
				"updated_at":         now,
			})); err != nil {
			return err
		}
		if reserveBalanceID != nil {
			var bal models.LeaveBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("id = ?", *reserveBalanceID).
				Take(&bal).Error; err != nil {
				return err
			}
			bal.PendingDays += lr.RequestedDays
			bal.RemainingDays = bal.AllocatedDays - bal.UsedDays - bal.PendingDays
			bal.UpdatedAt = now
			if err := tx.Save(&bal).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repo) ReviewRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, approval *models.LeaveApproval, balanceYear int, requiresBalance bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		// The status, step and revision must still be the ones the decision was made on.
		if err := workflowcheck.RequireUpdated(tx.Table("leave_requests").
			Where("id = ? AND organization_id = ? AND request_status = 'PENDING' AND GREATEST(current_step_order, 1) = ? AND revision_count = ?",
				lr.ID, orgID, approval.ApprovalLevel, lr.RevisionCount).
			Updates(map[string]any{
				"request_status":     lr.RequestStatus,
				"current_step_order": lr.CurrentStepOrder,
				"updated_at":         now,
			})); err != nil {
			return err
		}

		if err := tx.Create(approval).Error; err != nil {
			return err
		}

		if requiresBalance && (lr.RequestStatus == "APPROVED" || lr.RequestStatus == "REJECTED") {
			var bal models.LeaveBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, lr.EmployeeID, lr.LeaveTypeID, balanceYear).
				Take(&bal).Error; err == nil {
				bal.PendingDays -= lr.RequestedDays
				if bal.PendingDays < 0 {
					bal.PendingDays = 0
				}
				if lr.RequestStatus == "APPROVED" {
					bal.UsedDays += lr.RequestedDays
				}
				bal.RemainingDays = bal.AllocatedDays - bal.UsedDays - bal.PendingDays
				bal.UpdatedAt = now
				if err := tx.Save(&bal).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repo) CancelRequestTx(ctx context.Context, orgID string, lr *models.LeaveRequest, balanceYear int, requiresBalance bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := workflowcheck.RequireUpdated(tx.Table("leave_requests").
			Where("id = ? AND organization_id = ? AND request_status = 'PENDING' AND revision_count = ?", lr.ID, orgID, lr.RevisionCount).
			Updates(map[string]any{
				"request_status": "CANCELLED",
				"updated_at":     now,
			})); err != nil {
			return err
		}

		if requiresBalance {
			var bal models.LeaveBalance
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
				Where("organization_id = ? AND employee_id = ? AND leave_type_id = ? AND balance_year = ?", orgID, lr.EmployeeID, lr.LeaveTypeID, balanceYear).
				Take(&bal).Error; err == nil {
				bal.PendingDays -= lr.RequestedDays
				if bal.PendingDays < 0 {
					bal.PendingDays = 0
				}
				bal.RemainingDays = bal.AllocatedDays - bal.UsedDays - bal.PendingDays
				bal.UpdatedAt = now
				if err := tx.Save(&bal).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
