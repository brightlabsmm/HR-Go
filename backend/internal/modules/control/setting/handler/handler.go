package handler

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/control/setting/request"
	"hrgo/backend/internal/modules/control/setting/service"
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

func (h *Handler) List(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListSettingsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 50
	}
	items, total, appErr := h.svc.List(c.Request.Context(), q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) Upsert(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.UpsertSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	items, appErr := h.svc.Upsert(c.Request.Context(), claims.UserID, c.ClientIP(), c.Request.UserAgent(), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, items)
}
