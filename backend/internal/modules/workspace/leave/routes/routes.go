package routes

import (
	"github.com/gin-gonic/gin"

	"hrgo/backend/internal/modules/workspace/leave/handler"
	"hrgo/backend/internal/shared/security"
)

func Register(rg *gin.RouterGroup, h *handler.Handler, sec *security.Middleware) {
	group := rg.Group("/workspace/leave")
	group.Use(sec.RequireWorkspace())
	{
		group.GET("/types", sec.RequirePermission("org.leave.read"), h.ListTypes)
		group.POST("/types", sec.RequirePermission("org.leave.manage"), h.CreateType)
		group.POST("/types/seed-defaults", sec.RequirePermission("org.leave.manage"), h.SeedDefaultTypes)
		group.PUT("/types/:id", sec.RequirePermission("org.leave.manage"), h.UpdateType)
		group.DELETE("/types/:id", sec.RequirePermission("org.leave.manage"), h.DeleteType)
		group.PUT("/types/:id/rule", sec.RequirePermission("org.leave.manage"), h.UpdateRule)

		group.GET("/rules", sec.RequirePermission("org.leave.read"), h.ListRules)

		group.GET("/balances", sec.RequirePermission("org.leave.read"), h.ListBalances)
		group.POST("/balances/allocate", sec.RequirePermission("org.leave.manage"), h.AllocateBalances)
		group.GET("/adjustments", sec.RequirePermission("org.leave.read"), h.ListAdjustments)
		group.POST("/adjustments", sec.RequirePermission("org.leave.manage"), h.AdjustBalance)

		group.GET("/requests", sec.RequirePermission("org.leave.read"), h.ListRequests)
		group.GET("/requests/:id", sec.RequirePermission("org.leave.read"), h.GetRequestByID)
		group.POST("/requests", sec.RequirePermission("org.leave.create"), h.CreateRequest)
		group.POST("/requests/manual", sec.RequirePermission("org.leave.manage"), h.CreateManualRequest)
		group.PUT("/requests/:id", sec.RequirePermission("org.leave.create"), h.EditRequest)
		group.POST("/requests/:id/review", sec.RequirePermission("org.leave.approve"), h.ReviewRequest)
	}

	mobileGroup := rg.Group("/workspace/mobile/leave")
	mobileGroup.Use(sec.RequireWorkspace())
	{
		mobileGroup.GET("/types", sec.RequirePermission("org.mobile.access"), h.MobileListTypes)
		mobileGroup.GET("/balances", sec.RequirePermission("org.mobile.access"), h.MobileListBalances)
		mobileGroup.GET("/requests", sec.RequirePermission("org.mobile.access"), h.MobileListRequests)
		mobileGroup.GET("/requests/:id", sec.RequirePermission("org.mobile.access"), h.MobileGetRequestByID)
		mobileGroup.POST("/requests", sec.RequirePermission("org.mobile.access"), h.MobileCreateRequest)
		mobileGroup.PUT("/requests/:id", sec.RequirePermission("org.mobile.access"), h.MobileEditRequest)
		mobileGroup.POST("/requests/:id/cancel", sec.RequirePermission("org.mobile.access"), h.MobileCancelRequest)
	}
}
