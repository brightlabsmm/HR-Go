package service_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"gorm.io/gorm"

	"hrgo/backend/internal/modules/workspace/role/models"
	"hrgo/backend/internal/modules/workspace/role/repository"
	"hrgo/backend/internal/modules/workspace/role/request"
	"hrgo/backend/internal/modules/workspace/role/service"
)

type failingRepo struct {
	repository.Repository
	err error
}

func (r failingRepo) AccountBelongsToOrg(context.Context, string, string) (bool, error) {
	return true, nil
}
func (r failingRepo) ReplaceAccountRoles(context.Context, string, string, []request.RoleAssignmentInput) error {
	return r.err
}
func (r failingRepo) ReplaceRolePermissions(context.Context, string, string, []string) (*models.OrgRole, error) {
	return nil, r.err
}

func TestRoleUpdateErrors(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"shared role", repository.ErrSharedRole, http.StatusConflict},
		{"unknown role", gorm.ErrRecordNotFound, http.StatusNotFound},
		{"database failure", errors.New("connection lost"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, appErr := service.New(failingRepo{err: tc.err}).UpdateRolePermissions(context.Background(), "org-1", "role-1", request.ReplaceRolePermissionsRequest{})
			if appErr == nil || appErr.Status != tc.want {
				t.Fatalf("expected %d, got %+v", tc.want, appErr)
			}
		})
	}
}

func TestReplaceAccountRolesReturnsNotFoundForOtherOrganization(t *testing.T) {
	appErr := service.New(failingRepo{err: gorm.ErrRecordNotFound}).ReplaceAccountRoles(context.Background(), "org-1", "acc-1", request.ReplaceAccountRolesRequest{})

	if appErr == nil || appErr.Status != http.StatusNotFound {
		t.Fatalf("expected 404, got %+v", appErr)
	}
}
