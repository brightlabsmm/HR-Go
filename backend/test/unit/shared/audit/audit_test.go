package audit_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/middleware"
	"hrgo/backend/internal/shared/audit"
	"hrgo/backend/internal/shared/security"
)

type spyRecorder struct {
	entries []audit.RecordInput
}

func (s *spyRecorder) Record(_ context.Context, input audit.RecordInput) error {
	s.entries = append(s.entries, input)
	return nil
}

func TestWorkspaceMutationMiddlewareCapturesCreatedIDAndSanitizes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := &spyRecorder{}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("auth_claims", &security.Claims{
			UserID:         "acc-1",
			OrganizationID: "org-1",
			AuthContext:    security.ContextWorkspace,
		})
		c.Next()
	})
	r.Use(audit.WorkspaceMutationMiddleware(rec))
	r.POST("/api/v1/workspace/branches", func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{
			"id":         "br-uuid-123",
			"branchCode": "BR-0006",
			"branchName": "Taung Gyi",
		})
	})
	r.POST("/api/v1/workspace/branches/:branchId/deactivate", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"id": c.Param("branchId"), "status": "INACTIVE"})
	})

	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/workspace/branches", bytes.NewBufferString(`{"branchName":"Taung Gyi","password":"secret"}`))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/workspace/branches/br-uuid-123/deactivate", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if len(rec.entries) != 2 {
		t.Fatalf("expected 2 audit entries, got %d", len(rec.entries))
	}

	first := rec.entries[0]
	if first.Action != "CREATE" || first.EntityName != "branches" || first.EntityID != "br-uuid-123" {
		t.Fatalf("unexpected first audit entry: %+v", first)
	}
	detailsMap, _ := first.Details.(map[string]any)
	reqMap, _ := detailsMap["request"].(map[string]any)
	if reqMap["password"] != "[REDACTED]" {
		t.Fatalf("expected password to be redacted, got %+v", reqMap["password"])
	}

	second := rec.entries[1]
	if second.Action != "DEACTIVATE" || second.EntityName != "branches" || second.EntityID != "br-uuid-123" {
		t.Fatalf("unexpected second audit entry: %+v", second)
	}
}

func newBodyEchoRouter(rec audit.Recorder, limit int64, gotBody *[]byte, gotErr *error) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(middleware.MaxBodySize(limit))
	r.Use(func(c *gin.Context) {
		c.Set("auth_claims", &security.Claims{
			UserID:         "acc-1",
			OrganizationID: "org-1",
			AuthContext:    security.ContextWorkspace,
		})
		c.Next()
	})
	r.Use(audit.WorkspaceMutationMiddleware(rec))
	r.POST("/api/v1/workspace/branches", func(c *gin.Context) {
		*gotBody, *gotErr = io.ReadAll(c.Request.Body)
		if *gotErr != nil {
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": "br-1"})
	})
	return r
}

func TestWorkspaceMutationMiddlewarePassesLargeBodyToHandler(t *testing.T) {
	const captureLimit = 64 * 1024
	for _, size := range []int{captureLimit - 1, captureLimit, captureLimit + 1, 300 * 1024} {
		t.Run(strconv.Itoa(size), func(t *testing.T) {
			rec := &spyRecorder{}
			var got []byte
			var readErr error
			r := newBodyEchoRouter(rec, 1<<20, &got, &readErr)

			prefix, suffix := `{"notes":"`, `"}`
			body := []byte(prefix + strings.Repeat("x", size-len(prefix)-len(suffix)) + suffix)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/workspace/branches", bytes.NewReader(body)))

			if readErr != nil {
				t.Fatalf("handler failed to read body: %v", readErr)
			}
			if !bytes.Equal(got, body) {
				t.Fatalf("handler received %d bytes, want the original %d", len(got), len(body))
			}
			if len(rec.entries) != 1 {
				t.Fatalf("expected 1 audit entry, got %d", len(rec.entries))
			}
		})
	}
}

func TestWorkspaceMutationMiddlewareKeepsBodySizeLimit(t *testing.T) {
	// One limit below the audit capture size and one above it.
	for _, limit := range []int64{1024, 128 * 1024} {
		t.Run(strconv.FormatInt(limit, 10), func(t *testing.T) {
			rec := &spyRecorder{}
			var got []byte
			var readErr error
			r := newBodyEchoRouter(rec, limit, &got, &readErr)

			body := bytes.Repeat([]byte("x"), int(limit)+1)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/workspace/branches", bytes.NewReader(body)))

			var tooLarge *http.MaxBytesError
			if !errors.As(readErr, &tooLarge) {
				t.Fatalf("expected *http.MaxBytesError, got %v", readErr)
			}
			if len(rec.entries) != 0 {
				t.Fatalf("expected no audit entry for a rejected request, got %d", len(rec.entries))
			}
		})
	}
}
