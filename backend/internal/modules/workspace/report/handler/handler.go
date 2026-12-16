package handler

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/report/request"
	"hrgo/backend/internal/modules/workspace/report/service"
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
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListReportDefinitionsQuery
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
	items, total, appErr := h.svc.ListDefinitions(c.Request.Context(), claims.OrganizationID, q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) GetDefinitionByID(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	res, appErr := h.svc.GetDefinitionByID(c.Request.Context(), claims.OrganizationID, c.Param("id"))
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) CreateDefinition(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.CreateReportDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.CreateDefinition(c.Request.Context(), claims.OrganizationID, req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) UpdateDefinition(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.UpdateReportDefinitionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.UpdateDefinition(c.Request.Context(), claims.OrganizationID, c.Param("id"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) DeleteDefinition(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	if appErr := h.svc.DeleteDefinition(c.Request.Context(), claims.OrganizationID, c.Param("id")); appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.NoContent(c)
}

func (h *Handler) CreateForm(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.CreateReportFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.CreateForm(c.Request.Context(), claims.OrganizationID, c.Param("id"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) UpdateForm(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.UpdateReportFormRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.UpdateForm(c.Request.Context(), claims.OrganizationID, c.Param("formId"), req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func (h *Handler) DeleteForm(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	if appErr := h.svc.DeleteForm(c.Request.Context(), claims.OrganizationID, c.Param("formId")); appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.NoContent(c)
}

func (h *Handler) EmployeeReport(c *gin.Context)   { h.serveBuiltIn(c, "EMPLOYEES") }
func (h *Handler) AttendanceReport(c *gin.Context) { h.serveBuiltIn(c, "ATTENDANCE") }
func (h *Handler) OvertimeReport(c *gin.Context)   { h.serveBuiltIn(c, "OVERTIME") }
func (h *Handler) LeaveReport(c *gin.Context)      { h.serveBuiltIn(c, "LEAVE") }
func (h *Handler) ShiftReport(c *gin.Context)      { h.serveBuiltIn(c, "SHIFTS") }
func (h *Handler) HolidayReport(c *gin.Context)    { h.serveBuiltIn(c, "HOLIDAYS") }
func (h *Handler) BranchReport(c *gin.Context)     { h.serveBuiltIn(c, "BRANCHES") }
func (h *Handler) DepartmentReport(c *gin.Context) { h.serveBuiltIn(c, "DEPARTMENTS") }
func (h *Handler) ExitReport(c *gin.Context)       { h.serveBuiltIn(c, "EXITS") }
func (h *Handler) KPIReport(c *gin.Context)        { h.serveBuiltIn(c, "KPIS") }

func (h *Handler) serveBuiltIn(c *gin.Context, sourceType string) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var f request.ReportFilterQuery
	if err := c.ShouldBindQuery(&f); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	isExport := export.IsSpreadsheetFormat(f.Format)
	if isExport && !hasPermission(claims, "org.report.export") {
		responses.Fail(c, apperrors.Forbidden("Permission org.report.export is required to export reports."))
		return
	}

	rep, appErr := h.svc.GenerateBySource(c.Request.Context(), claims.OrganizationID, claims.UserID, sourceType, f, true)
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
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var req request.ExecuteReportRunRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.ExecuteRun(c.Request.Context(), claims.OrganizationID, claims.UserID, req)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Created(c, res)
}

func (h *Handler) ListRuns(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.ListReportRunsQuery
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
	items, total, appErr := h.svc.ListRuns(c.Request.Context(), claims.OrganizationID, q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.Page(c, items, q.Page, q.PageSize, total)
}

func (h *Handler) ExportRun(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	filename, headers, rows, appErr := h.svc.ExportRun(c.Request.Context(), claims.OrganizationID, c.Param("id"))
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	if err := export.WriteTabular(c, c.Query("format"), filename, "ReportRun", headers, rows); err != nil {
		responses.Fail(c, apperrors.Internal())
	}
}

func (h *Handler) MobileSummary(c *gin.Context) {
	claims := security.GetClaims(c)
	if claims == nil || claims.OrganizationID == "" || claims.EmployeeID == "" {
		responses.Fail(c, apperrors.Unauthorized("Unauthorized"))
		return
	}
	var q request.MobileSummaryQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		responses.Fail(c, apperrors.BindError(err))
		return
	}
	res, appErr := h.svc.MobileSummary(c.Request.Context(), claims.OrganizationID, claims.EmployeeID, q)
	if appErr != nil {
		responses.Fail(c, appErr)
		return
	}
	responses.OK(c, res)
}

func hasPermission(claims *security.Claims, target string) bool {
	if claims == nil {
		return false
	}
	for _, p := range claims.Permissions {
		if p == "org.all" || p == "platform.all" || p == target {
			return true
		}
	}
	return false
}
