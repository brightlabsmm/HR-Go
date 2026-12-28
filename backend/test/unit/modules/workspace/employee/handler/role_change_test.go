package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/employee/handler"
	"hrgo/backend/internal/modules/workspace/employee/models"
	"hrgo/backend/internal/modules/workspace/employee/repository"
	"hrgo/backend/internal/modules/workspace/employee/routes"
	"hrgo/backend/internal/modules/workspace/employee/service"
	"hrgo/backend/internal/shared/security"
)

const (
	employeeRole = "00000000-0000-0000-0000-00000000000a"
	orgAdminRole = "00000000-0000-0000-0000-00000000000b"
	newPosition  = "00000000-0000-0000-0000-00000000000c"
)

// roleRepo holds one employee and records what an update writes.
type roleRepo struct {
	repository.Repository
	employee     models.Employee
	updates      int
	writtenRole  *string
	historyCount int
}

func (r *roleRepo) FindByID(context.Context, string, string) (*models.Employee, error) {
	emp := r.employee
	return &emp, nil
}

func (r *roleRepo) GetProfile(context.Context, string, string) (*models.EmployeeProfile, error) {
	return nil, nil
}

func (r *roleRepo) ValidatePosition(context.Context, string, string) (bool, error) {
	return true, nil
}

func (r *roleRepo) ValidateRole(context.Context, string, string) (bool, error) {
	return true, nil
}

func (r *roleRepo) AddPositionHistory(context.Context, *models.EmployeePositionHistory) error {
	r.historyCount++
	return nil
}

func (r *roleRepo) Update(_ context.Context, _ *models.Employee, _ *models.EmployeeProfile, roleID *string, _ string) error {
	r.updates++
	r.writtenRole = roleID
	return nil
}

func putEmployee(t *testing.T, repo repository.Repository, perms []string, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	tokens := security.NewTokenManager("test-secret")
	raw, _, err := tokens.GenerateWorkspaceToken("account-1", "org-1", "emp-1", "", "", "", perms)
	if err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	routes.Register(r.Group("/api/v1"), handler.New(service.New(repo)), security.NewMiddleware(tokens))

	req := httptest.NewRequest(http.MethodPut, "/api/v1/workspace/employees/emp-1", strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+raw)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func repoWithRole(role *string) *roleRepo {
	return &roleRepo{employee: models.Employee{ID: "emp-1", OrganizationID: "org-1", RoleID: role}}
}

func ptr(s string) *string { return &s }

func TestUpdateEmployee_RoleChangeNeedsRoleAssign(t *testing.T) {
	cases := map[string]*string{
		"employee has another role": ptr(employeeRole),
		"employee has no role":      nil,
	}
	for name, current := range cases {
		t.Run(name, func(t *testing.T) {
			repo := repoWithRole(current)
			w := putEmployee(t, repo, []string{"org.employee.update"},
				`{"firstName":"Mya","positionId":"`+newPosition+`","roleId":"`+orgAdminRole+`"}`)

			if w.Code != http.StatusForbidden {
				t.Errorf("status = %d, want 403; body %s", w.Code, w.Body.String())
			}
			var body struct {
				Error struct{ Code string }
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Error.Code != "FORBIDDEN" {
				t.Errorf("error code = %q (%v), want FORBIDDEN", body.Error.Code, err)
			}
			if repo.updates != 0 {
				t.Errorf("a refused request wrote role %v to the employee", *repo.writtenRole)
			}
			if repo.historyCount != 0 {
				t.Errorf("a refused request recorded %d position changes", repo.historyCount)
			}
		})
	}
}

func TestUpdateEmployee_WithoutRoleAssignKeepsRole(t *testing.T) {
	bodies := map[string]string{
		"unchanged role": `{"firstName":"Mya","roleId":"` + employeeRole + `"}`,
		"no role":        `{"firstName":"Mya"}`,
		"null role":      `{"firstName":"Mya","roleId":null}`,
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			repo := repoWithRole(ptr(employeeRole))
			w := putEmployee(t, repo, []string{"org.employee.update"}, body)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body %s", w.Code, w.Body.String())
			}
			if repo.updates != 1 {
				t.Errorf("updates = %d, want 1", repo.updates)
			}
			if repo.writtenRole != nil {
				t.Errorf("role %s was written without org.role.assign", *repo.writtenRole)
			}
		})
	}
}

func TestUpdateEmployee_RoleAssignChangesRole(t *testing.T) {
	for name, perms := range map[string][]string{
		"org.role.assign": {"org.employee.update", "org.role.assign"},
		"org.all":         {"org.all"},
	} {
		t.Run(name, func(t *testing.T) {
			repo := repoWithRole(ptr(employeeRole))
			w := putEmployee(t, repo, perms, `{"roleId":"`+orgAdminRole+`"}`)

			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200; body %s", w.Code, w.Body.String())
			}
			if repo.writtenRole == nil || *repo.writtenRole != orgAdminRole {
				t.Errorf("written role = %v, want %s", repo.writtenRole, orgAdminRole)
			}
		})
	}
}
