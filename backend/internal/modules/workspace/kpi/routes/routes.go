package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/kpi/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/kpis")
	group.Use(sec.RequireWorkspace())
	{
		group.GET("", sec.RequirePermission("org.kpi.read"), h.List)
		group.POST("", sec.RequirePermission("org.kpi.manage"), h.Create)
		group.GET("/:id", sec.RequirePermission("org.kpi.read"), h.GetByID)
		group.PUT("/:id", sec.RequirePermission("org.kpi.manage"), h.Update)
		group.DELETE("/:id", sec.RequirePermission("org.kpi.manage"), h.Delete)
	}

	empGroup := rg.Group("/workspace/employees")
	empGroup.Use(sec.RequireWorkspace())
	{
		empGroup.GET("/:id/kpis", sec.RequirePermission("org.kpi.read"), h.ListByEmployee)
	}
}
