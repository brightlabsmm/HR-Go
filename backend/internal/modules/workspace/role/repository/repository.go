package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/role/models"
	"hrgo/backend/internal/modules/workspace/role/request"
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

// ErrSharedRole means the role is a system role that every organization uses.
var ErrSharedRole = errors.New("role is shared by all organizations")

type Repository interface {
	ListRoles(ctx context.Context, orgID string, q request.ListRolesQuery) ([]models.OrgRole, error)
	AccountBelongsToOrg(ctx context.Context, orgID, accountID string) (bool, error)
	ReplaceAccountRoles(ctx context.Context, orgID, accountID string, assignments []request.RoleAssignmentInput) error
	ListPermissions(ctx context.Context, q request.ListPermissionsQuery) ([]models.Permission, int64, error)
	ReplaceRolePermissions(ctx context.Context, orgID string, roleID string, permissionIDs []string) (*models.OrgRole, error)
}

type repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) ListRoles(ctx context.Context, orgID string, q request.ListRolesQuery) ([]models.OrgRole, error) {
	var roles []models.OrgRole
	db := r.db.WithContext(ctx).
		Preload("Permissions", func(db *gorm.DB) *gorm.DB {
			return db.Order("grouping ASC, resource ASC, action ASC")
		}).
		Where("organization_id IS NULL OR organization_id = ?", orgID)
	roleFilterCols := map[string]string{
		"name":       "name",
		"code":       "code",
		"issystem":   "is_system",
		"is_system":  "is_system",
		"createdat":  "created_at",
		"created_at": "created_at",
	}
	db = filtering.Apply(db, q.Filter, filtering.Options{Allowed: roleFilterCols})
	err := sorting.Apply(db, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      roleFilterCols,
		Default:      "is_system DESC, name ASC",
		DefaultOrder: "ASC",
	}).Find(&roles).Error
	return roles, err
}

func (r *repository) AccountBelongsToOrg(ctx context.Context, orgID, accountID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("organization_accounts").
		Where("organization_id = ? AND id = ?", orgID, accountID).
		Count(&count).Error
	return count > 0, err
}

func (r *repository) ReplaceAccountRoles(ctx context.Context, orgID, accountID string, assignments []request.RoleAssignmentInput) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, a := range assignments {
			if err := requireAssignable(tx, orgID, a); err != nil {
				return err
			}
		}

		if err := tx.Where("account_id = ?", accountID).Delete(&models.OrgUserRole{}).Error; err != nil {
			return err
		}

		for _, a := range assignments {
			ur := models.OrgUserRole{
				AccountID:    accountID,
				RoleID:       a.RoleID,
				BranchID:     a.BranchID,
				DepartmentID: a.DepartmentID,
			}
			if err := tx.Create(&ur).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// requireAssignable returns gorm.ErrRecordNotFound unless the role is a system role or the
// organization's own, and the branch and department belong to the organization.
func requireAssignable(tx *gorm.DB, orgID string, a request.RoleAssignmentInput) error {
	checks := []struct {
		table, where string
		id           *string
	}{
		{"org_roles", "id = ? AND (organization_id IS NULL OR organization_id = ?)", &a.RoleID},
		{"branches", "id = ? AND organization_id = ?", a.BranchID},
		{"departments", "id = ? AND organization_id = ?", a.DepartmentID},
	}
	for _, c := range checks {
		if c.id == nil {
			continue
		}
		var count int64
		if err := tx.Table(c.table).Where(c.where, *c.id, orgID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return gorm.ErrRecordNotFound
		}
	}
	return nil
}

func (r *repository) ListPermissions(ctx context.Context, q request.ListPermissionsQuery) ([]models.Permission, int64, error) {
	db := r.db.WithContext(ctx).Model(&models.Permission{}).Where("scope = ?", "ORG")
	if q.Grouping != "" {
		db = db.Where("grouping = ?", q.Grouping)
	}
	term := q.Search
	if term == "" {
		term = q.Q
	}
	if term != "" {
		like := "%" + term + "%"
		db = db.Where("code ILIKE ? OR description ILIKE ?", like, like)
	}

	permCols := map[string]string{
		"code":        "code",
		"scope":       "scope",
		"grouping":    "grouping",
		"resource":    "resource",
		"action":      "action",
		"description": "description",
		"createdat":   "created_at",
		"created_at":  "created_at",
	}
	db = filtering.Apply(db, q.Filter, filtering.Options{Allowed: permCols})

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	page := q.Page
	if page < 1 {
		page = 1
	}
	pageSize := q.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 50
	}
	offset := (page - 1) * pageSize
	var perms []models.Permission
	err := sorting.Apply(db, q.SortBy, q.Orders(), sorting.Options{
		Allowed:      permCols,
		Default:      "grouping ASC, resource ASC, action ASC",
		DefaultOrder: "ASC",
	}).
		Limit(pageSize).
		Offset(offset).
		Find(&perms).Error
	return perms, total, err
}

func (r *repository) ReplaceRolePermissions(ctx context.Context, orgID string, roleID string, permissionIDs []string) (*models.OrgRole, error) {
	var role models.OrgRole
	if err := r.db.WithContext(ctx).Where("id = ? AND (organization_id IS NULL OR organization_id = ?)", roleID, orgID).First(&role).Error; err != nil {
		return nil, err
	}
	if role.OrganizationID == nil {
		return nil, ErrSharedRole
	}

	var permissions []models.Permission
	if len(permissionIDs) > 0 {
		if err := r.db.WithContext(ctx).Where("id IN ? AND scope = ?", permissionIDs, "ORG").Find(&permissions).Error; err != nil {
			return nil, err
		}
	}

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Model(&role).Association("Permissions").Replace(permissions)
	})
	if err != nil {
		return nil, err
	}

	if err := r.db.WithContext(ctx).
		Preload("Permissions", func(db *gorm.DB) *gorm.DB {
			return db.Order("grouping ASC, resource ASC, action ASC")
		}).
		First(&role, "id = ?", roleID).Error; err != nil {
		return nil, err
	}

	return &role, nil
}
