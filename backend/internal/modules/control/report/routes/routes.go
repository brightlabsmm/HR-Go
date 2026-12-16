package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/control/report/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/control/reports")
	group.Use(sec.RequirePlatform())
	{
		group.GET("/definitions", sec.RequirePermission("platform.report.read"), h.ListDefinitions)
		group.POST("/definitions", sec.RequirePermission("platform.report.manage"), h.CreateDefinition)
		group.GET("/definitions/:id", sec.RequirePermission("platform.report.read"), h.GetDefinitionByID)
		group.PUT("/definitions/:id", sec.RequirePermission("platform.report.manage"), h.UpdateDefinition)
		group.DELETE("/definitions/:id", sec.RequirePermission("platform.report.manage"), h.DeleteDefinition)

		group.POST("/definitions/:id/forms", sec.RequirePermission("platform.report.manage"), h.CreateForm)
		group.PUT("/forms/:formId", sec.RequirePermission("platform.report.manage"), h.UpdateForm)
		group.DELETE("/forms/:formId", sec.RequirePermission("platform.report.manage"), h.DeleteForm)

		group.GET("/organizations/overview", sec.RequirePermission("platform.report.read"), h.OrganizationOverview)
		group.GET("/employees", sec.RequirePermission("platform.report.read"), h.PlatformEmployees)

		group.GET("/runs", sec.RequirePermission("platform.report.read"), h.ListRuns)
		group.POST("/runs", sec.RequirePermission("platform.report.read"), h.ExecuteRun)
		group.GET("/runs/:id/export", sec.RequirePermission("platform.report.export"), h.ExportRun)
	}
}
