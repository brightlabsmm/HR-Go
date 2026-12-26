package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/report/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/reports")
	group.Use(sec.RequireWorkspace())
	{
		group.GET("/definitions", sec.RequirePermission("org.report.read"), h.ListDefinitions)
		group.POST("/definitions", sec.RequirePermission("org.report.manage"), h.CreateDefinition)
		group.GET("/definitions/:id", sec.RequirePermission("org.report.read"), h.GetDefinitionByID)
		group.PUT("/definitions/:id", sec.RequirePermission("org.report.manage"), h.UpdateDefinition)
		group.DELETE("/definitions/:id", sec.RequirePermission("org.report.manage"), h.DeleteDefinition)

		group.POST("/definitions/:id/forms", sec.RequirePermission("org.report.manage"), h.CreateForm)
		group.PUT("/forms/:formId", sec.RequirePermission("org.report.manage"), h.UpdateForm)
		group.DELETE("/forms/:formId", sec.RequirePermission("org.report.manage"), h.DeleteForm)

		group.GET("/employees", sec.RequirePermission("org.report.read"), h.EmployeeReport)
		group.GET("/attendance", sec.RequirePermission("org.report.read"), h.AttendanceReport)
		group.GET("/overtime", sec.RequirePermission("org.report.read"), h.OvertimeReport)
		group.GET("/leave", sec.RequirePermission("org.report.read"), h.LeaveReport)
		group.GET("/shifts", sec.RequirePermission("org.report.read"), h.ShiftReport)
		group.GET("/holidays", sec.RequirePermission("org.report.read"), h.HolidayReport)
		group.GET("/branches", sec.RequirePermission("org.report.read"), h.BranchReport)
		group.GET("/departments", sec.RequirePermission("org.report.read"), h.DepartmentReport)
		group.GET("/exits", sec.RequirePermission("org.report.read"), h.ExitReport)
		group.GET("/kpis", sec.RequirePermission("org.report.read"), h.KPIReport)

		group.GET("/runs", sec.RequirePermission("org.report.read"), h.ListRuns)
		group.POST("/runs", sec.RequirePermission("org.report.read"), h.ExecuteRun)
		group.GET("/runs/:id/export", sec.RequirePermission("org.report.export"), h.ExportRun)
	}

	mobileGroup := rg.Group("/workspace/mobile/reports")
	mobileGroup.Use(sec.RequireWorkspace())
	{
		mobileGroup.GET("/summary", sec.RequirePermission("org.mobile.access"), h.MobileSummary)
	}
}
