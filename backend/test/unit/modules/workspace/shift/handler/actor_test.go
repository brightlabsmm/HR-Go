package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/shift/handler"
	"hrgo/backend/internal/modules/workspace/shift/request"
	"hrgo/backend/internal/modules/workspace/shift/response"
	"hrgo/backend/internal/modules/workspace/shift/service"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/security"
)

type actorService struct {
	service.Service
	actor string
}

func (s *actorService) AssignShift(_ context.Context, _, actor string, _ request.AssignShiftRequest) (*response.AssignmentResponse, *apperrors.Error) {
	s.actor = actor
	return &response.AssignmentResponse{}, nil
}

func TestAssignShiftPassesTokenAccountAsActor(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tokens := security.NewTokenManager("test-secret")
	raw, _, err := tokens.GenerateWorkspaceToken("account-1", "org-1", "", "", "", "", nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, body := range []string{`{"employeeId":"11111111-1111-1111-1111-111111111111","shiftId":"22222222-2222-2222-2222-222222222222","effectiveFrom":"2026-01-01"}`} {
		svc := &actorService{}
		r := gin.New()
		r.POST("/x/:id", security.NewMiddleware(tokens).RequireWorkspace(), handler.New(svc).AssignShift)

		req := httptest.NewRequest(http.MethodPost, "/x/1", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+raw)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if svc.actor != "account-1" {
			t.Fatalf("actor = %q, want account-1 (status %d, body %s)", svc.actor, w.Code, w.Body.String())
		}
	}
}
