package handler

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/control/report/request"
	"hrgo/backend/internal/modules/control/report/response"
	"hrgo/backend/internal/modules/control/report/service"
	apperrors "hrgo/backend/internal/shared/errors"
	"hrgo/backend/internal/shared/export"
	"hrgo/backend/internal/shared/responses"
	"hrgo/backend/internal/shared/security"
)

type Handler struct {
	svc service.Service
}

func New(svc service.Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) ListDefinitions(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListPlatformReportDefinitionsQuery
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
	items, total, appErr := h.svc.ListDefinitions(c.Request.Context(), q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) GetDefinitionByID(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	res, appErr := h.svc.GetDefinitionByID(c.Request.Context(), c.Param("id"))
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) CreateDefinition(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.CreatePlatformReportDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.CreateDefinition(c.Request.Context(), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) UpdateDefinition(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.UpdatePlatformReportDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.UpdateDefinition(c.Request.Context(), c.Param("id"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) DeleteDefinition(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	if appErr := h.svc.DeleteDefinition(c.Request.Context(), c.Param("id")); appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.NoContent(c)
}

func (h *Handler) CreateForm(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.CreatePlatformReportFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.CreateForm(c.Request.Context(), c.Param("id"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) UpdateForm(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.UpdatePlatformReportFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.UpdateForm(c.Request.Context(), c.Param("formId"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) DeleteForm(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	if appErr := h.svc.DeleteForm(c.Request.Context(), c.Param("formId")); appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.NoContent(c)
}

func (h *Handler) OrganizationOverview(c *gin.Context) {
	h.serveSource(c, "ORGANIZATIONS")
}

func (h *Handler) PlatformEmployees(c *gin.Context) {
	h.serveSource(c, "EMPLOYEES")
}

func (h *Handler) serveSource(c *gin.Context, source string) {
	claims := security.GetClaims(c)
	if claims == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var f request.OrganizationOverviewFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	isExport := export.IsSpreadsheetFormat(f.Format)
	if isExport && !hasPermission(claims, "platform.report.export") {
		responses.Fail(c, apperrors.Forbidden("Permission platform.report.export is required to export reports."))
		return
	}

	var (
		rep    *response.PlatformGeneratedReportResponse
		appErr *apperrors.Error
	)
	if source == "EMPLOYEES" {
		rep, appErr = h.svc.PlatformEmployees(c.Request.Context(), claims.UserID, f, true)
	} else {
		rep, appErr = h.svc.OrganizationOverview(c.Request.Context(), claims.UserID, f, true)
	}
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	if isExport {
		headers, rows := h.svc.ToCSVData(rep)
		filename := fmt.Sprintf("%s_%s", strings.ToLower(rep.ReportCode), rep.GeneratedAt.Format("20060102_150405"))
		if err := export.WriteTabular(c, f.Format, filename, rep.ReportName, headers, rows); err != nil {
			responses.Fail(c, apperrors.Internal())
		}
		return
	}
	responses.OK(c, rep)
}

func (h *Handler) ExecuteRun(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.ExecutePlatformReportRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.ExecuteRun(c.Request.Context(), claims.UserID, req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) ListRuns(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListPlatformReportRunsQuery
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
	items, total, appErr := h.svc.ListRuns(c.Request.Context(), q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) ExportRun(c *gin.Context) {
	if security.GetClaims(c) == nil {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	filename, headers, rows, appErr := h.svc.ExportRun(c.Request.Context(), c.Param("id"))
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	if err := export.WriteTabular(c, c.Query("format"), filename, "PlatformReportRun", headers, rows); err != nil {
		responses.Fail(c, apperrors.Internal())
	}
}

func hasPermission(claims *security.Claims, target string) bool {
	if claims == nil {
		return false
	}
	for _, p := range claims.Permissions {
		if p == "platform.all" || p == target {
			return true
		}
	}
	return false
}
