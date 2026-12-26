package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/overtime/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/overtime")
	group.Use(sec.RequireWorkspace())
	{
		group.GET("/categories", sec.RequirePermission("org.overtime.read"), h.ListCategories)
		group.POST("/categories", sec.RequirePermission("org.overtime.manage"), h.CreateCategory)
		group.PUT("/categories/:id", sec.RequirePermission("org.overtime.manage"), h.UpdateCategory)
		group.DELETE("/categories/:id", sec.RequirePermission("org.overtime.manage"), h.DeleteCategory)
		group.PUT("/categories/:id/rule", sec.RequirePermission("org.overtime.manage"), h.UpdateRule)

		group.GET("/rules", sec.RequirePermission("org.overtime.read"), h.ListRules)

		group.GET("/requests", sec.RequirePermission("org.overtime.read"), h.ListRequests)
		group.GET("/requests/:id", sec.RequirePermission("org.overtime.read"), h.GetRequestByID)
		group.POST("/requests", sec.RequirePermission("org.overtime.create"), h.CreateRequest)
		group.PUT("/requests/:id", sec.RequirePermission("org.overtime.create"), h.EditRequest)
		group.POST("/requests/:id/review", sec.RequirePermission("org.overtime.approve"), h.ReviewRequest)

		group.GET("/entries", sec.RequirePermission("org.overtime.read"), h.ListEntries)
		group.POST("/entries", sec.RequirePermission("org.overtime.manage"), h.CreateManualEntry)
	}

	mobileGroup := rg.Group("/workspace/mobile/overtime")
	mobileGroup.Use(sec.RequireWorkspace())
	{
		mobileGroup.GET("/categories", sec.RequirePermission("org.mobile.access"), h.MobileListCategories)
		mobileGroup.GET("/requests", sec.RequirePermission("org.mobile.access"), h.MobileListRequests)
		mobileGroup.GET("/requests/:id", sec.RequirePermission("org.mobile.access"), h.MobileGetRequestByID)
		mobileGroup.POST("/requests", sec.RequirePermission("org.mobile.access"), h.MobileCreateRequest)
		mobileGroup.PUT("/requests/:id", sec.RequirePermission("org.mobile.access"), h.MobileEditRequest)
		mobileGroup.POST("/requests/:id/cancel", sec.RequirePermission("org.mobile.access"), h.MobileCancelRequest)
	}
}
