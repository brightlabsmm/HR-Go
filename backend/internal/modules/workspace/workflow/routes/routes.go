package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/workflow/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/approval-workflows")
	group.Use(sec.RequireWorkspace())
	{
		group.GET("", sec.RequirePermission("org.workflow.read"), h.List)
		group.POST("", sec.RequirePermission("org.workflow.manage"), h.Create)
		group.GET("/:id", sec.RequirePermission("org.workflow.read"), h.GetByID)
		group.PUT("/:id", sec.RequirePermission("org.workflow.manage"), h.Update)
		group.DELETE("/:id", sec.RequirePermission("org.workflow.manage"), h.Delete)
	}
}
