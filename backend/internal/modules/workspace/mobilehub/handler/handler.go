package handler

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/mobilehub/request"
	"hrgo/backend/internal/modules/workspace/mobilehub/service"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/responses"
	"hrgo/backend/internal/shared/security"
)

type Handler struct {
	svc service.Service
}

func New(svc service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) GetDashboard(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" || claims.EmployeeID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	res, appErr := h.svc.GetDashboard(c.Request.Context(), claims.OrganizationID, claims.EmployeeID)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) ListUnifiedRequests(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" || claims.EmployeeID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListMobileUnifiedRequestsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
	items, total, appErr := h.svc.ListUnifiedRequests(c.Request.Context(), claims.OrganizationID, claims.EmployeeID, q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) ListOwnExits(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" || claims.EmployeeID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListMobileExitsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
	items, total, appErr := h.svc.ListOwnExits(c.Request.Context(), claims.OrganizationID, claims.EmployeeID, q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) SubmitResignation(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" || claims.EmployeeID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.SubmitResignationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.SubmitResignation(c.Request.Context(), claims.OrganizationID, claims.EmployeeID, claims.UserID, req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}
