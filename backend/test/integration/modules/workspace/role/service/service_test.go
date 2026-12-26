package service_test

import (
	"context"
	"net/http"
	"testing"

	"hrgo/backend/internal/modules/workspace/role/repository"
	"hrgo/backend/internal/modules/workspace/role/request"
	"hrgo/backend/internal/modules/workspace/role/service"
	"hrgo/backend/test/integration/testdb"
)

const unknownID = "00000000-0000-0000-0000-0000000000ff"

func TestUpdateRolePermissionsRejectsSharedSystemRole(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	svc := service.New(repository.New(db))
	roleID := testdb.Value[string](t, db, `SELECT id FROM org_roles WHERE code = 'BRANCH_MANAGER' AND organization_id IS NULL`)
	count := `SELECT COUNT(*) FROM org_role_permissions WHERE role_id = ?`
	before := testdb.Value[int](t, db, count, roleID)

	_, appErr := svc.UpdateRolePermissions(context.Background(), orgID, roleID, request.ReplaceRolePermissionsRequest{PermissionIDs: []string{}})

	if appErr == nil || appErr.Status != http.StatusConflict {
		t.Fatalf("expected 409, got %+v", appErr)
	}
	if after := testdb.Value[int](t, db, count, roleID); after != before {
		t.Fatalf("shared role permissions changed from %d to %d", before, after)
	}
}

func TestUpdateRolePermissionsUpdatesOwnRole(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	svc := service.New(repository.New(db))
	roleID := testdb.Role(t, db, orgID)
	permID := testdb.Value[string](t, db, `SELECT id FROM permissions WHERE code = 'org.branch.read'`)

	res, appErr := svc.UpdateRolePermissions(context.Background(), orgID, roleID, request.ReplaceRolePermissionsRequest{PermissionIDs: []string{permID}})

	if appErr != nil {
		t.Fatalf("unexpected error: %+v", appErr)
	}
	if len(res.Permissions) != 1 {
		t.Fatalf("expected 1 permission, got %d", len(res.Permissions))
	}
}

func TestUpdateRolePermissionsReturnsNotFound(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	foreignRole := testdb.Role(t, db, testdb.Org(t, db))
	svc := service.New(repository.New(db))

	for name, roleID := range map[string]string{"unknown": unknownID, "other organization": foreignRole} {
		t.Run(name, func(t *testing.T) {
			_, appErr := svc.UpdateRolePermissions(context.Background(), orgID, roleID, request.ReplaceRolePermissionsRequest{PermissionIDs: []string{}})
			if appErr == nil || appErr.Status != http.StatusNotFound {
				t.Fatalf("expected 404, got %+v", appErr)
			}
		})
	}
}

func TestReplaceAccountRolesRejectsOtherOrganizationReferences(t *testing.T) {
	db := testdb.Open(t)
	orgID, otherOrg := testdb.Org(t, db), testdb.Org(t, db)
	accountID := testdb.Account(t, db, orgID, testdb.Employee(t, db, orgID))
	ownRole := testdb.Role(t, db, orgID)
	testdb.GrantRole(t, db, accountID, ownRole)
	otherBranch := testdb.Insert(t, db, `INSERT INTO branches (organization_id, code, name) VALUES (?, ?, 'B') RETURNING id`, otherOrg, testdb.Code("BR"))
	otherDept := testdb.Insert(t, db, `INSERT INTO departments (organization_id, code, name) VALUES (?, ?, 'D') RETURNING id`, otherOrg, testdb.Code("DP"))
	svc := service.New(repository.New(db))

	cases := map[string]request.RoleAssignmentInput{
		"role":       {RoleID: testdb.Role(t, db, otherOrg)},
		"branch":     {RoleID: ownRole, BranchID: &otherBranch},
		"department": {RoleID: ownRole, DepartmentID: &otherDept},
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			appErr := svc.ReplaceAccountRoles(context.Background(), orgID, accountID, request.ReplaceAccountRolesRequest{Assignments: []request.RoleAssignmentInput{input}})
			if appErr == nil || appErr.Status != http.StatusNotFound {
				t.Fatalf("expected 404, got %+v", appErr)
			}
			if n := testdb.Value[int](t, db, `SELECT COUNT(*) FROM org_user_roles WHERE account_id = ? AND role_id = ? AND branch_id IS NULL`, accountID, ownRole); n != 1 {
				t.Fatalf("existing assignment was not kept, found %d", n)
			}
		})
	}
}

func TestReplaceAccountRolesAcceptsSystemAndOwnReferences(t *testing.T) {
	db := testdb.Open(t)
	orgID := testdb.Org(t, db)
	accountID := testdb.Account(t, db, orgID, testdb.Employee(t, db, orgID))
	branch := testdb.Insert(t, db, `INSERT INTO branches (organization_id, code, name) VALUES (?, ?, 'B') RETURNING id`, orgID, testdb.Code("BR"))
	systemRole := testdb.Value[string](t, db, `SELECT id FROM org_roles WHERE code = 'BRANCH_MANAGER' AND organization_id IS NULL`)
	svc := service.New(repository.New(db))

	appErr := svc.ReplaceAccountRoles(context.Background(), orgID, accountID, request.ReplaceAccountRolesRequest{
		Assignments: []request.RoleAssignmentInput{{RoleID: systemRole, BranchID: &branch}, {RoleID: testdb.Role(t, db, orgID)}},
	})

	if appErr != nil {
		t.Fatalf("unexpected error: %+v", appErr)
	}
	if n := testdb.Value[int](t, db, `SELECT COUNT(*) FROM org_user_roles WHERE account_id = ?`, accountID); n != 2 {
		t.Fatalf("expected 2 assignments, got %d", n)
	}
}
