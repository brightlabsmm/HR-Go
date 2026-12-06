package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/employee/models"
	"hrgo/backend/internal/modules/workspace/employee/request"
	"hrgo/backend/internal/modules/workspace/employee/response"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type Repository interface {
	Create(ctx context.Context, emp *models.Employee, profile *models.EmployeeProfile, account *models.OrganizationAccount, roleID *string) error
	GetNextEmployeeCode(ctx context.Context, orgID string) (string, error)
	FindByID(ctx context.Context, orgID, id string) (*models.Employee, error)
	FindByCode(ctx context.Context, orgID, code string) (*models.Employee, error)
	FindByEmail(ctx context.Context, orgID, email string) (*models.Employee, error)
	List(ctx context.Context, orgID string, q request.ListEmployeesQuery) ([]models.Employee, int64, error)
	GetSummary(ctx context.Context, orgID, branchID string) (*response.EmployeeSummaryResponse, error)
	Update(ctx context.Context, emp *models.Employee, profile *models.EmployeeProfile, roleID *string, fallbackPassHash string) error
	SoftDelete(ctx context.Context, orgID, id string) error
	GetProfile(ctx context.Context, orgID, employeeID string) (*models.EmployeeProfile, error)
	AddPositionHistory(ctx context.Context, history *models.EmployeePositionHistory) error
	ListPositionHistory(ctx context.Context, orgID, employeeID string, q request.ListPositionHistoryQuery) ([]models.EmployeePositionHistory, int64, error)
	ValidateBranch(ctx context.Context, orgID, branchID string) (bool, error)
	ValidateDepartment(ctx context.Context, orgID, departmentID string) (bool, error)
	ValidatePosition(ctx context.Context, orgID, positionID string) (bool, error)
	ValidateRole(ctx context.Context, orgID, roleID string) (bool, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, emp *models.Employee, profile *models.EmployeeProfile, account *models.OrganizationAccount, roleID *string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(emp).Error; err != nil {
			return err
		}
		if profile != nil {
			profile.EmployeeID = emp.ID
			profile.OrganizationID = emp.OrganizationID
			if err := tx.Create(profile).Error; err != nil {
				return err
			}
		}
		if account != nil {
			account.EmployeeID = emp.ID
			account.OrganizationID = emp.OrganizationID
			if err := tx.Create(account).Error; err != nil {
				return err
			}

			assignedRoleID := ""
			if roleID != nil && *roleID != "" {
				assignedRoleID = *roleID
			} else {
				// Assign default EMPLOYEE role if present in org_roles
				var role struct{ ID string }
				if err := tx.Table("org_roles").
					Select("id").
					Where("code = 'EMPLOYEE' AND (organization_id IS NULL OR organization_id = ?)", emp.OrganizationID).
					First(&role).Error; err == nil && role.ID != "" {
					assignedRoleID = role.ID
				}
			}

			if assignedRoleID != "" {
				if err := tx.Exec("INSERT INTO org_user_roles (account_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING", account.ID, assignedRoleID).Error; err != nil {
					return err
				}
			}
		}
		if emp.PositionID != nil && *emp.PositionID != "" {
			history := models.EmployeePositionHistory{
				OrganizationID: emp.OrganizationID,
				EmployeeID:     emp.ID,
				NewPositionID:  *emp.PositionID,
				EffectiveDate:  time.Now().UTC(),
			}
			if emp.DateOfJoining != nil {
				history.EffectiveDate = *emp.DateOfJoining
			}
			if err := tx.Create(&history).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) GetNextEmployeeCode(ctx context.Context, orgID string) (string, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&models.Employee{}).
		Where("organization_id = ?", orgID).
		Count(&count).Error; err != nil {
		return "", err
	}

	seq := count + 1
	for i := 0; i < 100; i++ {
		candidate := fmt.Sprintf("EMP-%03d", seq)
		var existingCount int64
		if err := r.db.WithContext(ctx).Model(&models.Employee{}).
			Where("organization_id = ? AND LOWER(employee_code) = LOWER(?)", orgID, candidate).
			Count(&existingCount).Error; err != nil {
			return "", err
		}
		if existingCount == 0 {
			return candidate, nil
		}
		seq++
	}

	return fmt.Sprintf("EMP-%d", time.Now().Unix()%100000), nil
}

func (r *repository) FindByID(ctx context.Context, orgID, id string) (*models.Employee, error) {
	var emp models.Employee
	err := r.db.WithContext(ctx).Table("employee_identities e").
		Select("e.*, b.name as branch_name, d.name as department_name, p.name as position_title, oa.id as account_id, oa.status as account_status, oa.last_login_at, r.role_id, r.role_name, r.role_code").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Joins("LEFT JOIN LATERAL (SELECT id, status, last_login_at FROM organization_accounts WHERE employee_id = e.id AND organization_id = e.organization_id ORDER BY (status = 'ACTIVE') DESC, created_at DESC LIMIT 1) oa ON true").
		Joins("LEFT JOIN LATERAL (SELECT our.role_id, r.name AS role_name, r.code AS role_code FROM org_user_roles our JOIN org_roles r ON r.id = our.role_id WHERE our.account_id = oa.id ORDER BY our.role_id ASC LIMIT 1) r ON true").
		Where("e.id = ? AND e.organization_id = ? AND e.deleted_at IS NULL", id, orgID).
		First(&emp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repository) FindByCode(ctx context.Context, orgID, code string) (*models.Employee, error) {
	var emp models.Employee
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND LOWER(employee_code) = LOWER(?) AND deleted_at IS NULL", orgID, strings.TrimSpace(code)).
		First(&emp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repository) FindByEmail(ctx context.Context, orgID, email string) (*models.Employee, error) {
	var emp models.Employee
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND LOWER(email) = LOWER(?) AND deleted_at IS NULL", orgID, strings.TrimSpace(email)).
		First(&emp).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &emp, nil
}

func (r *repository) List(ctx context.Context, orgID string, q request.ListEmployeesQuery) ([]models.Employee, int64, error) {
	query := r.db.WithContext(ctx).Table("employee_identities e").
		Select("e.*, b.name as branch_name, d.name as department_name, p.name as position_title, oa.id as account_id, oa.status as account_status, oa.last_login_at, r.role_id, r.role_name, r.role_code").
		Joins("LEFT JOIN branches b ON b.id = e.branch_id").
		Joins("LEFT JOIN departments d ON d.id = e.department_id").
		Joins("LEFT JOIN positions p ON p.id = e.position_id").
		Joins("LEFT JOIN LATERAL (SELECT id, status, last_login_at FROM organization_accounts WHERE employee_id = e.id AND organization_id = e.organization_id ORDER BY (status = 'ACTIVE') DESC, created_at DESC LIMIT 1) oa ON true").
		Joins("LEFT JOIN LATERAL (SELECT our.role_id, r.name AS role_name, r.code AS role_code FROM org_user_roles our JOIN org_roles r ON r.id = our.role_id WHERE our.account_id = oa.id ORDER BY our.role_id ASC LIMIT 1) r ON true").
		Where("e.organization_id = ? AND e.deleted_at IS NULL", orgID)

	if q.BranchID != "" {
		query = query.Where("e.branch_id = ?", q.BranchID)
	}
	if q.DepartmentID != "" {
		query = query.Where("e.department_id = ?", q.DepartmentID)
	}
	if q.PositionID != "" {
		query = query.Where("e.position_id = ?", q.PositionID)
	}
	if q.Status != "" {
		query = query.Where("LOWER(e.employment_status) = LOWER(?)", q.Status)
	}
	if q.Q != "" {
		search := "%" + strings.ToLower(strings.TrimSpace(q.Q)) + "%"
		query = query.Where("(LOWER(e.employee_code) LIKE ? OR LOWER(e.first_name) LIKE ? OR LOWER(e.last_name) LIKE ? OR LOWER(e.email) LIKE ?)", search, search, search, search)
	}

	employeeFilterCols := map[string]string{
		"name":              "TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, ''))",
		"code":              "e.employee_code",
		"employeecode":      "e.employee_code",
		"employee_code":     "e.employee_code",
		"email":             "e.email",
		"branchid":          "e.branch_id",
		"branch_id":         "e.branch_id",
		"departmentid":      "e.department_id",
		"department_id":     "e.department_id",
		"positionid":        "e.position_id",
		"position_id":       "e.position_id",
		"roleid":            "r.role_id",
		"role_id":           "r.role_id",
		"status":            "e.employment_status",
		"employmentstatus":  "e.employment_status",
		"employment_status": "e.employment_status",
		"dateofjoining":     "e.date_of_joining",
		"date_of_joining":   "e.date_of_joining",
		"createdat":         "e.created_at",
		"created_at":        "e.created_at",
	}
	query = filtering.Apply(query, q.Filter, filtering.Options{Allowed: employeeFilterCols})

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

	var items []models.Employee
	if err := sorting.Apply(query, q.SortBy, q.Orders(), sorting.Options{
		Allowed: map[string]string{
			"name":              "LOWER(TRIM(COALESCE(e.first_name, '') || ' ' || COALESCE(e.last_name, '')))",
			"code":              "e.employee_code",
			"employeecode":      "e.employee_code",
			"employee_code":     "e.employee_code",
			"branch":            "b.name",
			"branchname":        "b.name",
			"department":        "d.name",
			"departmentname":    "d.name",
			"position":          "p.name",
			"positiontitle":     "p.name",
			"role":              "r.role_name",
			"rolename":          "r.role_name",
			"status":            "e.employment_status",
			"employmentstatus":  "e.employment_status",
			"employment_status": "e.employment_status",
			"dateofjoining":     "e.date_of_joining",
			"date_of_joining":   "e.date_of_joining",
			"joined":            "e.date_of_joining",
			"createdat":         "e.created_at",
			"created_at":        "e.created_at",
		},
		Default:      "e.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&items).Error; err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (r *repository) Update(ctx context.Context, emp *models.Employee, profile *models.EmployeeProfile, roleID *string, fallbackPassHash string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(emp).Error; err != nil {
			return err
		}
		if profile != nil {
			profile.EmployeeID = emp.ID
			profile.OrganizationID = emp.OrganizationID
			var existing models.EmployeeProfile
			err := tx.Where("employee_id = ?", emp.ID).First(&existing).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					if err := tx.Create(profile).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			} else {
				profile.ID = existing.ID
				profile.CreatedAt = existing.CreatedAt
				if err := tx.Save(profile).Error; err != nil {
					return err
				}
			}
		}
		if roleID != nil && *roleID != "" {
			var account models.OrganizationAccount
			err := tx.Where("employee_id = ? AND organization_id = ?", emp.ID, emp.OrganizationID).
				Order("created_at DESC").
				First(&account).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					ident := strings.TrimSpace(emp.EmployeeCode)
					if ident == "" {
						ident = emp.ID
					}
					account = models.OrganizationAccount{
						OrganizationID:     emp.OrganizationID,
						EmployeeID:         emp.ID,
						Identifier:         ident,
						PasswordHash:       fallbackPassHash,
						Status:             "ACTIVE",
						MustChangePassword: true,
					}
					if err := tx.Create(&account).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			}
			var existingRoleID string
			_ = tx.Table("org_user_roles").
				Select("role_id").
				Where("account_id = ?", account.ID).
				Order("role_id ASC").
				Limit(1).
				Scan(&existingRoleID).Error
			if existingRoleID != *roleID {
				if existingRoleID != "" {
					if err := tx.Exec("DELETE FROM org_user_roles WHERE account_id = ? AND role_id = ?", account.ID, existingRoleID).Error; err != nil {
						return err
					}
				}
				if err := tx.Exec("INSERT INTO org_user_roles (account_id, role_id) VALUES (?, ?) ON CONFLICT DO NOTHING", account.ID, *roleID).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *repository) SoftDelete(ctx context.Context, orgID, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Employee{}).
			Where("id = ? AND organization_id = ? AND deleted_at IS NULL", id, orgID).
			Updates(map[string]any{
				"deleted_at":        now,
				"employment_status": "TERMINATED",
				"updated_at":        now,
			}).Error; err != nil {
			return err
		}

		var accountIDs []string
		if err := tx.Table("organization_accounts").
			Where("organization_id = ? AND employee_id = ?", orgID, id).
			Pluck("id", &accountIDs).Error; err != nil {
			return err
		}
		if len(accountIDs) > 0 {
			if err := tx.Model(&models.OrganizationAccount{}).
				Where("organization_id = ? AND id IN ?", orgID, accountIDs).
				Updates(map[string]any{
					"status":     "INACTIVE",
					"updated_at": now,
				}).Error; err != nil {
				return err
			}
			if err := tx.Exec(
				"UPDATE workspace_sessions SET revoked_at = ?, revoked_reason = ? WHERE organization_id = ? AND account_id IN ? AND revoked_at IS NULL",
				now, "Employee deleted or terminated", orgID, accountIDs,
			).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *repository) ValidateBranch(ctx context.Context, orgID, branchID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("branches").
		Where("id = ? AND organization_id = ? AND status = 'ACTIVE'", branchID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) ValidateDepartment(ctx context.Context, orgID, departmentID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("departments").
		Where("id = ? AND organization_id = ? AND status = 'ACTIVE'", departmentID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) ValidatePosition(ctx context.Context, orgID, positionID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("positions").
		Where("id = ? AND organization_id = ? AND status = 'ACTIVE'", positionID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) ValidateRole(ctx context.Context, orgID, roleID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("org_roles").
		Where("id = ? AND (organization_id = ? OR organization_id IS NULL)", roleID, orgID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) GetProfile(ctx context.Context, orgID, employeeID string) (*models.EmployeeProfile, error) {
	var profile models.EmployeeProfile
	err := r.db.WithContext(ctx).
		Where("organization_id = ? AND employee_id = ?", orgID, employeeID).
		First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func (r *repository) AddPositionHistory(ctx context.Context, history *models.EmployeePositionHistory) error {
	return r.db.WithContext(ctx).Create(history).Error
}

func (r *repository) ListPositionHistory(ctx context.Context, orgID, employeeID string, q request.ListPositionHistoryQuery) ([]models.EmployeePositionHistory, int64, error) {
	query := r.db.WithContext(ctx).Table("employee_position_histories h").
		Select("h.*, p_old.name as old_position_title, p_new.name as new_position_title").
		Joins("LEFT JOIN positions p_old ON p_old.id = h.old_position_id").
		Joins("LEFT JOIN positions p_new ON p_new.id = h.new_position_id").
		Where("h.organization_id = ? AND h.employee_id = ?", orgID, employeeID)

	if q.From != "" {
		query = query.Where("h.effective_date >= ?", q.From)
	}
	if q.To != "" {
		query = query.Where("h.effective_date <= ?", q.To)
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		like := "%" + strings.ToLower(term) + "%"
		query = query.Where("(LOWER(COALESCE(p_old.name, '')) LIKE ? OR LOWER(COALESCE(p_new.name, '')) LIKE ? OR LOWER(COALESCE(h.remarks, '')) LIKE ?)", like, like, like)
	}

	histCols := map[string]string{
		"oldpositionid":    "h.old_position_id",
		"old_position_id":  "h.old_position_id",
		"newpositionid":    "h.new_position_id",
		"new_position_id":  "h.new_position_id",
		"oldpositiontitle": "p_old.name",
		"newpositiontitle": "p_new.name",
		"effectivedate":    "h.effective_date",
		"effective_date":   "h.effective_date",
		"remarks":          "h.remarks",
		"createdat":        "h.created_at",
		"created_at":       "h.created_at",
	}
	query = filtering.Apply(query, q.Filter, filtering.Options{Allowed: histCols})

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

	var items []models.EmployeePositionHistory
	err := sorting.Apply(query, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      histCols,
		Default:      "h.effective_date DESC, h.created_at DESC",
		DefaultOrder: "DESC",
	}).Offset(offset).Limit(pageSize).Scan(&items).Error
	return items, total, err
}

func appendUnassignedBucket(items []response.WorkforceCountItem, total, active int64) []response.WorkforceCountItem {
	if total <= 0 {
		return items
	}
	return append(items, response.WorkforceCountItem{
		Label:       "Unassigned",
		Count:       total,
		ActiveCount: active,
	})
}

func (r *repository) GetSummary(ctx context.Context, orgID, branchID string) (*response.EmployeeSummaryResponse, error) {
	summary := &response.EmployeeSummaryResponse{
		ByBranch:       []response.WorkforceCountItem{},
		ByDepartment:   []response.WorkforceCountItem{},
		ByPosition:     []response.WorkforceCountItem{},
		ByShift:        []response.WorkforceCountItem{},
		ByStatus:       []response.WorkforceCountItem{},
		ByContractType: []response.WorkforceCountItem{},
	}
	if branchID != "" {
		summary.BranchID = &branchID
	}

	var empTotals struct {
		Total  int64
		Active int64
	}
	empTotalsTx := r.db.WithContext(ctx).Table("employee_identities").
		Select(`COUNT(*) AS total, COUNT(*) FILTER (WHERE UPPER(employment_status) = 'ACTIVE') AS active`).
		Where("organization_id = ? AND deleted_at IS NULL", orgID)
	if branchID != "" {
		empTotalsTx = empTotalsTx.Where("branch_id = ?", branchID)
	}
	if err := empTotalsTx.Scan(&empTotals).Error; err != nil {
		return nil, err
	}
	summary.TotalEmployees = empTotals.Total
	summary.ActiveEmployees = empTotals.Active
	summary.InactiveEmployees = empTotals.Total - empTotals.Active

	if err := r.db.WithContext(ctx).Table("branches").
		Where("organization_id = ? AND status = 'ACTIVE'", orgID).
		Count(&summary.BranchCount).Error; err != nil {
		return nil, err
	}

	deptCountTx := r.db.WithContext(ctx).Table("departments").
		Where("organization_id = ? AND status = 'ACTIVE'", orgID)
	if branchID != "" {
		deptCountTx = deptCountTx.Where("branch_id = ? OR branch_id IS NULL", branchID)
	}
	if err := deptCountTx.Count(&summary.DepartmentCount).Error; err != nil {
		return nil, err
	}

	posCountTx := r.db.WithContext(ctx).Table("positions p").
		Joins("LEFT JOIN departments d ON d.id = p.department_id").
		Where("p.organization_id = ? AND p.status = 'ACTIVE'", orgID)
	if branchID != "" {
		posCountTx = posCountTx.Where("d.branch_id = ? OR d.branch_id IS NULL", branchID)
	}
	if err := posCountTx.Count(&summary.PositionCount).Error; err != nil {
		return nil, err
	}

	shiftCountTx := r.db.WithContext(ctx).Table("shifts").
		Where("organization_id = ? AND status = 'ACTIVE' AND deleted_at IS NULL", orgID)
	if branchID != "" {
		shiftCountTx = shiftCountTx.Where("branch_id = ? OR branch_id IS NULL", branchID)
	}
	if err := shiftCountTx.Count(&summary.ShiftCount).Error; err != nil {
		return nil, err
	}

	// By Branch (always shows all active branches for comparison)
	if err := r.db.WithContext(ctx).Table("branches b").
		Select(`b.id AS id, b.code AS code, b.name AS label,
			COUNT(e.id) AS count,
			COUNT(e.id) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active_count`).
		Joins("LEFT JOIN employee_identities e ON e.branch_id = b.id AND e.organization_id = ? AND e.deleted_at IS NULL", orgID).
		Where("b.organization_id = ? AND b.status = 'ACTIVE'", orgID).
		Group("b.id, b.code, b.name").
		Order("count DESC, b.name ASC").
		Scan(&summary.ByBranch).Error; err != nil {
		return nil, err
	}
	if branchID == "" {
		var unBranch struct {
			Total  int64
			Active int64
		}
		if err := r.db.WithContext(ctx).Table("employee_identities").
			Select(`COUNT(*) AS total, COUNT(*) FILTER (WHERE UPPER(employment_status) = 'ACTIVE') AS active`).
			Where("organization_id = ? AND deleted_at IS NULL AND branch_id IS NULL", orgID).
			Scan(&unBranch).Error; err != nil {
			return nil, err
		}
		summary.ByBranch = appendUnassignedBucket(summary.ByBranch, unBranch.Total, unBranch.Active)
	}

	// By Department
	deptJoinCond := "e.department_id = d.id AND e.organization_id = ? AND e.deleted_at IS NULL"
	deptJoinArgs := []any{orgID}
	if branchID != "" {
		deptJoinCond += " AND e.branch_id = ?"
		deptJoinArgs = append(deptJoinArgs, branchID)
	}
	deptTx := r.db.WithContext(ctx).Table("departments d").
		Select(`d.id AS id, d.code AS code, d.name AS label,
			COUNT(e.id) AS count,
			COUNT(e.id) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active_count`).
		Joins("LEFT JOIN employee_identities e ON "+deptJoinCond, deptJoinArgs...).
		Where("d.organization_id = ? AND d.status = 'ACTIVE'", orgID)
	if branchID != "" {
		deptTx = deptTx.Where("d.branch_id = ? OR d.branch_id IS NULL", branchID)
	}
	if err := deptTx.Group("d.id, d.code, d.name").Order("count DESC, d.name ASC").Scan(&summary.ByDepartment).Error; err != nil {
		return nil, err
	}
	var unDept struct {
		Total  int64
		Active int64
	}
	unDeptTx := r.db.WithContext(ctx).Table("employee_identities").
		Select(`COUNT(*) AS total, COUNT(*) FILTER (WHERE UPPER(employment_status) = 'ACTIVE') AS active`).
		Where("organization_id = ? AND deleted_at IS NULL AND department_id IS NULL", orgID)
	if branchID != "" {
		unDeptTx = unDeptTx.Where("branch_id = ?", branchID)
	}
	if err := unDeptTx.Scan(&unDept).Error; err != nil {
		return nil, err
	}
	summary.ByDepartment = appendUnassignedBucket(summary.ByDepartment, unDept.Total, unDept.Active)

	// By Position
	posJoinCond := "e.position_id = p.id AND e.organization_id = ? AND e.deleted_at IS NULL"
	posJoinArgs := []any{orgID}
	if branchID != "" {
		posJoinCond += " AND e.branch_id = ?"
		posJoinArgs = append(posJoinArgs, branchID)
	}
	posTx := r.db.WithContext(ctx).Table("positions p").
		Select(`p.id AS id, p.code AS code, p.name AS label,
			COUNT(e.id) AS count,
			COUNT(e.id) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active_count`).
		Joins("LEFT JOIN departments d ON d.id = p.department_id").
		Joins("LEFT JOIN employee_identities e ON "+posJoinCond, posJoinArgs...).
		Where("p.organization_id = ? AND p.status = 'ACTIVE'", orgID)
	if branchID != "" {
		posTx = posTx.Where("d.branch_id = ? OR d.branch_id IS NULL", branchID)
	}
	if err := posTx.Group("p.id, p.code, p.name").Order("count DESC, p.name ASC").Scan(&summary.ByPosition).Error; err != nil {
		return nil, err
	}
	var unPos struct {
		Total  int64
		Active int64
	}
	unPosTx := r.db.WithContext(ctx).Table("employee_identities").
		Select(`COUNT(*) AS total, COUNT(*) FILTER (WHERE UPPER(employment_status) = 'ACTIVE') AS active`).
		Where("organization_id = ? AND deleted_at IS NULL AND position_id IS NULL", orgID)
	if branchID != "" {
		unPosTx = unPosTx.Where("branch_id = ?", branchID)
	}
	if err := unPosTx.Scan(&unPos).Error; err != nil {
		return nil, err
	}
	summary.ByPosition = appendUnassignedBucket(summary.ByPosition, unPos.Total, unPos.Active)

	// By Current Active Shift Assignment
	empBranchClause := ""
	shiftArgs := []any{orgID, orgID}
	if branchID != "" {
		empBranchClause = " AND e.branch_id = ?"
		shiftArgs = append(shiftArgs, branchID)
	}
	shiftArgs = append(shiftArgs, orgID)
	shiftSQL := `
		WITH current_assignments AS (
			SELECT DISTINCT ON (employee_id) employee_id, shift_id
			FROM employee_shift_assignments
			WHERE organization_id = ?
			  AND status = 'ACTIVE'
			  AND deleted_at IS NULL
			  AND effective_from <= CURRENT_DATE
			  AND (effective_to IS NULL OR effective_to >= CURRENT_DATE)
			ORDER BY employee_id, effective_from DESC, created_at DESC
		)
		SELECT s.id AS id, NULL::text AS code, s.shift_name AS label,
			COUNT(e.id) AS count,
			COUNT(e.id) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active_count
		FROM shifts s
		LEFT JOIN current_assignments ca ON ca.shift_id = s.id
		LEFT JOIN employee_identities e ON e.id = ca.employee_id AND e.organization_id = ? AND e.deleted_at IS NULL` + empBranchClause + `
		WHERE s.organization_id = ? AND s.status = 'ACTIVE' AND s.deleted_at IS NULL`
	if branchID != "" {
		shiftSQL += " AND (s.branch_id = ? OR s.branch_id IS NULL)"
		shiftArgs = append(shiftArgs, branchID)
	}
	shiftSQL += " GROUP BY s.id, s.shift_name ORDER BY count DESC, s.shift_name ASC"
	if err := r.db.WithContext(ctx).Raw(shiftSQL, shiftArgs...).Scan(&summary.ByShift).Error; err != nil {
		return nil, err
	}

	unShiftArgs := []any{orgID, orgID}
	unShiftSQL := `
		WITH current_assignments AS (
			SELECT DISTINCT ON (employee_id) employee_id, shift_id
			FROM employee_shift_assignments
			WHERE organization_id = ?
			  AND status = 'ACTIVE'
			  AND deleted_at IS NULL
			  AND effective_from <= CURRENT_DATE
			  AND (effective_to IS NULL OR effective_to >= CURRENT_DATE)
			ORDER BY employee_id, effective_from DESC, created_at DESC
		)
		SELECT COUNT(*) AS total,
			COUNT(*) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active
		FROM employee_identities e
		LEFT JOIN current_assignments ca ON ca.employee_id = e.id
		WHERE e.organization_id = ? AND e.deleted_at IS NULL AND ca.shift_id IS NULL`
	if branchID != "" {
		unShiftSQL += " AND e.branch_id = ?"
		unShiftArgs = append(unShiftArgs, branchID)
	}
	var unShift struct {
		Total  int64
		Active int64
	}
	if err := r.db.WithContext(ctx).Raw(unShiftSQL, unShiftArgs...).Scan(&unShift).Error; err != nil {
		return nil, err
	}
	summary.ByShift = appendUnassignedBucket(summary.ByShift, unShift.Total, unShift.Active)

	// By Employment Status
	statusTx := r.db.WithContext(ctx).Table("employee_identities").
		Select(`UPPER(employment_status) AS label, COUNT(*) AS count,
			COUNT(*) FILTER (WHERE UPPER(employment_status) = 'ACTIVE') AS active_count`).
		Where("organization_id = ? AND deleted_at IS NULL", orgID)
	if branchID != "" {
		statusTx = statusTx.Where("branch_id = ?", branchID)
	}
	if err := statusTx.Group("UPPER(employment_status)").Order("count DESC, label ASC").Scan(&summary.ByStatus).Error; err != nil {
		return nil, err
	}

	// By Active Contract Type
	contractArgs := []any{orgID, orgID}
	contractSQL := `
		WITH active_contracts AS (
			SELECT DISTINCT ON (employee_id) employee_id, contract_type
			FROM employment_contracts
			WHERE organization_id = ? AND contract_status = 'ACTIVE'
			ORDER BY employee_id, start_date DESC, created_at DESC
		)
		SELECT COALESCE(NULLIF(UPPER(c.contract_type), ''), 'NONE') AS label,
			COUNT(*) AS count,
			COUNT(*) FILTER (WHERE UPPER(e.employment_status) = 'ACTIVE') AS active_count
		FROM employee_identities e
		LEFT JOIN active_contracts c ON c.employee_id = e.id
		WHERE e.organization_id = ? AND e.deleted_at IS NULL`
	if branchID != "" {
		contractSQL += " AND e.branch_id = ?"
		contractArgs = append(contractArgs, branchID)
	}
	contractSQL += " GROUP BY label ORDER BY count DESC, label ASC"
	if err := r.db.WithContext(ctx).Raw(contractSQL, contractArgs...).Scan(&summary.ByContractType).Error; err != nil {
		return nil, err
	}

	return summary, nil
}
