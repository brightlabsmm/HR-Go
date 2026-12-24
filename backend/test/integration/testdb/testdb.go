// Package testdb provides PostgreSQL fixtures for integration tests.
package testdb

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"gorm.io/gorm"

	"hrgo/backend/internal/database"
)

var sequence atomic.Int64

// Open returns a transaction on the migrated database named by TEST_APP_DATABASE_URL.
// It is rolled back when the test ends, so no rows are left behind. The test is skipped
// when the variable is unset. DATABASE_URL is never used.
func Open(t *testing.T) *gorm.DB {
	t.Helper()
	url := os.Getenv("TEST_APP_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_APP_DATABASE_URL is not set")
	}
	db, err := database.Open(context.Background(), url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin test transaction: %v", tx.Error)
	}
	t.Cleanup(func() {
		tx.Rollback()
		_ = database.Close(db)
	})
	return tx
}

// Code returns a code that is unique within the test process.
func Code(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), sequence.Add(1))
}

// Insert runs an INSERT ... RETURNING id statement and returns the id.
func Insert(t *testing.T, db *gorm.DB, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := db.Raw(sql, args...).Scan(&id).Error; err != nil {
		t.Fatalf("insert fixture: %v\n%s", err, sql)
	}
	if id == "" {
		t.Fatalf("insert fixture returned no id\n%s", sql)
	}
	return id
}

// Exec runs a statement and fails the test on error.
func Exec(t *testing.T, db *gorm.DB, sql string, args ...any) {
	t.Helper()
	if err := db.Exec(sql, args...).Error; err != nil {
		t.Fatalf("exec fixture: %v\n%s", err, sql)
	}
}

// Value reads a single value.
func Value[T any](t *testing.T, db *gorm.DB, sql string, args ...any) T {
	t.Helper()
	var v T
	if err := db.Raw(sql, args...).Scan(&v).Error; err != nil {
		t.Fatalf("read value: %v\n%s", err, sql)
	}
	return v
}

// Org creates an active organization.
func Org(t *testing.T, db *gorm.DB) string {
	t.Helper()
	code := Code("ORG")
	return Insert(t, db, `INSERT INTO organizations (code, legal_name, display_name, status)
		VALUES (?, ?, ?, 'ACTIVE') RETURNING id`, code, code, code)
}

// Employee creates an active employee.
func Employee(t *testing.T, db *gorm.DB, orgID string) string {
	t.Helper()
	return Insert(t, db, `INSERT INTO employee_identities (organization_id, employee_code, first_name, last_name, employment_status)
		VALUES (?, ?, 'Test', 'Employee', 'ACTIVE') RETURNING id`, orgID, Code("EMP"))
}

// Account creates an active login account for an employee.
func Account(t *testing.T, db *gorm.DB, orgID, employeeID string) string {
	t.Helper()
	return Insert(t, db, `INSERT INTO organization_accounts (organization_id, employee_id, identifier, password_hash, status)
		VALUES (?, ?, ?, 'not-a-real-hash', 'ACTIVE') RETURNING id`, orgID, employeeID, Code("acc"))
}

// Role creates a role owned by the organization.
func Role(t *testing.T, db *gorm.DB, orgID string) string {
	t.Helper()
	code := Code("ROLE")
	return Insert(t, db, `INSERT INTO org_roles (organization_id, code, name) VALUES (?, ?, ?) RETURNING id`, orgID, code, code)
}

// GrantRole assigns a role to an account.
func GrantRole(t *testing.T, db *gorm.DB, accountID, roleID string) {
	t.Helper()
	Exec(t, db, `INSERT INTO org_user_roles (account_id, role_id) VALUES (?, ?)`, accountID, roleID)
}

// Workflow creates an active workflow whose steps are approved by the given roles, in order.
func Workflow(t *testing.T, db *gorm.DB, orgID, moduleType string, roleIDs ...string) string {
	t.Helper()
	id := Insert(t, db, `INSERT INTO approval_workflows (organization_id, workflow_name, module_type)
		VALUES (?, ?, ?) RETURNING id`, orgID, Code("WF"), moduleType)
	for i, roleID := range roleIDs {
		Exec(t, db, `INSERT INTO approval_workflow_steps (workflow_id, step_order, approver_role_id) VALUES (?, ?, ?)`, id, i+1, roleID)
	}
	return id
}
