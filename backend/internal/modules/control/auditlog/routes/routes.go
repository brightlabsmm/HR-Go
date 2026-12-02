package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/control/auditlog/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/control/audit-logs")
	group.Use(sec.RequirePlatform())
	{
		group.GET("", sec.RequirePermission("platform.audit.read"), h.List)
	}
}
