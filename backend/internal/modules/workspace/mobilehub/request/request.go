package request

import (
	"hrgo/backend/internal/shared/filtering"
	"hrgo/backend/internal/shared/sorting"
)

type ListMobileUnifiedRequestsQuery struct {
	Page       int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize   int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	ModuleType string `form:"moduleType"`
	Status     string `form:"status"`
	From       string `form:"from"`
	To         string `form:"to"`
	Q          string `form:"q"`
	sorting.Query
	filtering.Params
}

type ListMobileExitsQuery struct {
	Page     int    `form:"page,default=1" binding:"omitempty,min=1"`
	PageSize int    `form:"pageSize,default=20" binding:"omitempty,min=1,max=100"`
	Status   string `form:"status"`
	sorting.Query
	filtering.Params
}

type SubmitResignationRequest struct {
	EffectiveDate string `json:"effectiveDate" binding:"required"`
	Reason        string `json:"reason" binding:"required,max=1000"`
}
