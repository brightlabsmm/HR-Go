package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/mobilehub/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/mobile")
	group.Use(sec.RequireWorkspace(), sec.RequirePermission("org.mobile.access"))
	{
		group.GET("/dashboard", h.GetDashboard)
		group.GET("/requests", h.ListUnifiedRequests)
		group.GET("/exits", h.ListOwnExits)
		group.POST("/exits/resignation", h.SubmitResignation)
	}
}
