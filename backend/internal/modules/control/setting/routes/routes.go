package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/control/setting/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/control/settings")
	group.Use(sec.RequirePlatform())
	{
		group.GET("", sec.RequirePermission("platform.setting.read"), h.List)
		group.PUT("", sec.RequirePermission("platform.setting.update"), h.Upsert)
	}
}
